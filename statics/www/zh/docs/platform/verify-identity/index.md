# 验证谁在调用你的容器

在 lambda 中，`auth()` 直接给出已验证的调用方。容器会收到 `X-Hola-Identity` 标头，需要自行验证。没有该标头的请求是匿名请求。客户端无法发送它：Glue 会从每个请求中移除它，并写入自己的值。

## Go

此文件只需要标准库：

```go
package main

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

// Identity is the caller, as Glue signed it.
type Identity struct {
	KeyID        string   `json:"kid"`
	Kind         string   `json:"kind"` // user, apikey, workload or service
	Subject      string   `json:"sub"`
	Project      string   `json:"project"`
	RouteProject string   `json:"route_project"`
	Roles        []string `json:"roles"`
	IssuedAt     int64    `json:"iat"`
	ExpiresAt    int64    `json:"exp"`
	User         *struct {
		ID    string `json:"id"`
		Nick  string `json:"nick"`
		Email string `json:"email"`
	} `json:"user"`
}

var (
	keysURL    = "https://glue2." + os.Getenv("HOLA_DOMAIN") + "/.well-known/hola-identity-keys"
	keysClient = &http.Client{Timeout: 5 * time.Second}
	keysMu     sync.Mutex
	keys       map[string]ed25519.PublicKey
	keysAt     time.Time
)

// publicKey reads Glue's keys again every 5 minutes, or for an unknown kid.
func publicKey(kid string) ed25519.PublicKey {
	keysMu.Lock()
	defer keysMu.Unlock()
	age := time.Since(keysAt)
	if keys[kid] != nil && age < 5*time.Minute || keys[kid] == nil && age < 5*time.Second {
		return keys[kid]
	}
	keysAt = time.Now() // also when it fails: do not make every request wait
	resp, err := keysClient.Get(keysURL)
	if err != nil {
		return keys[kid]
	}
	defer resp.Body.Close()
	var doc struct {
		Keys []struct {
			ID  string `json:"kid"`
			Key string `json:"public_key"` // "<kid>:<base64>"
		} `json:"keys"`
	}
	if resp.StatusCode != http.StatusOK || json.NewDecoder(resp.Body).Decode(&doc) != nil {
		return keys[kid]
	}
	fresh := map[string]ed25519.PublicKey{}
	for _, k := range doc.Keys {
		_, encoded, _ := strings.Cut(k.Key, ":")
		if raw, err := base64.StdEncoding.DecodeString(encoded); err == nil && len(raw) == ed25519.PublicKeySize {
			fresh[k.ID] = raw
		}
	}
	keys = fresh
	return keys[kid]
}

// Caller returns who makes the request, or nil if it is anonymous.
func Caller(r *http.Request) (*Identity, error) {
	token := r.Header.Get("X-Hola-Identity")
	if token == "" {
		return nil, nil
	}
	invalid := errors.New("invalid identity")
	dot := strings.LastIndexByte(token, '.')
	if !strings.HasPrefix(token, "hola1.") || dot < len("hola1.") {
		return nil, invalid
	}
	payload, err := base64.RawURLEncoding.DecodeString(token[len("hola1."):dot])
	if err != nil {
		return nil, invalid
	}
	signature, err := base64.RawURLEncoding.DecodeString(token[dot+1:])
	if err != nil {
		return nil, invalid
	}
	id := &Identity{}
	if json.Unmarshal(payload, id) != nil {
		return nil, invalid
	}
	key := publicKey(id.KeyID)
	now := time.Now().Unix()
	if key == nil || !ed25519.Verify(key, []byte(token[:dot]), signature) ||
		now > id.ExpiresAt+30 || now < id.IssuedAt-30 ||
		id.RouteProject != os.Getenv("HOLA_PROJECT_ID") {
		return nil, invalid
	}
	return id, nil
}
```

```go
http.HandleFunc("/me", func(w http.ResponseWriter, r *http.Request) {
	caller, err := Caller(r)
	if err != nil || caller == nil || caller.Kind != "user" {
		http.Error(w, "sign in", http.StatusUnauthorized)
		return
	}
	fmt.Fprintln(w, "hello", caller.User.Nick)
})
```

密钥会被缓存，因此不会每次调用都产生网络请求。

## 其他语言

令牌为 `hola1.<payload>.<signature>`。两部分都是**无填充**的 base64url，payload 是 JSON。

1. 在**最后一个**点处分割。签名是对文本 `hola1.<payload>` 的字节做的 Ed25519 签名，包含前缀且不解码。
2. 从 `https://glue2.hola.cloud/.well-known/hola-identity-keys` 获取 `kid` 对应的公钥。在 `public_key` 中，`:` 之后是标准 base64 编码的密钥。将响应缓存 5 分钟，遇到未知的 `kid` 时重新读取：密钥会更换。
3. 检查时间：`exp` 尚未过期，`iat` 不在未来，容差为 30 秒。
4. 检查 `route_project` 等于 `HOLA_PROJECT_ID`。否则，其他应用可能会用访问者的令牌访问你的应用。

```json
{"keys": [{"kid": "k20261225-ac7ef6e1435f", "alg": "Ed25519", "public_key": "k20261225-ac7ef6e1435f:<base64>"}]}
```

## Payload

| 字段 | 含义 |
|---|---|
| `kid` | 用于签名的密钥 id |
| `kind` | `user`、`apikey`、`workload` 或 `service` |
| `sub` | 调用方的稳定 id：用户 id、`apikey:<id>`、`workload:<type>:<id>` |
| `user` | `id`、`nick`、`email`、`picture`。仅当 `kind: user` |
| `api_key` | `id`、`name`、`owner_id`。仅当 `kind: apikey` |
| `workload` | `type`、`resource_id`。仅当 `kind: workload` |
| `route_project` | 被调用 host 所属的项目：你的项目 |
| `project` | 调用方所操作的项目（如果有） |
| `roles` | 调用方**在 `project` 中**的角色，例如 `owner` |
| `aud` | 被调用的 host |
| `req` | 请求 id，与 `X-Request-Id` 相同 |
| `iat`、`exp` | 签发和过期时间，Unix 秒，相差 60 秒 |

- **`roles: ["owner"]` 不表示“此应用的 owner”。** 它针对的是 `project`，可能是访问者的另一个项目。你的应用的 owner 除了拥有该角色，`project` 还必须等于 `route_project`。
- 决定你接受哪些 `kind`：API key 或其他 workload 不是人。
- 如果多个应用共享同一项目，还应检查 `aud`。
- 请使用 id（`user.id`）保存数据：nick 和 email 可能会变化。

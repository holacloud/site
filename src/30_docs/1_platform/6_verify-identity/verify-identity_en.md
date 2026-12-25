# Verify who calls your container

In a lambda, `auth()` gives the caller already verified. A container receives the `X-Hola-Identity` header and has to check it. Without the header the request is anonymous. Clients cannot send it: Glue removes it from every request and writes its own.

## In Go

This file needs only the standard library:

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

The keys are cached, so it costs no network request per call.

## In other languages

The token is `hola1.<payload>.<signature>`. Both parts are base64url **without padding**, and the payload is JSON.

1. Split at the **last** dot. The signature is Ed25519 over the bytes of the text `hola1.<payload>`, prefix included and without decoding.
2. Get the public key of `kid` from `https://glue2.hola.cloud/.well-known/hola-identity-keys`. In `public_key`, the key is the standard base64 after the `:`. Cache the answer 5 minutes and read it again for an unknown `kid`: keys change.
3. Check the time: `exp` has not passed and `iat` is not in the future, with 30 seconds of tolerance.
4. Check that `route_project` is `HOLA_PROJECT_ID`. Without this, another app could reuse with yours the token of a visitor.

```json
{"keys": [{"kid": "k20261225-ac7ef6e1435f", "alg": "Ed25519", "public_key": "k20261225-ac7ef6e1435f:<base64>"}]}
```

## The payload

| Field | Meaning |
|---|---|
| `kid` | Id of the key that signs |
| `kind` | `user`, `apikey`, `workload` or `service` |
| `sub` | Stable id of the caller: the user id, `apikey:<id>`, `workload:<type>:<id>` |
| `user` | `id`, `nick`, `email`, `picture`. Only with `kind: user` |
| `api_key` | `id`, `name`, `owner_id`. Only with `kind: apikey` |
| `workload` | `type`, `resource_id`. Only with `kind: workload` |
| `route_project` | The project of the host that was called: yours |
| `project` | The project the caller acts on, if any |
| `roles` | The roles of the caller **in `project`**, like `owner` |
| `aud` | The host that was called |
| `req` | The request id, like `X-Request-Id` |
| `iat`, `exp` | Issue and expiry times, in Unix seconds, 60 seconds apart |

- **`roles: ["owner"]` is not "owner of this app".** It is about `project`, which can be another project of the visitor. The owner of your app has the role and `project` equal to `route_project`.
- Decide which `kind` you accept: an API key or another workload is not a person.
- If several apps share the project, check `aud` too.
- Use the id (`user.id`) to store data: the nick and the email can change.

# Verificar quién llama a tu contenedor

En una lambda, `auth()` da el llamante ya verificado. Un contenedor recibe la cabecera `X-Hola-Identity` y tiene que comprobarla. Sin la cabecera, la petición es anónima. Los clientes no pueden enviarla: Glue la quita de todas las peticiones y escribe la suya.

## En Go

Este archivo solo necesita la biblioteca estándar:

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

Las claves se guardan en caché, así que no cuesta una petición de red por llamada.

## En otros lenguajes

El token es `hola1.<payload>.<signature>`. Las dos partes son base64url **sin relleno**, y el payload es JSON.

1. Divide por el **último** punto. La firma es Ed25519 sobre los bytes del texto `hola1.<payload>`, con el prefijo y sin decodificar.
2. Obtén la clave pública de `kid` en `https://glue2.hola.cloud/.well-known/hola-identity-keys`. En `public_key`, la clave es el base64 estándar que hay detrás de `:`. Guarda la respuesta 5 minutos y vuelve a leerla si el `kid` es desconocido: las claves cambian.
3. Comprueba el tiempo: `exp` no ha pasado e `iat` no está en el futuro, con 30 segundos de tolerancia.
4. Comprueba que `route_project` es `HOLA_PROJECT_ID`. Sin esto, otra app podría reutilizar con la tuya el token de un visitante.

```json
{"keys": [{"kid": "k20261225-ac7ef6e1435f", "alg": "Ed25519", "public_key": "k20261225-ac7ef6e1435f:<base64>"}]}
```

## El payload

| Campo | Significado |
|---|---|
| `kid` | Id de la clave que firma |
| `kind` | `user`, `apikey`, `workload` o `service` |
| `sub` | Id estable del llamante: el id del usuario, `apikey:<id>`, `workload:<tipo>:<id>` |
| `user` | `id`, `nick`, `email`, `picture`. Solo con `kind: user` |
| `api_key` | `id`, `name`, `owner_id`. Solo con `kind: apikey` |
| `workload` | `type`, `resource_id`. Solo con `kind: workload` |
| `route_project` | El proyecto del host llamado: el tuyo |
| `project` | El proyecto sobre el que actúa el llamante, si lo hay |
| `roles` | Los roles del llamante **en `project`**, como `owner` |
| `aud` | El host llamado |
| `req` | El id de la petición, como `X-Request-Id` |
| `iat`, `exp` | Emisión y caducidad, en segundos Unix, con 60 segundos entre ellas |

- **`roles: ["owner"]` no es «owner de esta app».** Se refiere a `project`, que puede ser otro proyecto del visitante. El owner de tu app tiene el rol y además `project` igual a `route_project`.
- Decide qué `kind` aceptas: una API key u otro workload no es una persona.
- Si varias apps comparten el proyecto, comprueba también `aud`.
- Usa el id (`user.id`) para guardar datos: el nick y el email pueden cambiar.

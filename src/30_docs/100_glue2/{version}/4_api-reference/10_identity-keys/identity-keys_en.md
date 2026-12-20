# Identity Keys

Returns the Ed25519 public keys that verify the `X-Hola-Identity` tokens Glue2 signs. Services fetch them to check the identity of each request; your own container can use them too. It needs no credentials.

## Request

```http
GET /.well-known/hola-identity-keys
Host: glue2.hola.cloud
```

```bash
curl "https://glue2.hola.cloud/.well-known/hola-identity-keys"
```

## Response

```json
{
  "keys": [
    {
      "kid": "k20260315-3f9a1c7e2b4d",
      "alg": "Ed25519",
      "public_key": "k20260315-3f9a1c7e2b4d:GwlnUT+l/u8Ptr2amhiqKzwhcmcwnHSL0Vj/eDv+5Bo="
    }
  ]
}
```

`public_key` is `<kid>:<base64 of the 32-byte key>`; the `kid` of a token says which key signed it. Several keys can be published at once while a key is rotated. The response can be cached for 5 minutes (`Cache-Control: public, max-age=300`). See [Projects, API keys and identity](/docs/platform/identity/) for the contents of the token.

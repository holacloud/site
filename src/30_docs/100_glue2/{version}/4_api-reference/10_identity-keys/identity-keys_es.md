# Claves de identidad

Devuelve las claves públicas Ed25519 que verifican los tokens `X-Hola-Identity` que firma Glue2. Los servicios las descargan para comprobar la identidad de cada petición; tu propio contenedor también puede usarlas. No necesita credenciales.

## Petición

```http
GET /.well-known/hola-identity-keys
Host: glue2.hola.cloud
```

```bash
curl "https://glue2.hola.cloud/.well-known/hola-identity-keys"
```

## Respuesta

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

`public_key` es `<kid>:<base64 de la clave de 32 bytes>`; el `kid` de un token indica qué clave lo firmó. Durante la rotación de una clave se pueden publicar varias a la vez. La respuesta se puede cachear 5 minutos (`Cache-Control: public, max-age=300`). Consulta [Proyectos, API keys e identidad](/es/docs/plataforma/identidad/) para ver el contenido del token.

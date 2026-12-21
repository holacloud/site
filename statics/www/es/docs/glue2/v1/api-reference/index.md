# Referencia de API de Glue2

Glue2 es la puerta de enlace que está delante de todos los hosts de HolaCloud. Además de enrutar, sirve una pequeña API propia en `https://glue2.hola.cloud`. La API de Projects (proyectos, hosts, routers, API keys) se sirve en `https://projects.hola.cloud`: consulta [Gestionando claves API](/es/docs/glue2/v1/gestionando-claves-api/) y [Enrutado y webs estáticas](/es/docs/plataforma/enrutado/).

## Autenticación

Los endpoints públicos no necesitan credenciales. El consumo de un proyecto se lee con una API key del proyecto (cabeceras `Api-Key` y `Api-Secret`) o con una sesión de la consola y `X-Project: <project-id>`. Consulta [Proyectos, API keys e identidad](/es/docs/plataforma/identidad/).

Los endpoints `/v0/*` están reservados a los **administradores de la plataforma**: la sesión de la consola de un usuario incluido en la configuración de administradores de Glue2. Las API keys nunca son administradores. Las peticiones sin credenciales reciben `401`; las API keys y los usuarios que no son administradores reciben `403`.

## Endpoints públicos

| Método | Ruta | Descripción |
|--------|------|-------------|
| `GET` | `/version` | [Versión de Glue2](/es/docs/glue2/v1/api-reference/get-version/) |
| `GET` | `/.well-known/hola-identity-keys` | [Claves públicas que verifican `X-Hola-Identity`](/es/docs/glue2/v1/api-reference/identity-keys/) |
| `GET` | `/openapi.json` | [Especificación OpenAPI](/es/docs/glue2/v1/api-reference/openapi-spec/) |

## Endpoints del proyecto

| Método | Ruta | Descripción |
|--------|------|-------------|
| `GET` | `/v1/usage` | Consumo del proyecto del llamante |

```bash
curl "https://glue2.hola.cloud/v1/usage?from=2026-12-01T00:00:00Z&to=2027-01-01T00:00:00Z&granularity=day" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

```json
{
  "project_id": "project-123",
  "from": "2026-12-01T00:00:00Z",
  "to": "2027-01-01T00:00:00Z",
  "granularity": "day",
  "lines": [
    {"project_id": "project-123", "service": "glue", "meter": "requests", "unit": "count", "bucket": "2026-12-01T00:00:00Z", "quantity": 1520}
  ]
}
```

`from` y `to` son fechas RFC 3339 (`from` es por defecto el inicio del mes actual); `granularity` es `hour`, `day` o vacío para todo el intervalo.

## Servicios de la plataforma

Los usan los propios servicios de la plataforma, con sus API keys de servicio:

| Método | Ruta | Descripción |
|--------|------|-------------|
| `POST` | `/v1/usage` | Informa de registros de consumo |
| `POST` | `/v1/workload-credentials` | Emite una credencial de workload para una lambda o un contenedor, consulta [Identidad de workloads](/es/docs/plataforma/identidad-de-workloads/) |

## Administradores de la plataforma

| Método | Ruta | Descripción |
|--------|------|-------------|
| `GET` | `/v0/virtualhosts` | [Lista los hosts que conoce la puerta de enlace](/es/docs/glue2/v1/api-reference/list-virtualhosts/) |
| `GET` | `/v0/stats` | [Estadísticas de tráfico por host](/es/docs/glue2/v1/api-reference/traffic-stats/) |
| `GET` | `/v0/status` | [Estado del primer host de cada proyecto](/es/docs/glue2/v1/api-reference/backend-status/) |
| `GET` | `/v0/usage` | Consumo de todos los proyectos, o de uno con `?project=<project-id>` |

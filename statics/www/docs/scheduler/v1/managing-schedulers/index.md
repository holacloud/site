# Managing schedulers

A scheduler is a named queue of your project. Its id is chosen by you and is unique only inside the project: another project can have a scheduler with the same id.

All the examples use a project API key; see [Projects, API keys and identity](/docs/platform/identity/).

## Create

```bash
curl -X POST "https://scheduler.hola.cloud/schedulers" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"id": "emails", "display_name": "Emails", "description": "Outgoing email jobs"}'
```

- `id` (required): up to 64 letters, digits, `-` or `_`.
- `display_name` (optional, up to 128 characters) and `description` (optional, up to 512 characters).

Response `201 Created` with the scheduler, or `409 conflict` if the id already exists in the project.

## The default scheduler

Every project has a scheduler called `default`. It is created on first use (listing schedulers or calling `/schedulers/default/...`) and cannot be deleted.

## List

```bash
curl "https://scheduler.hola.cloud/schedulers?search=mail" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

`search` (or `q`) is optional and matches the id, display name or description, case-insensitively.

```json
{
  "default_scheduler_id": "default",
  "schedulers": [
    {
      "id": "emails",
      "project_id": "project-123",
      "ready": true,
      "scheduled": 3,
      "inflight": 1,
      "display_name": "Emails",
      "description": "Outgoing email jobs",
      "created_at": "2026-12-20T10:00:00Z",
      "updated_at": "2026-12-20T10:00:00Z"
    }
  ]
}
```

Only the schedulers of your project are listed. `scheduled` and `inflight` are the current number of tasks.

## Get

```bash
curl "https://scheduler.hola.cloud/schedulers/emails" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

Returns `{"scheduler": {...}}`, or `404 not_found`.

## Update

`PATCH` and `PUT` behave the same: send the fields you want to change.

```bash
curl -X PATCH "https://scheduler.hola.cloud/schedulers/emails" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"display_name": "Transactional emails"}'
```

Only `display_name` and `description` can change; an empty string clears them. The id cannot be renamed.

## Health

```bash
curl "https://scheduler.hola.cloud/schedulers/emails/health" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

```json
{"status": "ok", "ready": true, "scheduled": 3, "inflight": 1, "scheduler_id": "emails"}
```

## Delete

```bash
curl -X DELETE "https://scheduler.hola.cloud/schedulers/emails" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

Response `204 No Content`. The scheduler and all its tasks (scheduled and in flight) are discarded. Deleting `default` returns `400 validation_error`.

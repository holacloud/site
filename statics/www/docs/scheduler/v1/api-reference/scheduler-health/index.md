# Scheduler health

`GET /schedulers/{scheduler-id}/health`

Returns the number of scheduled and in-flight tasks of a scheduler. Requires a project credential (see [Authentication](/docs/scheduler/v1/api-reference/)).

## Example

```bash
curl "https://scheduler.hola.cloud/schedulers/jobs/health" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

Response `200 OK`:

```json
{"status": "ok", "ready": true, "scheduled": 4, "inflight": 1, "scheduler_id": "jobs"}
```

## Errors

| Status | Code | Meaning |
|--------|------|---------|
| 400 | `validation_error` | Invalid scheduler id |
| 404 | `not_found` | The scheduler does not exist |

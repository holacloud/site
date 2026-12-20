# List tasks

`GET /schedulers/{scheduler-id}/tasks`

Returns the scheduled and the in-flight tasks of a scheduler, as two separately paginated lists. Requires a project credential (see [Authentication](/docs/scheduler/v1/api-reference/)).

## Query parameters

| Parameter | Default | Description |
|-----------|---------|-------------|
| `scheduled_page` | 1 | Page of the `scheduled` list |
| `scheduled_per_page` | 25 | Page size of `scheduled` (at most 100) |
| `inflight_page` | 1 | Page of the `inflight` list |
| `inflight_per_page` | 25 | Page size of `inflight` (at most 100) |
| `label` | | Keeps tasks that have this label (case-insensitive) |
| `search` | | Keeps tasks whose id, labels or payload contain the text (case-insensitive, up to 256 characters) |

## Example

```bash
curl "https://scheduler.hola.cloud/schedulers/jobs/tasks?label=email" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

Response `200 OK`:

```json
{
  "scheduled": [
    {"id": "email-43", "future": "2026-12-20T10:20:00Z", "payload": {"to": "other@example.com"}, "labels": ["email"]}
  ],
  "inflight": [
    {"id": "email-42", "future": "2026-12-20T10:10:00Z", "lease_expires_at": "2026-12-20T10:11:30Z", "payload": {"to": "user@example.com"}, "labels": ["email"]}
  ],
  "scheduled_meta": {"page": 1, "per_page": 25, "total": 1, "total_pages": 1},
  "inflight_meta": {"page": 1, "per_page": 25, "total": 1, "total_pages": 1},
  "applied_filters": {"label": "email"}
}
```

`future` is the time the task became (or becomes) available; `lease_expires_at` is only present for in-flight tasks. `applied_filters` is only present when `label` or `search` is used.

## Errors

| Status | Code | Meaning |
|--------|------|---------|
| 400 | `validation_error` | A page parameter is not a positive integer, or a filter is too long |
| 404 | `not_found` | The scheduler does not exist |

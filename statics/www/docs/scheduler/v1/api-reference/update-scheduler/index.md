# Update scheduler (PUT)

`PUT /schedulers/{scheduler-id}`

Same handler as [`PATCH`](/docs/scheduler/v1/api-reference/patch-scheduler/): it changes only the fields you send (`display_name`, `description`) and keeps the others. Requires the owner role (see [Authentication](/docs/scheduler/v1/api-reference/)).

## Example

```bash
curl -X PUT "https://scheduler.hola.cloud/schedulers/jobs" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"display_name": "Jobs", "description": ""}'
```

Response `200 OK` with `{"scheduler": {...}}`, like `PATCH`.

## Errors

| Status | Code | Meaning |
|--------|------|---------|
| 400 | `invalid_json` | The body is not valid JSON |
| 400 | `validation_error` | No field sent, or a field too long |
| 404 | `not_found` | The scheduler does not exist |

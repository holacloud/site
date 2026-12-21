# Delete scheduler

`DELETE /schedulers/{scheduler-id}`

Deletes a scheduler of the project and discards all its tasks, scheduled and in flight. Requires the owner role (see [Authentication](/docs/scheduler/v1/api-reference/)).

## Example

```bash
curl -X DELETE "https://scheduler.hola.cloud/schedulers/jobs" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

Response: `204 No Content`.

## Errors

| Status | Code | Meaning |
|--------|------|---------|
| 400 | `validation_error` | Invalid id, or an attempt to delete the `default` scheduler |
| 404 | `not_found` | The project has no scheduler with that id |

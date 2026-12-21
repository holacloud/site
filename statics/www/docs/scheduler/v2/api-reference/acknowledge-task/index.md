# Acknowledge task

`DELETE /schedulers/{scheduler-id}/tasks/{task-id}`

Removes a task. Workers call it when they finish a reserved task; it also cancels a task that is still scheduled. Requires the owner role (see [Authentication](/docs/scheduler/v1/api-reference/)).

## Example

```bash
curl -X DELETE "https://scheduler.hola.cloud/schedulers/jobs/tasks/email-42" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

Response: `204 No Content`.

If the lease already expired, the task is back in the scheduled list and this call still removes it, even if another worker reserved it again in the meantime.

## Errors

| Status | Code | Meaning |
|--------|------|---------|
| 404 | `not_found` | The scheduler does not exist |
| 404 | `task_not_found` | The task does not exist (already acknowledged or never enqueued) |

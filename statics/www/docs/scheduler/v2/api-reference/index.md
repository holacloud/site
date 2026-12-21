# Scheduler API reference

Base URL: `https://scheduler.hola.cloud`

| Method | Path | Description |
|--------|------|-------------|
| GET | [/schedulers](/docs/scheduler/v1/api-reference/list-schedulers/) | List the project's schedulers |
| POST | [/schedulers](/docs/scheduler/v1/api-reference/create-scheduler/) | Create a scheduler |
| GET | [/schedulers/{scheduler-id}](/docs/scheduler/v1/api-reference/get-scheduler/) | Get a scheduler |
| PATCH | [/schedulers/{scheduler-id}](/docs/scheduler/v1/api-reference/patch-scheduler/) | Update a scheduler |
| PUT | [/schedulers/{scheduler-id}](/docs/scheduler/v1/api-reference/update-scheduler/) | Update a scheduler (same as PATCH) |
| DELETE | [/schedulers/{scheduler-id}](/docs/scheduler/v1/api-reference/delete-scheduler/) | Delete a scheduler and its tasks |
| GET | [/schedulers/{scheduler-id}/health](/docs/scheduler/v1/api-reference/scheduler-health/) | Task counts of a scheduler |
| POST | [/schedulers/{scheduler-id}/tasks](/docs/scheduler/v1/api-reference/enqueue-task/) | Enqueue a task |
| GET | [/schedulers/{scheduler-id}/tasks](/docs/scheduler/v1/api-reference/list-tasks/) | List scheduled and in-flight tasks |
| GET | [/schedulers/{scheduler-id}/tasks/stream](/docs/scheduler/v1/api-reference/task-stream/) | SSE stream of task snapshots |
| POST | [/schedulers/{scheduler-id}/tasks/reserve](/docs/scheduler/v1/api-reference/reserve-task/) | Reserve the next available task |
| DELETE | [/schedulers/{scheduler-id}/tasks/{task-id}](/docs/scheduler/v1/api-reference/acknowledge-task/) | Acknowledge (or cancel) a task |
| POST | [/schedulers/{scheduler-id}/tasks/{task-id}/extend](/docs/scheduler/v1/api-reference/extend-lease/) | Extend the lease of an in-flight task |
| POST | [/schedulers/{scheduler-id}/tasks/{task-id}/reschedule](/docs/scheduler/v1/api-reference/reschedule-task/) | Move a scheduled task to another time |
| GET | [/openapi.json](/docs/scheduler/v1/api-reference/openapi/) | OpenAPI document (public) |

## Authentication

Every endpoint under `/schedulers` needs a credential of a project, sent through Glue: a project API key (`Api-Key` and `Api-Secret` headers), a console session with `X-Project`, or a workload credential. See [Projects, API keys and identity](/docs/platform/identity/).

```bash
curl "https://scheduler.hola.cloud/schedulers" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

- Requests act on the project of the credential. `{scheduler-id}` is resolved in that project: schedulers of other projects answer `404`.
- Reads (`GET`, including the stream) need any identity of the project. Everything else, including reserve, extend, reschedule and acknowledge, needs the owner role, which every member and project API key has today.
- `/openapi.json` is public.

## Errors

Authentication errors use the platform format:

```json
{"error": {"code": "project_required", "message": "schedulers belong to a project and none was selected", "hint": "use a project API key, or send the X-Project header with a project you belong to", "docs_url": "https://hola.cloud/docs/projects"}}
```

| Status | Code | Meaning |
|--------|------|---------|
| 401 | `unauthenticated` | No credential, or an invalid one |
| 403 | `project_required` | The credential has no project (a session without `X-Project`) |
| 403 | `forbidden` | The caller is not an owner of the project |

The other errors are `{"code": "...", "message": "..."}`:

| Status | Code | Meaning |
|--------|------|---------|
| 400 | `invalid_json` | The body is not valid JSON |
| 400 | `validation_error` | A field or parameter is missing or invalid |
| 400 | `invalid_lease` | The lease extension is not positive |
| 404 | `not_found` | The scheduler does not exist in the project |
| 404 | `task_not_found` | The task does not exist (or is not in flight, for extend) |
| 409 | `conflict` | A scheduler with that id already exists |
| 409 | `task_already_exists` | A task with that id already exists in the scheduler |
| 409 | `task_in_flight` | The task is leased and cannot be rescheduled |
| 500 | `internal_error` | Unexpected error |

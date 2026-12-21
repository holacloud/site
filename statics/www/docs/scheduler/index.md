# Scheduler

Scheduler is a delayed task queue with leases. You enqueue a task with a JSON payload and a time (`future` or `delay`); when that time comes, a worker reserves the task for a work window, processes it and acknowledges it. If the worker does not acknowledge it in time, the task goes back to the queue and another worker can take it.

The API is served at `https://scheduler.hola.cloud`, through Glue, and every call needs a project credential:

```bash
curl "https://scheduler.hola.cloud/schedulers" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## Concepts

- **Scheduler**: a named queue (`jobs`, `emails`...). Schedulers belong to the project of the credential: each project has its own namespace, so two projects can both have a `jobs` scheduler and never see each other's tasks. Every project also has a `default` scheduler, created on first use, that cannot be deleted.
- **Task**: an `id` (unique in its scheduler), an optional JSON `payload`, up to 16 `labels` and the time it becomes available.
- **Lease**: reserving a task moves it to *in flight* for `worktime`. Acknowledge it (`DELETE`) to finish it, extend the lease if you need more time, or let it expire and the task is delivered again (at-least-once).

## Limits

- Schedulers and tasks are kept **in memory**: a restart of the service loses them. Use Scheduler for short-lived delayed work that you can enqueue again, not as durable storage.
- There are no recurring (cron) tasks: each task is delivered once per lease. To repeat work, enqueue a new task or reschedule it.
- Scheduler does not call your code: your workers poll `POST /schedulers/{id}/tasks/reserve`.

## In this section

- [Getting started](/docs/scheduler/v1/getting-started/): create a scheduler, enqueue, reserve and acknowledge a task.
- [Managing schedulers](/docs/scheduler/v1/managing-schedulers/): list, update and delete schedulers.
- [Task lifecycle](/docs/scheduler/v1/task-lifecycle/): states, leases, rescheduling and the SSE stream.
- [API reference](/docs/scheduler/v1/api-reference/): every endpoint.

Authentication is the same as in every service: see [Projects, API keys and identity](/docs/platform/identity/).

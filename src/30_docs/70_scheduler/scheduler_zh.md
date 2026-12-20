# Scheduler

Scheduler 是一个带 lease 的延迟任务队列。你为任务指定一个 JSON payload 和一个时间（`future` 或 `delay`）并将其入队；到达该时间后，worker 在一个工作窗口内预留该任务、处理它并确认完成。如果 worker 没有按时确认，任务会回到队列中，由其他 worker 接手。

API 通过 Glue 在 `https://scheduler.hola.cloud` 提供服务，每次调用都需要项目凭证：

```bash
curl "https://scheduler.hola.cloud/schedulers" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## 概念

- **Scheduler**：一个具名队列（`jobs`、`emails`……）。Scheduler 属于凭证所在的项目：每个项目都有自己的命名空间，因此两个项目可以各自拥有一个 `jobs` scheduler，并且永远看不到对方的任务。每个项目还有一个 `default` scheduler，在首次使用时创建，且不能删除。
- **任务**：一个 `id`（在其 scheduler 内唯一）、一个可选的 JSON `payload`、最多 16 个 `labels`，以及任务变为可用的时间。
- **Lease**：预留任务会使其在 `worktime` 期间处于 *进行中*（in flight）状态。通过确认（`DELETE`）来完成任务；如果需要更多时间可以延长 lease；如果让 lease 过期，任务会被再次投递（至少一次）。

## 限制

- Scheduler 和任务都保存在**内存**中：服务重启会丢失它们。请将 Scheduler 用于可以重新入队的短期延迟工作，而不是持久存储。
- 没有周期性（cron）任务：每个任务在每个 lease 中只投递一次。如需重复执行，请入队新任务或重新调度它。
- Scheduler 不会调用你的代码：由你的 worker 轮询 `POST /schedulers/{id}/tasks/reserve`。

## 本节内容

- [入门](/zh/docs/scheduler/v1/getting-started/)：创建 scheduler，入队、预留并确认一个任务。
- [管理 scheduler](/zh/docs/scheduler/v1/managing-schedulers/)：列出、更新和删除 scheduler。
- [任务生命周期](/zh/docs/scheduler/v1/task-lifecycle/)：状态、lease、重新调度和 SSE 流。
- [API 参考](/zh/docs/scheduler/v1/api-reference/)：所有端点。

认证方式与其他所有服务相同：参见[项目、API 密钥和身份](/zh/docs/platform/identity/)。

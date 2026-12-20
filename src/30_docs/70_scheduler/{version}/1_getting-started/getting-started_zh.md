# 入门

本指南创建一个 scheduler，入队一个延迟任务，像 worker 一样预留它并确认完成。

## 前提条件

- 一个项目 API 密钥（控制台：**project > API keys**），导出为环境变量：

```bash
export HOLA_API_KEY="your-api-key"
export HOLA_API_SECRET="your-api-secret"
```

- [curl](https://curl.se/)。

下面的每个请求都会发送 `Api-Key` 和 `Api-Secret` 标头。关于会话和 workload 凭证，请参阅[项目、API 密钥和身份](/zh/docs/platform/identity/)。

## 1. 创建 scheduler

```bash
curl -X POST "https://scheduler.hola.cloud/schedulers" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"id": "jobs", "display_name": "Background jobs"}'
```

响应 `201 Created`：

```json
{
  "scheduler": {
    "id": "jobs",
    "project_id": "project-123",
    "ready": true,
    "scheduled": 0,
    "inflight": 0,
    "display_name": "Background jobs",
    "created_at": "2026-12-20T10:00:00Z",
    "updated_at": "2026-12-20T10:00:00Z"
  }
}
```

该 scheduler 属于 API 密钥所在的项目。你也可以跳过这一步，直接使用每个项目都有的 `default` scheduler。

## 2. 入队任务

此任务在 10 秒后变为可用：

```bash
curl -X POST "https://scheduler.hola.cloud/schedulers/jobs/tasks" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"id": "email-42", "delay": "10s", "payload": {"to": "user@example.com"}, "labels": ["email"]}'
```

响应：`202 Accepted`，响应体为空。如需指定绝对时间，请使用 `future`（RFC 3339 时间）代替 `delay`。

## 3. 列出任务

```bash
curl "https://scheduler.hola.cloud/schedulers/jobs/tasks" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

```json
{
  "scheduled": [
    {"id": "email-42", "future": "2026-12-20T10:00:10Z", "payload": {"to": "user@example.com"}, "labels": ["email"]}
  ],
  "inflight": [],
  "scheduled_meta": {"page": 1, "per_page": 25, "total": 1, "total_pages": 1},
  "inflight_meta": {"page": 1, "per_page": 25, "total": 0, "total_pages": 0}
}
```

## 4. 预留任务

worker 请求下一个可用任务以及时长为 `worktime` 的 lease：

```bash
curl -X POST "https://scheduler.hola.cloud/schedulers/jobs/tasks/reserve" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"worktime": "30s"}'
```

如果暂时没有可用任务，请求最多等待 `worktime` 时长。响应 `200 OK`：

```json
{
  "id": "email-42",
  "payload": {"to": "user@example.com"},
  "lease_expires_at": "2026-12-20T10:00:40Z",
  "labels": ["email"]
}
```

如果在这段时间内没有任务变为可用，响应为 `204 No Content`。

## 5. 确认任务

工作完成后，在 lease 过期之前删除该任务：

```bash
curl -X DELETE "https://scheduler.hola.cloud/schedulers/jobs/tasks/email-42" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

响应：`204 No Content`。如果不确认，任务会在 lease 过期时回到队列中。

## 后续步骤

- [管理 scheduler](/zh/docs/scheduler/v1/managing-schedulers/)
- [任务生命周期](/zh/docs/scheduler/v1/task-lifecycle/)：延长 lease、重新调度、快照流。
- [API 参考](/zh/docs/scheduler/v1/api-reference/)

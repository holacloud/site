# 入队任务

`POST /schedulers/{scheduler-id}/tasks`

添加一个在指定时间变为可用的任务。需要 owner 角色（参见[认证](/zh/docs/scheduler/v1/api-reference/)）。

## 请求体

| 字段 | 类型 | 说明 |
|-------|------|-------------|
| `id` | string | 必填。在任务存在期间于 scheduler 内唯一 |
| `future` | string | 任务变为可用的 RFC 3339 时间 |
| `delay` | string | 从现在起的 Go 时长，例如 `30s`、`5m` 或 `1h30m` |
| `payload` | 任意 JSON | 可选。任务被预留时原样返回 |
| `labels` | string[] | 可选。最多 16 个标签，每个最多 64 个字符；重复项会被去除 |

`future` 和 `delay` 必须且只能发送一个。

## 示例

```bash
curl -X POST "https://scheduler.hola.cloud/schedulers/jobs/tasks" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"id": "email-42", "delay": "10m", "payload": {"to": "user@example.com"}, "labels": ["email"]}'
```

响应：`202 Accepted`，响应体为空。

## 错误

| 状态码 | Code | 含义 |
|--------|------|---------|
| 400 | `invalid_json` | 请求体不是有效的 JSON |
| 400 | `validation_error` | 缺少 `id`；同时提供或都未提供 `future` 和 `delay`；时间或时长无效；标签过多或过长 |
| 404 | `not_found` | scheduler 不存在 |
| 409 | `task_already_exists` | 具有该 id 的任务已处于已调度或进行中状态 |

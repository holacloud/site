# 确认任务

`DELETE /schedulers/{scheduler-id}/tasks/{task-id}`

移除一个任务。worker 在完成已预留的任务后调用它；它也可以取消仍处于已调度状态的任务。需要 owner 角色（参见[认证](/zh/docs/scheduler/v1/api-reference/)）。

## 示例

```bash
curl -X DELETE "https://scheduler.hola.cloud/schedulers/jobs/tasks/email-42" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

响应：`204 No Content`。

如果 lease 已经过期，任务会回到已调度列表中，此调用仍会将其移除，即使在此期间另一个 worker 已经再次预留了它。

## 错误

| 状态码 | Code | 含义 |
|--------|------|---------|
| 404 | `not_found` | scheduler 不存在 |
| 404 | `task_not_found` | 任务不存在（已被确认或从未入队） |

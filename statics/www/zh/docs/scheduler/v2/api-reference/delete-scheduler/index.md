# 删除 scheduler

`DELETE /schedulers/{scheduler-id}`

删除项目中的一个 scheduler，并丢弃其所有任务（已调度的和进行中的）。需要 owner 角色（参见[认证](/zh/docs/scheduler/v1/api-reference/)）。

## 示例

```bash
curl -X DELETE "https://scheduler.hola.cloud/schedulers/jobs" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

响应：`204 No Content`。

## 错误

| 状态码 | Code | 含义 |
|--------|------|---------|
| 400 | `validation_error` | id 无效，或尝试删除 `default` scheduler |
| 404 | `not_found` | 项目中没有具有该 id 的 scheduler |

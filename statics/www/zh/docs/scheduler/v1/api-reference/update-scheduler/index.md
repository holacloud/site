# 更新 scheduler（PUT）

`PUT /schedulers/{scheduler-id}`

与 [`PATCH`](/zh/docs/scheduler/v1/api-reference/patch-scheduler/) 使用同一个处理程序：只修改你发送的字段（`display_name`、`description`），其余字段保持不变。需要 owner 角色（参见[认证](/zh/docs/scheduler/v1/api-reference/)）。

## 示例

```bash
curl -X PUT "https://scheduler.hola.cloud/schedulers/jobs" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"display_name": "Jobs", "description": ""}'
```

响应 `200 OK`，返回 `{"scheduler": {...}}`，与 `PATCH` 相同。

## 错误

| 状态码 | Code | 含义 |
|--------|------|---------|
| 400 | `invalid_json` | 请求体不是有效的 JSON |
| 400 | `validation_error` | 未发送任何字段，或某个字段过长 |
| 404 | `not_found` | scheduler 不存在 |

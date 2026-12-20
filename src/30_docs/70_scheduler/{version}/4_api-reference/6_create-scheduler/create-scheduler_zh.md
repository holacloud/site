# 创建 scheduler

`POST /schedulers`

在凭证所在的项目中创建一个 scheduler。需要 owner 角色（参见[认证](/zh/docs/scheduler/v1/api-reference/)）。

## 请求体

| 字段 | 类型 | 说明 |
|-------|------|-------------|
| `id` | string | 必填。最多 64 个字母、数字、`-` 或 `_`。在项目内唯一 |
| `display_name` | string | 可选，最多 128 个字符 |
| `description` | string | 可选，最多 512 个字符 |

## 示例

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

## 错误

| 状态码 | Code | 含义 |
|--------|------|---------|
| 400 | `invalid_json` | 请求体不是有效的 JSON |
| 400 | `validation_error` | `id` 缺失或无效，或某个文本字段过长 |
| 409 | `conflict` | 项目中已存在具有该 id 的 scheduler |

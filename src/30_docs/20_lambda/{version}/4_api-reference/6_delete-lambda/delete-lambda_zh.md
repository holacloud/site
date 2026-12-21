# 删除 Lambda

`DELETE /api/v0/lambdas/{lambda_id}` 永久删除一个 lambda。其路由立即停止提供。

需要 lambda 所属项目的 owner 角色。参见[认证](../)。

## 路径参数

| 参数 | 类型 | 说明 |
|-----------|------|-------------|
| `lambda_id` | string | Lambda 标识符 |

## 示例

```bash
curl -X DELETE "https://lambda.hola.cloud/api/v0/lambdas/6f1c2a8e-3b4d-4e5f-9a7b-1c2d3e4f5a6b" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## 响应

`200`，返回被删除的 lambda（与[获取 Lambda](../get-lambda/) 的对象相同）。

## 错误

| 状态 | 响应体 | 原因 |
|--------|------|-------|
| 401 | `{"error": {"code": "unauthenticated", ...}}` | 没有凭证 |
| 403 | `{"error": {"code": "forbidden", ...}}` | Lambda 属于其他项目，或缺少 owner 角色 |
| 404 | `{"error": "Lambda '<id>' not found"}` | 没有该 id 的 lambda |
| 502 | `{"error": "Could not delete the lambda"}` | 无法从数据库中删除该 lambda |

# Mux 预览

`/mux/{project_id}/*` 在 Lambda API host 上提供项目的路由，按与项目 host 相同的方式匹配 method 和 path：`/mux/project-123/api/hello` 由路径为 `/api/hello` 的 lambda 提供。控制台编辑器用它来预览 lambda。

它被刻意限制，因为它运行在 Lambda API 的源（origin）上，访问者的会话在那里有效：

- 它需要**用户会话**（控制台 cookie）。使用 API 密钥或 workload 时，每个匹配的路由都返回 `403`。
- 它只提供**调用用户自己创建的** lambda。由他人创建的 lambda 的路由返回 `403 forbidden`，并提示使用项目域名。

要调用项目的 lambda，请使用项目的 host（参见[调用 Lambda 函数](../../invoking-functions/)）。

## 路径参数

| 参数 | 类型 | 说明 |
|-----------|------|-------------|
| `project_id` | string | 项目 id（对于在项目功能出现之前创建的 lambda，为 owner 的用户 id） |
| `*` | path | 路由路径 |

## 示例

```bash
curl "https://lambda.hola.cloud/mux/project-123/api/hello?name=Ana" \
  -H "Cookie: YOUR_SESSION_COOKIE"
```

## 响应

Lambda 自身的响应。没有 lambda 提供该路径时，返回 `404` `lambda_not_found`；路径存在但方法不同时，返回 `405` `method_not_allowed`。见[调用函数](/zh/docs/lambda/v1/invoking-functions/)。

## 错误

| 状态 | Code | 原因 |
|--------|------|-------|
| 401 | `unauthenticated` | 没有凭证 |
| 403 | `forbidden` | 匹配到的 lambda 不是调用用户创建的 |

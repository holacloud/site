# 控制台 API 参考

控制台是一个部署在 `https://console.hola.cloud` 的 Web 应用。它没有用于管理你资源的自有 API：界面使用你的会话和 `X-Project` 标头调用各服务的公开 API（`projects.hola.cloud`、`inceptiondb.hola.cloud`、`lambda.hola.cloud`、`files.hola.cloud`……）。

## 认证

下列端点是公开的，不需要凭证。如需在脚本中操作你的资源，请使用项目 API 密钥调用各服务：参见[项目、API 密钥和身份](/zh/docs/platform/identity/)。

## 端点

| 方法 | 路径 | 说明 |
|--------|------|-------------|
| `GET` | `/version` | [控制台的版本](/zh/docs/console/v1/api-reference/get-version/) |
| `GET` | `/fakeapi/...` | [用于本地开发的固定演示数据](/zh/docs/console/v1/api-reference/fake-api/) |

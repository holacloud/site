# 获取数据库

`GET /v1/databases/{databaseId}` · 项目 API key 或控制台

请发送**项目** API key 的 `Api-Key` 和 `Api-Secret`（[控制台](https://console.hola.cloud/) → 你的项目 → API keys），或在容器中使用其[自身凭证](/zh/docs/platform/workload-identity/)调用。单个数据库的 API key 在这里无效。

返回数据库。只有已登录控制台的所有者才能看到 `owners` 和 `api_keys`（从不包含密钥的 secret）。

```json
{"id":"df355e63-4eb4-45cd-bcef-790755609208","name":"my-app","creation_date":"2026-10-28T05:27:03.539038505Z","owners":["owner-1"],"api_keys":[{"name":"backend","key":"4fdd0267-fded-4d51-b1a2-e7674e02126e","creation_date":"2026-10-28T05:30:12Z"}]}
```

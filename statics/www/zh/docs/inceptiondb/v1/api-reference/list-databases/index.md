# 列出数据库

`GET /v1/databases` · 项目 API key 或控制台

请发送**项目** API key 的 `Api-Key` 和 `Api-Secret`（[控制台](https://console.hola.cloud/) → 你的项目 → API keys），或在容器中使用其[自身凭证](/zh/docs/platform/workload-identity/)调用。单个数据库的 API key 在这里无效。

返回该项目的数据库。

```json
[{"id":"df355e63-4eb4-45cd-bcef-790755609208","name":"my-app","owners_length":1}]
```

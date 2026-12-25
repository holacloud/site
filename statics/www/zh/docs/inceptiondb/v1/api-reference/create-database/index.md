# 创建数据库

`POST /v1/databases` · 项目 API key 或控制台

请发送**项目** API key 的 `Api-Key` 和 `Api-Secret`（[控制台](https://console.hola.cloud/) → 你的项目 → API keys），或在容器中使用其[自身凭证](/zh/docs/platform/workload-identity/)调用。单个数据库的 API key 在这里无效。

| 请求体字段 | 类型 | 含义 |
|---|---|---|
| `name` | string | 数据库名称。 |

请求体：

```json
{"name": "my-app"}
```

响应 `201 Created`。`id` 就是 `INCEPTIONDB_DATABASE` 的值：

```json
{"id":"df355e63-4eb4-45cd-bcef-790755609208","name":"my-app","creation_date":"2026-10-28T05:27:03.539038505Z"}
```

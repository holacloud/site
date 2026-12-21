# 入门

本指南会创建一个项目配置，通过 API 和 lambda 读取它，然后删除它。你需要一个项目 API 密钥：在控制台中创建（**project > API keys**），并将其保存在两个环境变量中。

```bash
export HOLA_API_KEY="your-api-key"
export HOLA_API_SECRET="your-api-secret"
```

## 1. 创建配置

```bash
curl -X POST "https://config.hola.cloud/v0/configs" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{"entries": {"database.host": {"value": "db.example.com", "description": "Primary database"}, "feature.newCheckout": {"value": "true", "description": "Enable the new checkout"}}}'
```

响应为 `201 Created`，内容是新配置：

```json
{
  "id": "3f8a2b1c-6d4e-4f5a-9b8c-7d6e5f4a3b2c",
  "project_id": "project-123",
  "entries": {
    "database.host": {"description": "Primary database", "value": "db.example.com", "isSecret": false},
    "feature.newCheckout": {"description": "Enable the new checkout", "value": "true", "isSecret": false}
  }
}
```

该配置属于 API 密钥所在的项目。每个 `value` 都是字符串。

## 2. 读取配置

```bash
curl "https://config.hola.cloud/v0/configs/3f8a2b1c-6d4e-4f5a-9b8c-7d6e5f4a3b2c" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

`GET /v0/configs` 列出项目的所有配置。

## 3. 在 lambda 中读取

在 HolaCloud 上运行的代码使用其 workload 凭证读取所在项目的配置，无需 API 密钥（参见 [Workload 身份](/zh/docs/platform/workload-identity/)）：

```javascript
var r = hola.fetch("config", "/v0/configs/3f8a2b1c-6d4e-4f5a-9b8c-7d6e5f4a3b2c", { method: "GET" });
if (r.error || r.statusCode >= 300) {
  console.error("config failed: " + (r.error || r.body));
}
var config = JSON.parse(r.body);
var dbHost = config.entries["database.host"].value;
```

## 4. 删除配置

```bash
curl -X DELETE "https://config.hola.cloud/v0/configs/3f8a2b1c-6d4e-4f5a-9b8c-7d6e5f4a3b2c" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

响应是被删除的配置。

## 后续步骤

- [管理 Config](/zh/docs/config/v1/managing-configs/)：修改配置和用户偏好。
- [API 参考](/zh/docs/config/v1/api-reference/)。

<h1>Lambda 入门</h1>

本指南使用 Lambda API 创建一个 JavaScript lambda，对其进行测试，并将其发布到你项目的某个 host 上。

## 前提条件

- 一个 HolaCloud 项目和一个项目 API 密钥（在控制台的 **project > API keys** 中），并导出为 `HOLA_API_KEY` 和 `HOLA_API_SECRET`。参见[项目、API 密钥和身份](/zh/docs/platform/identity/)。
- 本机已安装 [curl](https://curl.se/)。

## 第 1 步：创建 Lambda

JavaScript lambda 是一个脚本：它用 `query()` 等函数读取请求，用 `write()` 写入响应（参见 [JavaScript runtime](../runtime/)）。

```bash
curl -X POST "https://lambda.hola.cloud/api/v0/lambdas" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "hello",
    "language": "javascript",
    "method": "GET",
    "path": "/api/hello",
    "code": "setHeader(\"Content-Type\", \"application/json\");\nwrite(JSON.stringify({ message: \"Hello, \" + (query(\"name\") || \"world\") }));"
  }'
```

响应：

```json
{
  "id": "6f1c2a8e-3b4d-4e5f-9a7b-1c2d3e4f5a6b",
  "created_timestamp": 1766223000123456789,
  "owner": "user-123",
  "project_id": "project-123",
  "name": "hello",
  "language": "javascript",
  "code": "setHeader(\"Content-Type\", \"application/json\");\nwrite(JSON.stringify({ message: \"Hello, \" + (query(\"name\") || \"world\") }));",
  "method": "GET",
  "path": "/api/hello"
}
```

保存 `id`：它就是其他端点中的 `lambda_id`。

## 第 2 步：列出 Lambda

```bash
curl "https://lambda.hola.cloud/api/v0/lambdas" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

```json
[
  {"id": "6f1c2a8e-3b4d-4e5f-9a7b-1c2d3e4f5a6b", "name": "hello", "method": "GET", "path": "/api/hello"}
]
```

## 第 3 步：测试

`/api/v0/run/{lambda_id}` 运行 lambda，并返回其输出及 console 日志：

```bash
curl "https://lambda.hola.cloud/api/v0/run/6f1c2a8e-3b4d-4e5f-9a7b-1c2d3e4f5a6b?name=Ana" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

```json
{"body": "{\"message\":\"Hello, Ana\"}", "elapsed": "1.2ms", "logs": null}
```

## 第 4 步：发布到你的 host

项目的 host 通过 `lambda` router 提供其 lambda。在控制台或通过 Projects API 为项目的 router 添加一个 `/api` 的 router（参见[路由和静态网站](/zh/docs/platform/routing/)）：

```json
{"type": "lambda", "hosts": [{"name": "app.example.com"}], "paths": ["/api"], "config": {}}
```

现在任何人都可以按其 method 和 path 调用该 lambda：

```bash
curl "https://app.example.com/api/hello?name=Ana"
```

```json
{"message":"Hello, Ana"}
```

[hola CLI](/zh/docs/cli/) 可以根据 `hola.yaml` 文件完成以上所有操作：它从本地 `.js` 文件创建 lambda 并设置路由。

## 后续步骤

- [JavaScript runtime](../runtime/)：lambda 可用的全部函数及其限制。
- [管理 Lambda 函数](../managing-functions/)：更新代码和路由，删除 lambda。
- [调用 Lambda 函数](../invoking-functions/)：路由如何匹配请求，以及测试端点。

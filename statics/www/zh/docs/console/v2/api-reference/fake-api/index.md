# Fake API

固定的模拟响应，使控制台无需真实服务即可运行。界面只有在 `localhost` 上打开时才会使用它们（在控制台仓库中执行 `make run`，地址为 `http://localhost:8080`）；在其他任何地方都会调用真实的 API。

它们不需要凭证，并且总是返回相同的数据：与你的项目无关。

## 路由

| 方法 | 路径 | 替代 |
|--------|------|----------|
| `GET` | `/fakeapi/authapi/auth/me` | 当前登录的用户 |
| `GET` | `/fakeapi/projectsapi/v0/projects` | `GET https://projects.hola.cloud/v0/projects` |
| `GET` | `/fakeapi/projectsapi/v0/projects/{projectid}` | `GET https://projects.hola.cloud/v0/projects/{projectid}` |
| `GET` | `/fakeapi/inceptionapi/v1/databases` | `GET https://inceptiondb.hola.cloud/v1/databases` |
| `GET` | `/fakeapi/inceptionapi/v1/databases/{databaseid}/collections` | `GET https://inceptiondb.hola.cloud/v1/databases/{databaseid}/collections` |
| `GET` | `/fakeapi/lambdasapi/api/v0/lambdas` | `GET https://lambda.hola.cloud/api/v0/lambdas` |
| `GET` | `/fakeapi/filesapi/v1/buckets` | `GET https://files.hola.cloud/v1/buckets` |

`/fakeapi/` 下的其他路径均返回 `404`。

## 示例

```bash
curl "https://console.hola.cloud/fakeapi/authapi/auth/me"
```

```json
{
  "email": "fulanez@gmail.com",
  "id": "user-1234",
  "nick": "fulanez",
  "picture": "https://lh3.googleusercontent.com/a-/ACNPEu8h8e8wfcL1Hsk4JbFsROFXIBNIllOFLLPnWEDWV2s=s96-c"
}
```

```bash
curl "https://console.hola.cloud/fakeapi/lambdasapi/api/v0/lambdas"
```

```json
[
  {
    "id": "a663e1f1-e5cb-4fc2-b846-53f2cc7574c9",
    "method": "GET",
    "name": "Index",
    "path": "/"
  }
]
```

真实响应包含更多条目；示例只显示第一条。

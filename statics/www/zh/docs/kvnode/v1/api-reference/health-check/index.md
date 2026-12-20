# 健康检查

`GET /healthz`、`GET /livez`、`GET /startupz`、`GET /readyz`

公开的探针：不需要凭证。它们只报告节点是否响应，不提供关于节点的详细信息。

## 示例

```bash
curl "https://kvnode.hola.cloud/healthz"
```

响应 `200 OK`：

```json
{"ok": true}
```

`/healthz`、`/livez` 和 `/startupz` 在进程运行期间返回 `200`。`/readyz` 在节点尚未准备好提供服务时（例如尚未与其父节点同步的 replica）返回 `503` 和 `{"ok": false}`。

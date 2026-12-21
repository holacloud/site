# KVNode

KVNode 是一个存储 JSON 值的键值存储。你的项目有自己的 **collection**；每个 collection 包含若干 **key**，每个 key 保存一个带版本的 JSON 值。每次写入都会返回一个新版本，你可以用它实现乐观并发（`If-Match`）和条件读取（`ETag`）。

API 通过 Glue 在 `https://kvnode.hola.cloud` 提供服务，使用与平台其他部分相同的凭证：

```bash
curl "https://kvnode.hola.cloud/v1/collections" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

## 工作原理

- **Collection 属于凭证所在的项目**。两个项目可以各自拥有一个 `sessions` collection：每个项目只能看到自己的。KVNode 在内部将它们存储为 `<project-id>.<collection>`，但你始终使用短名称。
- **Key** 是任意非空的 UTF-8 字符串，最长 4096 字节，可以包含 `/`。**值**是任意 JSON 值，最大 1 MiB。
- **版本**：每个 key 都有一个版本号，每次写入或删除都会使其增长。写入返回 `{"ok": true, "seq": ..., "version": ...}` 以及一个 `ETag` 标头。
- **持久性**：写入在被确认之前会先写入预写日志（write-ahead log）。

读取需要该项目的任意身份；写入和删除需要 owner 角色，目前每个成员和每个项目 API 密钥都拥有该角色。参见[项目、API 密钥和身份](/zh/docs/platform/identity/)。

## 使用场景

- 应用配置和功能开关。
- 按 key 快速读取的会话或状态存储。
- 使用乐观并发更新的小型文档。

## 本节内容

- [入门](/zh/docs/kvnode/v1/getting-started/)：创建 collection，写入、读取、列出和删除 key。
- [Collections 与 Keys](/zh/docs/kvnode/v1/collections-and-keys/)：命名规则、分页、版本和条件写入。
- [API 参考](/zh/docs/kvnode/v1/api-reference/)：所有端点。

## 运维端点

KVNode 还为运行节点的人员提供了一些端点：状态、指标以及节点之间的复制流（`/v1/status`、`/v1/metrics`、`/metrics`、`/v1/replicate`）。它们需要运维令牌，项目凭证无法使用，会收到 `403 forbidden`。

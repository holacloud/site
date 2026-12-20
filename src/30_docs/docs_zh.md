# 文档

欢迎使用 HolaCloud 文档。在这里，你可以找到平台服务的指南和 API 参考。

## 快速入门

如果你刚接触 HolaCloud，请从[平台概览](/zh/docs/platform/)开始：每个资源都属于一个项目，一个项目 API 密钥适用于所有服务，Glue 将你项目的 host 路由到你的 lambda、静态网站和容器。然后使用 [hola CLI](/zh/docs/cli/) 在 `hola.yaml` 文件中描述你的项目，并用一条命令完成部署。

**第一次使用？**[部署你的第一个应用](/zh/docs/cli/starter/)大约需要 15 分钟：克隆一个使用所有服务（静态网站、lambda、数据库、bucket、容器、配置、secret、日志和用户登录）的入门 repository，并把它部署到你的项目。

下面的每项服务都有自己的入门指南、概念文档和 API 参考，涵盖 endpoint 详情、请求示例和错误码。部分服务仍在演进，因此 API 参考应结合当前实现说明一起阅读。

## 平台

### [平台概览](/zh/docs/platform/)
项目、凭证、签名身份、统一的错误格式以及各服务的 host。

### [项目、API 密钥和身份](/zh/docs/platform/identity/)
项目 API 密钥、会话、Glue 为每个请求签名的身份，以及每个资源的归属。

### [项目日志](/zh/docs/platform/project-logs/)
每个项目的 logger，包含 lambda、容器的日志以及 Glue 的访问日志。

### [Workload 身份](/zh/docs/platform/workload-identity/)
Lambda（`hola.fetch`）和容器（`HOLA_TOKEN_URL`）如何在不使用 API 密钥的情况下调用平台。

### [路由和静态网站](/zh/docs/platform/routing/)
带路径前缀的 router、来自 bucket 的静态网站、容器 router，以及使用 API 密钥的 Projects API。

### [部署你的第一个应用（starter）](/zh/docs/cli/starter/)
一步步来：克隆 hola-starter、创建项目、登录、plan、deploy、检查每项服务、secret、日志、第二个项目和本地开发。

### [hola CLI](/zh/docs/cli/)
项目即代码：`hola.yaml` 清单、`plan`/`deploy`、日志、通过 `hola dev` 运行的本地云，以及面向 AI 智能体的 MCP 服务器。

## 服务

### [InceptionDB](/zh/docs/inceptiondb/)
NoSQL 文档数据库。使用动态结构、集合和索引存储并查询 JSON 文档。非常适合需要灵活数据模型的应用。

### [Lambda](/zh/docs/lambda/)
函数执行平台。JavaScript 函数和静态资源由项目 host 的路由提供服务。

### [Files](/zh/docs/files/)
文件存储 API。上传、下载、列出、查看和删除按 bucket 组织的文件。

### [Config](/zh/docs/config/)
配置 API。项目配置（带名称的字符串条目，v0）和每个用户的偏好设置（v1）。

### [InstantLogs](/zh/docs/logs/)
实时日志采集与流式传输。每个项目都有自己的 logger；采集 raw 或 framed logs，使用正则表达式过滤，并流式读取事件。

### [Tailon](/zh/docs/queues/)
消息队列 API。每个项目的内存队列：写入 JSON 消息，并以换行分隔的 JSON 读取。

### [Scheduler](/zh/docs/scheduler/)
延迟任务队列。入队一次性延迟任务，使用 lease 预留任务，并流式读取 scheduler snapshots。

### [KVNode](/zh/docs/kvnode/)
每个项目的键值存储：JSON 值的 collection，支持带版本的写入。

### [控制台](/zh/docs/console/)
Web 控制台：项目、API 密钥、host 和 router，以及每个服务的标签页。

### [Glue2](/zh/docs/glue2/)
位于每个服务前面的网关：对每个请求只认证一次（会话、项目 API 密钥、workload 凭证），对调用方身份进行签名，路由 host 和路径，并写入每个项目的访问日志。

### [Holamail](/zh/docs/holamail/)
基础 SMTP 测试服务器。接收并记录 SMTP 消息，用于测试和开发。

### [Run](/zh/docs/run/)
Docker 容器：push 到项目 registry 即完成部署，容器由 `container` router 提供服务。部署、回滚、停止和恢复服务，并管理配置、secrets 和卷备份。

## API 参考

每项服务都包含 API 参考章节：

- 端点描述与 HTTP 方法
- 认证要求
- JSON 格式的请求和响应示例
- 错误码表
- 每个端点的 `curl` 示例

浏览侧边栏以访问任意服务，或使用顶部导航栏中的产品链接。

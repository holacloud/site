# 管理项目和服务

项目拥有你在 HolaCloud 中创建的资源（数据库、lambda、bucket、Run 服务、logger……）以及为它们提供服务的 host。控制台中的一切操作都在所选项目内进行。

## 创建和切换项目

登录后以及未选择任何项目时会显示项目列表。**新建项目**会要求输入名称并创建项目；你会成为它的 owner，项目会获得一个免费子域名。点击任意项目即可切换到该项目。

控制台使用你的会话调用 Projects API，因此你也可以在脚本中执行相同操作：

```bash
curl -X POST "https://projects.hola.cloud/v0/projects" \
  -H "Cookie: YOUR_SESSION_COOKIE" \
  -H "Content-Type: application/json" \
  -d '{"name": "My project"}'
```

`GET /v0/projects` 列出你的项目。创建和删除项目需要会话：项目 API 密钥只能读取其所属项目并替换其 router。

## 项目设置

**Projects API** 标签页用于管理所选项目：

- **API 密钥**：创建、轮换和删除项目 API 密钥。参见[管理 API 密钥](/zh/docs/glue2/v1/api-keys/)。
- **Owner**：可以在项目中工作的用户。
- **域名**：项目的 host，包括验证后的自有域名。
- **Router**：决定由什么为每个 host 和路径提供服务（lambda、来自 bucket 的静态网站、Run 容器或代理）。参见[路由和静态网站](/zh/docs/platform/routing/)。

## 项目的服务

其他标签页和侧边栏作用于所选项目的资源：InceptionDB 数据库、lambda、Config、Files bucket，以及底部面板中的[项目日志](/zh/docs/platform/project-logs/)。项目的每种身份可以做什么，参见[项目、API 密钥和身份](/zh/docs/platform/identity/)。

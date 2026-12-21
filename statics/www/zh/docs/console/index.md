# 控制台

控制台是 HolaCloud 的 Web 界面，地址为 [https://console.hola.cloud](https://console.hola.cloud)。它将一个项目各服务的界面集中在一处：数据库、lambda、配置、文件以及项目本身，下方还有项目的实时日志。

![控制台仪表板](/img/console.png)

## 功能

### 项目
使用 Google 或 GitHub 登录后，你可以看到自己的项目并创建新项目。之后打开的所有内容都作用于所选项目：控制台会在每个请求中发送该项目（`X-Project`）。

### 项目资源
侧边栏列出项目的 InceptionDB 数据库（及其集合）、Files bucket 和 lambda。每一项都在自己的标签页中打开。

### 服务标签页
固定的标签页为所选项目嵌入各服务的界面：**InceptionDB**、**Lambdas**、**Config**、**Files** 和 **Projects API**。最后一个用于管理项目：host 和域名、router、owner 以及 API 密钥。

### 实时日志
底部面板实时显示来自 InstantLogs 的[项目日志](/zh/docs/platform/project-logs/)：lambda 和容器的输出以及 Glue 的访问日志。

## 后续步骤

- [快速入门](/zh/docs/console/v1/getting-started/)
- [管理项目](/zh/docs/console/v1/managing-projects/)

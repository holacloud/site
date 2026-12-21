# 控制台快速入门

控制台是 HolaCloud 的 Web 界面。它将一个项目的各项服务并排展示：数据库、lambda、配置和文件，以及项目设置和实时日志。

![控制台仪表板](/img/console.png)

## 登录

打开 [https://console.hola.cloud](https://console.hola.cloud)，使用 Google 或 GitHub 登录。会话保存在适用于 HolaCloud 各 host 的 cookie 中，因此控制台中嵌入的各服务界面也会使用它。

## 选择项目

登录后可以看到你的项目。如果还没有项目，控制台会请你输入名称并创建第一个项目。点击某个项目即可打开它：项目 ID 会写入控制台的 URL，控制台发出的每个请求都会在 `X-Project` 标头中携带它。

## 使用项目

- **侧边栏**列出项目的数据库（展开可查看其集合）、bucket 和 lambda。点击其中一项即可在新标签页中打开。
- 固定的**标签页**为所选项目嵌入 InceptionDB、Lambdas、Config、Files 和 Projects API。
- 底部的**日志面板**实时显示[项目日志](/zh/docs/platform/project-logs/)；可以点击箭头将其折叠。

## 使用 API

控制台所做的一切都通过各服务的公开 API 完成。如需自动化，请在 **Projects API** 标签页中创建项目 API 密钥，然后直接调用各服务：

```bash
curl "https://inceptiondb.hola.cloud/v1/databases" \
  -H "Api-Key: $HOLA_API_KEY" \
  -H "Api-Secret: $HOLA_API_SECRET"
```

参见[项目、API 密钥和身份](/zh/docs/platform/identity/)。

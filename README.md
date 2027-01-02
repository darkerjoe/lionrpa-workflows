# LionRPA Workflows

LionRPA 的平台业务 workflow 仓库，独立于 RPA core 和业务消费方。

> 本仓库只保留最小入口文档和代码。完整架构、API、测试、部署、运维和 ADR 统一放在：
> `C:\doc-workspace\lionrpa\workflows\`
>
> 当前状态：`wechat/videos/publish`（含发布后自动回填）、只读首版 `wechat/videos/crawl`、只读登录检查 `wechat/videos/login`，以及 `wechat.leaders.crawl`、`wechat.leader_products.crawl`、`wechat.merchants.crawl` 已实现，输入使用 `account_id`；三个 store 数据 workflow 已用独立测试账号完成真实页面验证；已提供 JSON workflow 配置加载器、账号巡检 Worker、账号创建/扫码登录 CLI、账号/任务 HTTP API（含异步登录会话、任务优先级/恢复/取消/事件、多 consumer 认证/审计/限流）、任务 Worker/入队 CLI 和账号 Profile 跨进程锁；通过 Windows 与 Linux + Chrome stable 159 的 mock 平台测试。新增小红书与 WeChat 采集 workflow 的 core `v0.15.0` canonical 数据集契约：worker 在采集任务成功后自动投影并合并到 canonical store；当前覆盖 XHS note/comment、WeChat video/leader/leader_product/merchant；标准数据集 API 位于 core `lionrpa-dataset-api`，支持限流与审计；入库按冻结 JSON Schema 校验，历史任务可用 core `lionrpa-dataset-backfill` 回填；task worker/account keeper 已接入带 HMAC 签名的 webhook 告警；账号 API 提供 `healthz`/`readyz`，核心提供 `lionrpa-status` 运维快照和 `lionrpa-backup`/`lionrpa-restore` 离线备份恢复；Linux 生产部署模板位于 core `deploy/`；API 审计支持 trusted proxy 真实客户端 IP 和双 Token 轮换。

## 模块

```text
wechat/          微信平台 module
  configs/       微信 workflow 非密钥配置示例
  config/        workflow 配置加载器
  cmd/wechat-account-keeper  账号巡检参考 Worker
  cmd/wechat-account-admin   账号创建/列表/扫码登录 CLI
  cmd/wechat-account-api     账号 HTTP API（Bearer Token；创建/列表/异步登录）
  cmd/wechat-task-worker     文件任务队列 Worker（publish/crawl/login/store data）
  cmd/wechat-task-enqueue    任务入队 CLI
xiaohongshu/     小红书平台 module
  cmd/xiaohongshu-task-worker 小红书任务 Worker（采集成功后写入 canonical store）
```

当前 workflow：

```text
wechat/videos/publish          已实现（从 wechat-channels.publish 迁移）
wechat/videos/crawl            已实现（只读首版，真实页面选择器待验证）
wechat/videos/login            已实现（只读登录检查；支持按名称选择视频号账号）
wechat/creators/crawl          已实现（视频号资料与头像采集）
wechat/leaders/crawl           已实现（团长近30天数据中心）
wechat/leader_products/crawl   已实现（团长商品·商家供货）
wechat/merchants/crawl         已实现（商家资料与商品数）
```

`publish`、`crawl`、`login` 只是当前首批 workflow，不是动作全集。workflow 输入使用 RPA 账号 ID（`account_id`），不接收裸 browser Profile；账号持久化与 dayushijie 用户绑定边界见 `C:\doc-workspace\lionrpa\docs\accounts.md`。完整目录规则见 `C:\doc-workspace\lionrpa\docs\workflow-layout.md`，发布流程说明见 `C:\doc-workspace\lionrpa\workflows\docs\wechat-videos-publish.md`，登录检查见 `C:\doc-workspace\lionrpa\workflows\docs\wechat-videos-login.md`，store 数据采集见 `C:\doc-workspace\lionrpa\workflows\docs\wechat-store-data.md`。

## 相关仓库

```text
RPA core           git@github.com:darkerjoe/lionrpa.git
Workflow packs     git@github.com:darkerjoe/lionrpa-workflows.git
文档中心           C:\doc-workspace\lionrpa\
```

所有远端统一使用 SSH 地址。

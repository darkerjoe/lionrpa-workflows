# LionRPA Workflows

LionRPA 的平台业务 workflow 仓库，独立于 RPA core 和业务消费方。

> 本仓库只保留最小入口文档和代码。完整架构、API、测试、部署、运维和 ADR 统一放在：
> `C:\doc-workspace\lionrpa\workflows\`
>
> 当前状态：平台 Go module 骨架已建立；动作实现待 RPA Web 通道适配器完成后开始。

## 模块

```text
wechat/          微信平台 module
xiaohongshu/     小红书平台 module
```

首批真实 workflow 计划：

```text
wechat/videos/publish    从 wechat-channels.publish 迁移
wechat/videos/crawl      新增
```

`publish`、`crawl` 只是当前首批 workflow，不是动作全集。完整目录规则见 `C:\doc-workspace\lionrpa\docs\workflow-layout.md`。

## 相关仓库

```text
RPA core           git@github.com:darkerjoe/lionrpa.git
Workflow packs     git@github.com:darkerjoe/lionrpa-workflows.git
文档中心           C:\doc-workspace\lionrpa\
```

所有远端统一使用 SSH 地址。

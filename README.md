# LionRPA Workflows

LionRPA 的平台业务工作流仓库。它独立于 RPA core，按 `platform/product/action` 组织，每个平台一个 Go module。

> 状态：目录骨架已建立；Web/browser 通道适配器与 RPA core 任务运行能力完成后，再实现并迁移具体动作。当前不放置空的 publish/crawl 实现。

## 目录

```text
wechat/                        微信平台 module
  videos/                      视频号产品线
    publish/                   自动发布（待实现）
    crawl/                     数据抓取（待实现）
  moments/                     朋友圈产品线
    publish/                   自动发布（待实现）
    crawl/                     数据抓取（待实现）
  internal/platform/           微信平台共享能力（待需要时创建）
xiaohongshu/                   小红书平台 module
```

规则：

- 每个平台一个 Go module；
- `videos` 表示视频号，`moments` 表示朋友圈；
- `channel` 保留给 RPA 的执行通道（Web/Desktop/APP），不作为产品线目录；
- 工作流依赖 RPA core 的 workflow/channel SPI，不依赖 browser、桌面或移动适配器的内部类型；
- 平台共享代码放在该平台自己的 `internal/` 下，不建跨平台 `common/utils`。

## 文档

- [ARCHITECTURE.md](ARCHITECTURE.md)
- [api/README.md](api/README.md)
- [docs/workflow-layout.md](docs/workflow-layout.md)
- [docs/test-guide.md](docs/test-guide.md)
- [docs/deployment.md](docs/deployment.md)
- [docs/operations.md](docs/operations.md)
- [ADR/0001-platform-workflow-layout.md](ADR/0001-platform-workflow-layout.md)

## 迁移计划

```text
wechat-channels.publish  ->  wechat/videos/publish
新增                      ->  wechat/videos/crawl
```

旧模块已发布时保留兼容包装与迁移说明；具体实现待 RPA Web Channel 适配器和 core 运行能力就绪后进行。

## 相关项目

- RPA core 代码：`C:\ws-lionrpa`
- RPA core 文档：`C:\doc-workspace\lionrpa`
- RPA 文档中的 workflow 规范：`C:\doc-workspace\lionrpa\docs\workflow-layout.md`

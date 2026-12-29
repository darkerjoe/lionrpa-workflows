# WeChat workflows

该 module 承载微信平台的工作流：

```text
videos/      视频号
  publish/  自动发布
  crawl/    数据抓取
moments/     朋友圈
  publish/
  crawl/
```

当前只有模块与目录骨架，不包含空的 publish/crawl 实现。首批实现从
`wechat-channels.publish` 迁移到 `wechat/videos/publish`，并增加
`wechat/videos/crawl`。

workflow 依赖 RPA core 的公开 workflow/channel 契约；平台共享能力后续放入
本 module 的 `internal/platform/`。

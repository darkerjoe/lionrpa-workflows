# Workflow Layout

## Directory convention

```text
<platform>/                         one Go module per platform
  <product>/
    <action>/
```

Names in use:

```text
wechat/videos/publish
wechat/videos/crawl
wechat/moments/publish
wechat/moments/crawl
```

`videos` is the 视频号 product line; `moments` is 朋友圈. `channel` is
reserved for RPA execution channels (Web/Desktop/APP) and is not a product
directory name.

## Module rule

- `wechat/` and `xiaohongshu/` are separate Go modules.
- Each action will be a Go package inside the platform module.
- Platform-specific shared code goes in `<platform>/internal/` only.
- Workflow code imports the RPA core contracts, not browser/desktop/mobile
  adapter internals.
- No empty action implementation is committed; a leaf is created when its
  real workflow and tests are ready.

## Current status

This repository currently contains the module/documentation skeleton. The
first real workflow migration is `wechat-channels.publish` to
`wechat/videos/publish`, after the RPA Web channel adapter and core runtime are
available. `crawl` actions are added alongside.

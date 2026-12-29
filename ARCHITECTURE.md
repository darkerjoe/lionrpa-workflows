# LionRPA Workflows Architecture

## Purpose

This repository holds platform business workflows for LionRPA. It is separate
from the RPA core and from consumer applications such as dayushijie.

```text
consumer project
  -> LionRPA public API
  -> workflow chosen by name
  -> LionRPA channel SPI
  -> Web/Desktop/APP adapter
```

## Layout

```text
wechat/                       platform Go module
  videos/publish
  videos/crawl
  moments/publish
  moments/crawl
xiaohongshu/                  platform Go module
```

Product/action packages are added only when their real implementation and
tests exist. Workflow packages depend on the public `lionrpa/workflow` and
`lionrpa/channel` contracts; they do not import browser, desktop or mobile
adapter internals or consumer business packages.

## Status

The repository currently contains module roots and documentation. The first
real workflow is the migration of `wechat-channels.publish` to
`wechat/videos/publish` after the RPA Web channel adapter and core runtime are
available.

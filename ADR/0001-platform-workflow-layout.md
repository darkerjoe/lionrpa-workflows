# ADR-0001: Platform workflow module layout

- Status: Accepted
- Date: 2026-12-30

## Context

The previous `wechat-channels` repository had a flat workflow layout. LionRPA
needs to grow multiple platforms, products and actions while keeping business
workflows separate from the core and from execution channels.

## Decision

- Organize workflows as `platform/product/action`.
- One Go module per platform (`wechat`, `xiaohongshu`).
- Use `videos` for 视频号 and `moments` for 朋友圈; `channel` is reserved for
  RPA execution channels (Web/Desktop/APP).
- Do not commit empty action implementations; directories are added with the
  real workflow and tests.
- Workflow packages use only public RPA contracts, not browser/desktop/mobile
  internals or consumer business packages.

## Consequences

- Platform modules have independent versions and CI.
- Product/action names are stable and searchable.
- Shared platform helpers stay under `<platform>/internal/`.
- Migration of existing `wechat-channels.publish` starts after the RPA Web
  channel adapter and core runtime are available.

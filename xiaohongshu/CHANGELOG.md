# Xiaohongshu Workflows Changelog

## 0.2.0 - 2026-12-31

- `xiaohongshu.notes.publish` 升级到 `0.2.0`：
  - 支持视频和图文笔记发布；
  - 支持 `visibility`（public/private/mutual）；
  - 支持 `scheduled_at`（1 小时至 14 天窗口）；
  - 支持视频自定义封面上传并确认；
  - 发布后回填 noteId/公开链接，并输出 media_type、visibility、scheduled、cover_uploaded；
  - 真实账号验证图文、定时发布、封面发布。
- 新增 `xiaohongshu.notes.search`（`0.1.0`）：
  - 关键词公开搜索；
  - 输出笔记、作者、点赞、时间文案、媒体类型、封面、公开链接和 access_url/xsec_token；
  - 支持整页滚动和标题去重；
  - 真实账号验证关键词“电动车电池”。
- 新增 `xiaohongshu.notes.comments`（`0.1.0`）：
  - 读取公开笔记标题、正文、评论正文、作者、点赞、日期、属地、作者标签；
  - 支持展开 `.show-more` 回复；
  - 输出平台评论数与 captured_count/truncated；
  - 真实账号验证 47 条评论笔记，读取 28 条并标记 truncated。
- 新增 search/comments 配置段、示例配置和 worker 注册。

## 0.1.0 - 2026-12-31

- 新增 `xiaohongshu.notes.crawl`（`0.1.0`）：
  - 读取当前登录小红书创作账号的资料和笔记管理列表；
  - 输出账号名、小红书号、关注/粉丝/获赞收藏、笔记总数；
  - 输出笔记 ID、标题、类型、发布时间、封面、公开链接、观看/评论/点赞/收藏/分享指标；
  - 支持滚动加载更多笔记，支持 `max_items` 截断；
  - 真实账号验证：`大龄青年`、小红书号 `95577760877`、12 条笔记。
- 新增 `xiaohongshu.notes.publish`（`0.1.0`）：
  - 支持上传本地视频、填写标题/正文/话题并发布视频笔记；
  - 适配小红书 `xhs-publish-btn` closed Shadow DOM：通过组件宿主派发 `submit` / `publish` / `click` 事件；
  - 发布后从笔记管理列表回填 noteId 和公开笔记链接；
  - 真实账号已成功发布测试视频笔记并回填 noteId/URL。
- 新增 `xiaohongshu` 模块配置、示例配置和 `xiaohongshu-task-worker`。
- 登录沿用已登录的 RPA browser Profile；未登录时返回人工短信登录请求，登录成功后自动延长 Cookie 有效期。

# Xiaohongshu Workflows Changelog

## 0.6.0 - 2027-01-02

- 升级到 core `v0.22.0`；
- `xiaohongshu.notes.publish` 升级到 workflow `0.5.0`；
- 视频/图文封面新增 `cover_ai`（一键 AI 生成，必须显式 `accept_ai_cover_terms=true`）和 `cover_template`（平台模板分类 + index）；
- 视频 AI 封面支持 3 个候选和 `cover_ai_index`；图文 AI 封面支持多候选 `cover_ai_index`；
- 模板支持视频 `.cover-modal` 和图文 `.image-mojito-modal`；
- 真实 dry-run：视频模板/视频 AI/图文模板/图文 AI 均 succeeded。

## 0.5.0 - 2027-01-02

- `xiaohongshu.notes.publish` 升级到 workflow `0.4.0`；
- 自定义可见范围新增 `visibility_user_ids`，支持 24 位 XHS 用户 ID 精确匹配；
- 通过发布页用户搜索响应中的 `user_id`/`nick_name` 关联 DOM 结果，避免同名昵称歧义；
- 用户搜索改为先清空输入再输入，修复 `Control+A` 在某些页面状态下把 "a" 插入关键词的问题；
- 真实 dry-run：`visibility=include`、`visibility_user_ids=["63a8e0d40000000026007974"]` 选中“静止说流量”成功；
- 保留 `visibility_users` 昵称选择作为兼容路径。

## 0.4.8 - 2027-01-01

- 升级到 core `v0.21.0`；
- 不修改 XHS workflow，仅同步 core 数据集契约依赖。

## 0.4.7 - 2027-01-01

- 升级到 core `v0.20.0`；
- XHS task worker 继承 core 的 trusted-proxy/audit 安全性改进。

## 0.4.6 - 2027-01-01

- 升级到 core `v0.19.0`；
- 可使用 core `deploy/` 的生产部署模板和构建脚本。

## 0.4.5 - 2027-01-01

- 升级到 core `v0.18.0`；
- 可使用 core `lionrpa-backup` / `lionrpa-restore` 备份恢复 XHS 账号、任务和 canonical 数据。

## 0.4.4 - 2027-01-01

- 升级到 core `v0.17.0`；
- 继承 core 运维状态/健康检查能力，XHS 任务 Worker 保持既有 canonical ingest 与 webhook 通知。

## 0.4.3 - 2027-01-01

- 升级到 core `v0.16.0`；
- XHS task worker 在 `task.failed` / `task.needs_human` 时发送签名 webhook。

## 0.4.2 - 2027-01-01

- 升级到 core `v0.15.0`：canonical 写入按冻结 JSON Schema 校验；
- 历史成功任务可由 core `lionrpa-dataset-backfill` 回填，XHS 采集任务共享同一回填逻辑。

## 0.4.1 - 2027-01-01

- 升级到 core `v0.14.0` canonical 数据集层；
- 继承来源截断 coverage 元数据；标准 API 限流/审计由 core `lionrpa-dataset-api` 提供。

## 0.4.0 - 2027-01-01

- 升级到 core `v0.13.0` canonical 数据集契约。
- `xiaohongshu-task-worker` 在采集任务成功后自动调用 `FileStore.IngestWorkflow`：
  - search/detail/crawl -> canonical `xiaohongshu.note`
  - comments -> canonical `xiaohongshu.note` + `xiaohongshu.comment`
- 真实验证：search 先写入部分 note，detail 再补齐并合并为 `complete=true`；comments 写入 47 条 canonical 评论。
- 需要在 RPA runtime 配置中提供 `datasets.store_root`；标准数据集 API 由 core `lionrpa-dataset-api` 提供。

## 0.3.0 - 2026-12-31

- `xiaohongshu.notes.comments` 升级到 `0.2.0`：
  - 滚动 `.note-container` 加载全部父评论，再展开回复；
  - 真实账号验证 47 条评论全部采集，`captured_count=47`、`truncated=false`。
- 新增 `xiaohongshu.notes.detail`（`0.1.0`）：
  - 从公开笔记页初始状态读取标题、正文、标签、作者、发布时间、IP 属地、互动指标；
  - 输出图文全部图片或视频 h264 流地址；
  - 真实账号验证视频笔记与图文笔记。
- `xiaohongshu.notes.publish` 升级到 `0.3.0`：
  - 可见范围新增 `include`（只给谁看）/`exclude`（不给谁看），按昵称搜索并选择用户；
  - 图文笔记新增 `image_order` 排序、`cover_index` 设封面；
  - 新增图文/视频封面裁剪比例（`cover_crop`）；
  - dry-run 验证自定义可见性、图文排序/裁剪和视频封面裁剪；
  - 补齐配置和测试。
- 新增 detail 配置段和 worker 注册。
- 公开搜索卡片、详情、评论可以串联：search -> detail/comments。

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
  - 真实账号验证 47 条评论笔记，初次读取 28 条并标记 truncated。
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

# 变更记录

## 0.47.2 - 2027-01-03

- `wechat.videos.publish` 升级到 0.7.3；
- 发现 shadow root 内 Ant Upload 不处理浏览器 `SetFiles` 的变更事件；上传区域仍在时使用 DataTransfer + File 注入作为回退；
- 回退上限 64MB，超出返回明确错误；
- 真实页面手工验证：DataTransfer 注入后视频预览出现、上传区域消失；RPA 登录会话在重启后仍可能快速失效，需要单独修复登录持久化。

## 0.47.1 - 2027-01-03

- `wechat.videos.publish` 升级到 0.7.2；
- 修正管理员验证弹窗可见性判断，忽略零高度模板；
- 上传后先填写封面/短标题/描述，再等待发表按钮可用，避免元数据未填前误判上传超时；
- 上传超时错误附带页面 URL、可见按钮和 disabled 状态，便于定位真实页面；
- 真实复核：平台显示视频号已实名，恢复登录后 dry-run 未再出现管理员验证弹窗，但上传视频后发表按钮仍保持 disabled，上传/页面状态仍需继续排查。

## 0.47.0 - 2027-01-03

- 升级 core 到 `v0.24.2`；
- 任务队列持久化 `human` 请求；`needs_human` 任务可以通过任务 API 读取人工请求；
- 任务恢复、成功或失败时清除 `human`；
- `wechat.videos.publish` 升级到 0.7.1，等待实名验证二维码图片加载，并在图片不可用时回退到页面截图；
- 真实 dry-run 发布任务已可返回 `human`；管理员验证实际扫码仍待完成。

## 0.46.0 - 2027-01-03

- `wechat.videos.publish` 升级到 0.7.0；
- 视频上传后检测“管理员微信扫码完成实名验证”弹窗，提取二维码并返回 `NeedsHuman`，不再等待 3 分钟上传超时；
- 真实 dry-run 任务验证：`task-5c08a71756eb64ff4e868e16317785f4` 快速返回 `needs_human`；
- 账号管理员实名验证仍需要人工扫码后重试发布任务。

## 0.45.0 - 2027-01-02

- `wechat.videos.login` 升级到 0.3.1；
- 修复视频号二维码截图：从登录页 `iframe` 中定位二维码、隐藏父页面“加载失败”遮罩，并将二维码移到截图可见区域；
- 已用真实账号扫码验证，选择 `芯造新能源` 后登录成功；
- 账号 API 的异步登录会话复用修复后的截图逻辑；本轮真实账号通过可见二维码人工扫码完成，API 登录会话遇 `Inspected target navigated or closed` / `context deadline exceeded`，需继续复测。

## 0.44.0 - 2027-01-02

- `wechat.videos.login` 升级到 0.3.0，新增可选输入 `video_account_name`；
- 微信已登录且登录页出现“选择视频号登录”时，按显示名称选择目标视频号；
- 账号/任务 API 的 `POST /accounts/{id}/login` 接受可选 `video_account_name` 并传递给登录 workflow；
- dayushijie 角色映射 store 支持保存 `video_account_name`；
- 现有二维码登录流程保留。

## 0.43.0 - 2027-01-02

- 升级到 core `v0.24.1`；
- `wechat.videos.crawl` 升级到 0.9.0，读取视频号资料头像 `avatar_url`；
- `wechat.creators.crawl` 升级到 0.2.0，输出同样的资料头像；
- core 将头像同步到 `wechat.creator.avatar_url` 和 `wechat.video.author.avatar_url`；
- 头像 selector 配置为 `profile_avatar_selector`，默认 `.finder-info-container img.avatar`。

## 0.42.0 - 2027-01-02

- 升级到 core `v0.24.0`；
- 新增 `wechat.creators.crawl` workflow `0.1.0`，产出/投影 `wechat.creator`，并保留 `wechat.video`、`wechat.comment` 数据；
- `wechat.creator` 是通用视频号创作者数据能力，不包含 dayushijie 的用户/角色绑定逻辑；
- 使用共享的视频号 crawl 实现和配置；
- 更新 `wechat.videos.crawl` 的 canonical 投影说明：新增 `wechat.creator`。

## 0.41.1 - 2027-01-02

- 提取 `fetchCommentPages` 可测分页循环；
- 新增 maxPages 截断单元测试；
- 不改变 workflow `0.8.0` 的输入/输出契约。

## 0.41.0 - 2027-01-02

- 升级到 core `v0.22.0`；
- `wechat.videos.crawl` 升级到 workflow `0.8.0`，每个视频输出 `comments_truncated`；
- 当评论分页达到 maxPages 仍有下页时，canonical `wechat.comment` coverage 标记截断；
- 可使用 core `lionrpa-media-archive` 与 systemd timer 归档媒体；
- 当前真实账号只有 1 条评论，多页评论截断仍无真实数据可验证。

## 0.40.0 - 2027-01-01

- 升级到 core `v0.21.0`；
- WeChat 视频采集任务现在会把嵌套评论和回复纳入 canonical `wechat.comment` 数据集；
- 真实历史任务回填写入 1 条评论，失败 0。

## 0.39.0 - 2027-01-01

- 补齐 WeChat account API 的 trusted-proxy 客户端 IP 和 `token_envs` 轮换实现；
- 0.38.0 标签只包含 core 依赖升级，不包含这部分 accountapi 代码，建议使用 0.39.0；
- 同一 consumer ID 的多 Token 访问、可信代理 audit `remote_addr` 测试通过。

## 0.38.0 - 2027-01-01

- 升级到 core `v0.20.0`；
- account API 支持 `api.trusted_proxies` 下的真实客户端 IP 审计解析；
- account API 支持 `token_envs` 双 Token 重叠轮换；
- 生产部署包增加发送到 logrotate 的审计保留模板。

## 0.37.0 - 2027-01-01

- 升级到 core `v0.19.0`；
- 可使用 core `deploy/` 的 Linux systemd/nginx 生产部署模板和构建脚本。

## 0.36.0 - 2027-01-01

- 升级到 core `v0.18.0`；
- 可使用 core `lionrpa-backup` / `lionrpa-restore` 离线备份和恢复账号/任务/数据集/Profile/审计数据。

## 0.35.0 - 2027-01-01

- 升级到 core `v0.17.0`；
- 账号/任务 API 增加公开 `healthz` / `readyz`；
- `readyz` 检查账号 store 和 task store 可访问性，失败返回 503；
- 配合 core `lionrpa-status` 与文件任务/账号 Ping 使用。

## 0.34.0 - 2027-01-01

- 升级到 core `v0.16.0`；
- WeChat task worker 在 `task.failed` / `task.needs_human` 时发送签名 webhook；
- `wechat-account-keeper` 在账号告警时发送 `account.alert` webhook；
- 通知通过环境变量配置 webhook URL 和 HMAC secret，失败只记录日志，不改变任务状态。

## 0.33.0 - 2027-01-01

- 升级到 core `v0.15.0`：canonical 写入时按冻结 JSON Schema 校验；
- 使用 `lionrpa-dataset-backfill` 可回填历史成功任务，已真实回填 40 个采集任务、0 失败；
- worker 自动 ingest 与历史回填共享同一投影/校验/合并逻辑。

## 0.32.0 - 2027-01-01

- 升级到 core `v0.14.0`，WeChat canonical 采集扩展到：
  - `wechat.leaders.crawl` -> `wechat.leader`
  - `wechat.leader_products.crawl` -> `wechat.leader_product`
  - `wechat.merchants.crawl` -> `wechat.merchant`
- task worker 成功后自动写入新的 canonical 数据集；
- canonical coverage 保留来源 workflow 的截断元数据，例如团长商品 157/161 会返回 `truncated=true`、`complete=false`；
- 标准数据集 API 增加按 consumer 限流和 JSONL 审计日志；示例 consumer 改为通用 `example-consumer`。

## 0.31.0 - 2027-01-01

- 升级到 core `v0.13.0`，task worker 支持 canonical 数据集采集：
  - 采集 workflow 成功后自动投影并写入标准数据集；
  - 支持 XHS note/comment 和 WeChat video 的跨 workflow 字段合并；
  - 标准查询 API 由 core `lionrpa-dataset-api` 提供；
  - RPA runtime 配置新增 `datasets.store_root` 和 `api.dataset_listen`。
- 当前冻结数据集：`xiaohongshu.note`、`xiaohongshu.comment`、`wechat.video`。

## 0.30.0 - 2026-12-31

- `wechat.videos.crawl` 升级为 `0.7.0`：
  - 每条已发布内容增加公开短链 `url`；
  - 新增 `short_link_path` 配置；
  - 真实账号验证：4 条视频均取得 `https://weixin.qq.com/sph/...` 短链。
- `wechat.videos.publish` 升级为 `0.6.0`：
  - 发布后回填增加公开短链 `video_url`；
  - 新增 `short_link_path` 配置；
  - 短链接口通过 crawl 真实账号验证；第三次真实发表 `LionRPA短链回填验证` 已验证 publish 输出包含 `video_url`，且 objectId 与 crawl 一致。

## 0.29.0 - 2026-12-31

- `wechat.videos.publish` 升级为 `0.5.0`：
  - 发布后回填增加内容接口回退，真实页面 DOM 选择器失效时仍可找到已发表视频；
  - 回填只接受 `status=1` 且 `createTime` 晚于本次发布开始时间的项；
  - 回填等待平台返回的 `objectId` 稳定 15 秒后再确认，避免采用转码期间的临时 ID；
  - 真实账号已完成一次公开测试发布：`LionRPA自动化发布测试`，发布后 crawl 复查账号已从 3 条内容变为 4 条；
  - 第二次真实发布验证稳定回填：`LionRPA回填稳定性验证`，publish 输出 objectId 与 crawl 最终 objectId 一致。

## 0.28.0 - 2026-12-31

- `wechat.videos.crawl` 升级为 `0.6.0`：
  - 有针对评论的内容改用 `comment/comment_list` 接口获取；`post_list` 的 `commentList` 不再作为实际评论来源；
  - 新增 `comment_list_path` 配置；
  - 真实账号验证：`芯造新能源` 的第一条视频评论数 1，评论内容 `哈哈，牛/:strong[Worship]`，评论数指标=1，评论数组=1 条。

## 0.27.0 - 2026-12-31

- `wechat.videos.crawl` 升级为 `0.5.0`：
  - 已发布内容列表改用视频号助手页面自身的数据接口 `post/post_list`，不再依赖 mock DOM 选择器；
  - 输出 `platform_id`、短标题/完整描述、发布时间、封面、播放/点赞/评论/分享/收藏指标、平台评论列表；
  - 支持 `content_list_path`、`post_page_size`、`max_pages` 配置；
  - 新增 `total_count`，并保留 `visible_count`/`truncated`；
  - 真实账号验证：`芯造新能源`、视频号ID `sphqYwubxwESsst`、3 条已发布内容、totalCount=3、关注者 4；
  - 该账号 3 条内容评论数均为 0；评论解析已通过 mock 验证，尚需有评论账号做真实评论验证。

## 0.26.0 - 2026-12-31

- `wechat.videos.crawl` 升级为 `0.4.0`：
  - 新增视频号资料头部输出：达人名称、视频号 ID、已发视频数量、关注者/粉丝数量；
  - 新增 `profile_url` 和资料选择器配置；
  - 真实账号验证：`情难逃2007`、`sphV5u23KNQDQsh`、video_count=1、followers=712；
  - 当前账号视频列表接口返回 0 条已发布内容，因此评论字段仍无法用该账号验证。

## 0.25.0 - 2026-12-31

- 按业务口径修正 `wechat.leader_products.crawl`（升级为 `0.3.0`）：
  - 移除 `promotions` 字段；`promotions` 是 dayushijie 的达人申请数量，不能与平台 `finderCount` 混用；
  - 保留平台 `finderCount`，并新增 `isBrandGoodProduct` / `isHotBrandProduct` 品牌标识；
  - `authStatus` 是 dayushijie 内部字段，不由 RPA 采集；
  - `dailySales` / `hot2h` / `weekOrders` 由 dayushijie 汇总计算，不由 RPA 采集；
  - `imageLabel` 是保留字段，不由 RPA 采集；
- 确认定向商品接口只返回 `sellingPrice`，无法取得 `originalPrice`；
- 确认接口没有 `brandId`/品牌名称，只提供品牌商品标识位；
- 真实账号仍取得 157 条、total=161、16 页，输出不再包含 `promotions`。

## 0.24.0 - 2026-12-31

- `wechat.leaders.crawl` 升级为 `0.1.2`：
  - 从机构页面状态读取 `userInfo.appid` 与 `accountInfo.nickName`；
  - 填充团长 `uid`，标题优先使用机构名称；
- `wechat.leader_products.crawl` 升级为 `0.2.1`：
  - 使用当前机构 appid 填充每条商品的 `leaderId`；
- 真实账号验证：团长 `uid=wx48b1226cee7d64cb`、`title=子芳优选`；商品 157 条均带 `leaderId=wx48b1226cee7d64cb`；
- 团长 `authStatus` 仍未在机构页面取得，继续保持缺失。

## 0.23.0 - 2026-12-31

- `wechat.leader_products.crawl` 升级为 `0.2.0`：
  - 改用定向商品列表接口的 `pageContext` 翻页，不再只读取首屏 10 条；
  - 支持 `list_path`、`exclusive_source`、`max_pages`、凭证 Cookie/Header 配置；
  - 增加 `merchantId`、`merchantLogo`、`headSupplierId`、`headSupplierName`、`commissionAmount`、`promotions`、`finderCount`、`publicCommissionRate` 等字段；
  - envelope 增加 `total_count`；
  - 真实账号翻 16 页，取得 157 条唯一条目、接口 total=161；
  - 仍未取得 `category`、`brandId`、`leaderId`、`originalPrice`、`dailySales`、`hot2h`、`weekOrders`、`imageLabel`。

## 0.22.0 - 2026-12-31

- 新增 `wechat.store.login`：
  - 检查 store 登录态；
  - 登录失效时通过人工 QR 流程等待扫码和微信客户端业务号选择；
  - 登录后读取并返回业务号列表（含当前 `wx` ID）；
  - 自动持久化登录 Cookie；
- `wechat-account-api` 登录会话按账号 product 路由：
  - `store-shop` 使用 `wechat.store.login`；
  - `videos` 继续使用 `wechat.videos.login`；
  - store 登录成功后将当前业务号写入 `ExternalAccountID`；
- `wechat-account-admin login` 同样路由到 store 登录；
- `wechat-account-keeper` 注册 `wechat.store.login`，通过 core `v0.12.0` 的 `WorkflowFor` 按账号 product 巡检；
- `wechat-task-worker` 注册 store 登录 workflow；
- 实测商家测试账号 `acc-9647...` 通过 API 登录检查成功：状态 `active`、`external_account_id=wx052a502bf26ec2dd`，keeper 巡检成功。

## 0.21.0 - 2026-12-31

- RPA Account API 新增业务号接口：
  - `GET /accounts/{id}/business-accounts`：返回业务号列表；
  - `POST /accounts/{id}/business-accounts/select`：按 `external_account_id` 切换并更新 `Account.ExternalAccountID`；
  - 仅允许 `store-shop` 账号，登录失效返回 409，浏览器/工作流失败返回 502；
- Web 通道新增 `persist-cookies` action（web `v0.3.1`）：把当前页面 Cookie 的过期时间延长到配置 TTL，Cookie 值不返回给 workflow；
- store 所有 workflow 成功后自动持久化登录 Cookie；配置新增 `store.cookie_persist_ttl`，默认 7 天；
- 修复关闭 Chrome 后 store session cookie 丢失导致下一进程重新登录的问题；
- 实测：通过 API 读取 39 个业务号，连续切换 `兴兴兴百货` ↔ `哆哆发好物甄选`，均无需重新扫码；浏览器进程关闭后 Cookie 仍保留；
- 纠正此前判断：会话丢失首先是 session cookie 未持久化，并非已验证平台固定半小时 TTL；平台服务端失效仍需要重新登录。

## 0.20.0 - 2026-12-31

- 新增 `wechat.store.select_account`：
  - 使用已有持久 Profile 按 `external_account_id`（微信小店ID）切换业务号；
  - 从业务号列表解析目标名称，打开店铺切换弹层并点击；
  - 等待页面当前 `userInfo.appid` 等于目标 ID；
  - 无需重新扫码；
- 新增账号管理命令：

```text
wechat-account-admin select-store
  -rpa-config ...
  -wechat-config ...
  -account acc-...
  -external-account-id wx...
```

- 切换成功后把选中的业务号写入 `Account.ExternalAccountID`，并更新 `last_used_at`；
- `wechat-task-worker` 注册 `wechat.store.accounts` 和 `wechat.store.select_account`；
- 实测可切换到 `哆哆发好物甄选`（`wx052a502bf26ec2dd`），且账号元数据已持久化；
- 剩余：完整业务号列表的业务侧持久化/展示、扫码选择阶段接入、store 登录/巡检自动化。

## 0.19.0 - 2026-12-31

- 新增 `wechat.store.accounts` 只读 workflow：
  - 读取当前微信号下可切换的微信小店业务号列表；
  - 输出 `uid`（微信小店ID）、名称、Logo、当前选中标记、店铺类型；
  - 使用登录后页面的店铺切换列表接口，不需要逐个切换店铺；
- 配置新增 `store.accounts` 段，路径/cookie/header 均可配置；
- `wechat-task-worker` 注册新 workflow；
- 真实账号验证：当前微信号下共 39 个业务号，当前选中 `哆哆发好物甄选`；
- 扫码前的微信客户端候选列表仍无法由 Web RPA 读取；登录后可完整枚举。

## 0.18.0 - 2026-12-31

- 商家 workflow 增加基础信息页 fragment，读取：
  - `uid`：微信小店ID；
  - `logo`：店铺头像 URL；
- 增加 `basic_info_url`、`goods_settle` 配置；
- 数值解析支持中文单位（如 `10.3万`、`3万+`），修复 `salesVolume` 只取到 `10` 的问题；
- 商家商品列表异步加载改为带 settle 的就绪判断；
- 实测测试商家：816 商品、17/17 页、uid=微信小店ID、销售/评价/logo/开店时长已补齐；
- 商家 workflow 版本升级为 `0.4.0`；
- 仍缺：`shopLevel` 的页面来源、完整业务号候选列表与全部业务号 ID 的自动枚举。

## 0.17.0 - 2026-12-31

- 商家商品列表支持分页抓取，`goods_page_size` 默认 50，`max_goods_pages` 默认 100；
- 商家 workflow 从商品行聚合：
  - `singleSalesVolume`：所有商品“总销量”的最大值；
  - `singleEvaluation`：所有商品“评价”的最大值；
  - `goodsPagesScanned` / `goodsPagesTotal`：分页扫描进度；
- 修复商品数异步加载、`134天` 这类开店时长解析；
- 商家 workflow 版本升级为 `0.3.0`；
- 真实测试商家验证：816 个商品、17/17 页、单品位字段已取出；
- 仍未实现：业务号选择后的账号 ID 获取、`shopLevel`/`logo` 等字段。

## 0.16.0 - 2026-12-30

- store 输出升级到 `schema_version=v0.2`，增加 `capture_id`、`workflow_version`；
- 引入 `Fragment` / `Completeness` / `PageStatus` 类型，支持逐页采集结果、失败状态、缺失字段和完整度；
- `wechat.merchants.crawl` 改为多页 fragment 模式：
  - `home`：店铺名称、体验分；
  - `shop_profile`：体验分、已售、开店时长、品牌认证；
  - `goods_list`：商品数；
  - 单页失败不再丢失其他页已采集数据，`completeness.missing` 标记缺失页；
- 三个 store workflow 增加 `capture_id` / `workflow_version` 输出；
- workflow 版本：`wechat.leaders.crawl` 0.1.1、`wechat.leader_products.crawl` 0.1.1、`wechat.merchants.crawl` 0.2.0；
- 说明：登录后的“业务号选择”阶段和业务号 ID 采集尚未实现；带商品信息的商家号验证和商店单品字段提取仍待补充。

## 0.15.0 - 2026-12-30

- 新增 `wechat/store` 包和三个只读数据 workflow：
  - `wechat.leaders.crawl`：读取团长数据中心“近30天”指标；
  - `wechat.leader_products.crawl`：只读取定向商品页“商家供货”tab；
  - `wechat.merchants.crawl`：读取商家首页/店铺信息/商品列表的店铺基础数据；
- 三个 workflow 使用独立 `account_id` 和持久 browser Profile，输出统一 `source=rpa` 数据信封；
- `store` 配置段包含通道、Shadow Host、URL、tab、登录 Cookie 名、超时和数量上限；
- `wechat-task-worker` 注册并支持三个新 workflow；
- 使用独立测试账号完成真实页面验证；
- 达人数据继续复用现有 `wechat.videos.crawl`，不重复实现；
- 当前缺失字段：团长 `uid`/`authStatus`；商家 `uid`/`duration`/`singleSalesVolume`/`singleEvaluation`/`shopLevel`/`logo`；团长商品部分字段因页面未展示而不输出；
- store 登录/账号巡检自动化、store 会话 cookie 持久化产品化、团长商品分页仍待补齐。

## 0.14.0 - 2026-12-30

- 账号 API 支持多 consumer 服务令牌（`api.consumers[].token_env`），兼容单 consumer `RPA_API_TOKEN`；
- API 增加按 consumer 限流、审计 JSONL；审计不记录 Token/Body/二维码；
- 任务 API 增加 `priority`、`needs_human` 恢复、事件查询；
- 使用 core `v0.11.0` 的任务优先级/恢复/事件与账号元数据跨进程锁；
- 仍未实现用户级权限、内置 TLS、crawl 真实平台分页验证。

## 0.13.0 - 2026-12-30

- 账号 API 登录、账号巡检 Worker、账号管理 CLI、任务 Worker 均接入 `account.FileLocker`；
- Web Channel 账号模式在 `Open` 前获取跨进程 Profile 文件锁，在会话关闭时释放；
- 使用 core `v0.10.0`、web `v0.3.0`；账号 Profile 跨进程并发访问受限；
- 锁租约/心跳来自 `account.lock_lease`/`account.lock_heartbeat` 配置。

## 0.12.0 - 2026-12-30

- 任务 API 增加 `POST /tasks/{id}/cancel`；仅 pending/needs_human 可取消，running/终态返回 409；
- 使用 core `v0.9.0` 的任务取消与跨进程队列文件锁；
- 任务 Claim/Update/Cancel 现在跨进程串行化；WeChat 多 Worker 仍受账号 Profile 跨进程锁缺失限制；
- 任务 API/Worker 的 consumer 隔离不变。

## 0.11.0 - 2026-12-30

- 账号 HTTP API 增加 `/tasks`：任务入队、列表、查询；
- 任务入队要求 `input.account_id`，并校验账号属于当前 consumer；
- 任务视图不返回 lease owner，但返回 workflow/input/status/attempts/output/error；
- 使用 core `v0.8.0` 的任务 `consumer_id` 归属；
- 仍未提供任务取消/优先级/needs_human 恢复和跨进程队列锁。

## 0.10.0 - 2026-12-30

- 新增 `cmd/wechat-task-worker`：读取 RPA/WeChat 配置，注册 publish/crawl/login，运行核心 `task/worker`；支持 `-once` 与周期运行；
- 新增 `cmd/wechat-task-enqueue`：按 workflow/input 把任务写入文件队列；
- 使用 core `v0.7.0` 的 `tasks`、`worker` 配置段与会话/租约/重试；
- 仍不提供任务 HTTP API、任务查询 API、跨进程 Worker 锁和 dayushijie 用户绑定。

## 0.9.0 - 2026-12-30

- 新增 `wechat/accountapi` 与 `cmd/wechat-account-api`：Bearer Token 认证、账号创建/列表/查询、异步扫码登录会话与状态轮询；
- 账号 API 登录会话返回二维码/登录链接（不写入日志），成功后回写 active/last_login/last_verified；
- Account Keeper Worker 接入 `max_backoff`、`alert_after` 与告警日志；
- 使用 core `v0.6.0` 的任务队列与账号持久调度字段；
- 仍未实现 dayushijie 用户绑定、HTTP API 的多消费者/细粒度权限。

## 0.8.0 - 2026-12-30

- 新增 `cmd/wechat-account-admin`：创建账号、列出账号、通过登录 workflow 完成扫码登录；
- 登录成功回写账号 active/last_login_at/last_verified_at；二维码临时文件退出时清理；
- 不提供 HTTP API、用户绑定或用户认证。

## 0.7.0 - 2026-12-30

- 新增 `cmd/wechat-account-keeper`：读取 RPA/WeChat 配置，装配账号文件存储、browser Profile、Web 通道、workflow、engine 和 Account Keeper；
- 支持 `-once` 单次巡检和默认周期巡检；
- config 加载器接受 UTF-8 BOM；
- 不包含任务队列、HTTP API、账号创建或 dayushijie 用户绑定。

## 0.6.0 - 2026-12-30

- publish/crawl/login 增加有类型 `Options` 与 `NewWithOptions`，所有 URL、selector、超时与 crawl 数量上限可配置；
- 新增 `wechat/config` JSON 配置加载器与 `configs/wechat.example.json`；
- 遵循团队规范 v1.5“配置优先”；未知字段、空必填值、非正数超时/上限 fail-fast；
- workflow 版本：publish 0.4.0、crawl 0.3.0、login 0.2.0。

## 0.4.0 - 2026-12-30

- 文档统一迁出代码仓库，改由 `C:\doc-workspace\lionrpa\workflows\` 作为权威入口；
- 删除空的 publish/crawl 动作占位目录，等真实 workflow 实现时再创建；
- 明确 publish/crawl 只是首批 workflow，不是动作全集；
- 实现 `wechat/videos/publish`（`wechat.videos.publish`）：从 wechat-channels 迁移，使用 RPA core + Web Channel；
- 增加 dry-run、人工登录、输入校验和 mock 平台 Chrome 测试；
- 抽取 `wechat/internal/platform`，共享页面动作、登录、Shadow Region；
- 实现只读首版 `wechat/videos/crawl`（`wechat.videos.crawl`）：列表读取、max_items、match_title 回填匹配；
- 增加 crawl 的 Windows/Linux + Chrome mock 平台测试；
- publish 发布后自动读取列表并按标题回填平台视频 ID/链接，输出 `backfill_confirmed`；
- 抽取共享列表读取逻辑到 `wechat/internal/platform`；
- publish `0.3.0`、crawl `0.2.0` 输入改为 `account_id`，不再接受裸 `profile`；
- 测试通过账号文件注册表和持久 Profile 驱动；
- 新增 `wechat/videos/login`（`wechat.videos.login`，0.1.0）：只读登录检查，可供 Account Keeper 使用。

## 0.1.0 - 2026-12-30

- 初始化 LionRPA workflow 仓库；
- 建立平台级 Go module 布局：`wechat`、`xiaohongshu`；
- 约定 `videos`、`moments` 产品线命名。

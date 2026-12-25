# StreamForge

> 基于 Golang 的高并发短视频 Feed 流

技术栈：Go 1.27 · Gin · GORM · MySQL 8 · JWT (HS256) · bcrypt · AES-256-GCM
前端规划：后续接入 **Vue 3 / React** 做信息流与审核管理台可视化界面（当前仓库仅后端）

## 核心卖点

- **边界逻辑完整**：并发点赞/收藏唯一键防重 + 原子计数（下界防负、重复操作幂等）；重复关注 409；审核状态条件更新防并发覆盖（TOCTOU）；统一业务错误码，空列表返回 `[]`。
- **审核治理闭环**：平台下架 `removed`（永不物理删、作者禁删）与作者软删 `deleted`（保留期内可恢复）分离；被拒重提限次（默认 3 次，按流水统计）；审核/下架/恢复/重提与 `video_reviews` 流水**同事务提交**。
- **公开可见性统一**：视频详情、视频标签、评论/回复、列表与 Feed 统一校验“已发布且作者启用”（`canReadPublishedVideo`）；封禁用户不可被关注，关注/粉丝列表与计数同步过滤。
- **会话安全**：Refresh Token 只存 SHA-256 哈希；CAS 轮换 + 宽限期 AES-256-GCM 密文恢复 + Token Family 重用检测全族撤销；登出与封禁逐请求实时生效。
- **面向高并发**：0 个单机内存锁（一致性下沉 InnoDB，支持多实例扩展）；无 `FOR UPDATE` 的热点原子计数；全量 Keyset 游标分页；物化 `hot_score` + `(status, hot_score, id)` 索引；除 MySQL 外零中间件依赖即可运行。

## 快速开始

前置：Go 1.27+、MySQL 8、`make` 与 `mysql` 客户端（示例用 `jq` 提取 Token）。

```bash
git clone https://github.com/WYQy1/streamforge.git && cd streamforge
cp .env.example .env
openssl rand -base64 48   # 填入 .env 的 JWT_SECRET
openssl rand -base64 32   # 填入 .env 的 REFRESH_ENCRYPTION_KEY（并填好 MySQL 账号密码）
make db-init MYSQL_USER=root MYSQL_PASSWORD=你的密码   # 从零建库并执行 0001~0010 全部迁移
go mod download && go run ./cmd/api                    # 默认监听 :8080
curl http://localhost:8080/healthz
```

- **已有库升级**：`make db-init` 只适合从零建库，已有库按序号补跑未执行的迁移（如 `0008`~`0010` 的 `up.sql`）；启动日志报 `hot_score` 错误即未执行 `0010`。
- **最小闭环**：`POST /api/v1/auth/register` 注册 → `POST /api/v1/auth/login` 拿 `access_token` → SQL 提管理员（`UPDATE users SET role=1 WHERE id=<用户ID>;`，实时生效无需重登）→ `POST /api/v1/videos` 发视频（默认 `pending`）→ `POST /api/v1/admin/videos/<ID>/approve` 审核通过 → `GET /api/v1/feed/recommend` 查看。

## 配置

启动统一强校验，非法配置直接拒绝运行；完整列表见 `.env.example`。

| 变量 | 默认 | 说明 |
|---|---|---|
| `APP_ENV` / `APP_PORT` | `development` / `8080` | 环境（dev/prod/test，仅 prod 开 ReleaseMode）/ 端口 |
| `MYSQL_HOST` / `MYSQL_PORT` | `127.0.0.1` / `3306` | MySQL 地址（WSL 连 Windows 库需填宿主 IP） |
| `MYSQL_USER` / `MYSQL_PASSWORD` / `MYSQL_DATABASE` | - | 均必填非空 |
| `MYSQL_MAX_OPEN_CONNS` / `MYSQL_MAX_IDLE_CONNS` | `25` / `10` | 连接池上限 / 空闲数 |
| `JWT_SECRET` | - | HS256 密钥，≥32 字节 |
| `JWT_ACCESS_EXPIRE` / `JWT_REFRESH_EXPIRE` | `30m` / `168h` | Refresh 有效期必须大于 Access |
| `JWT_REFRESH_ROTATE_GRACE` | `10s` | 轮换并发宽限期，**必须 > 0**（不支持设 0 关闭） |
| `REFRESH_ENCRYPTION_KEY` | - | Base64 解码后必须正好 32 字节 |
| `FEED_HOT_SCORE_INTERVAL` | `5m` | 热度分重算间隔 |
| `VIDEO_MAX_RESUBMIT` | `3` | 被拒视频最大重提次数 |
| `CLEANUP_RETENTION` / `CLEANUP_ENABLED` / `CLEANUP_INTERVAL` | `720h` / `false` / `24h` | 软删保留期（默认 30 天）/ 可选物理清理（默认关，`removed` 永不清理） |

## 架构与目录

采用标准 Go 项目分层：入口装配与业务代码分离，内部包全部收敛在 `internal/` 下防止外部越界引用。

调用链：`Router`（公开/登录/管理员分组）→ `Middleware`（JWT → Session Family → UserStatus → Admin）→ `Handler`（参数/游标/DTO）→ `Service`（状态机/窄接口/事务边界）→ `Repository`（GORM/条件更新/原子计数/keyset）→ `MySQL`；`Job` ticker 独立负责热度分重算与可选软删清理，随停机信号优雅退出。

```text
streamforge/
├── cmd/                          # 可执行程序入口
│   ├── api/
│   │   └── main.go               # API 服务入口、依赖装配与优雅停机
│   └── worker/                   # 预留：异步 Worker 入口（Outbox 消费等）
├── configs/                      # 预留：外部配置文件目录（当前配置统一走环境变量）
├── database/
│   └── migrations/               # 0001~0010 up/down 顺序迁移（唯一 schema 真相）
├── internal/                     # 私有业务代码，不对外暴露
│   ├── router/
│   │   └── router.go             # 路由分组、中间件链挂载与 Handler 依赖注入（Deps）
│   ├── middleware/               # auth.go / session.go / user_status.go / admin_middleware.go
│   ├── handler/                  # HTTP 入参校验、游标解析、DTO 组装与统一错误出口
│   ├── service/                  # 核心业务、状态机、事务编排与面向接口的窄依赖
│   ├── repository/               # GORM 查询、条件更新、原子计数与 Keyset 分页实现
│   ├── model/                    # GORM 数据模型（与数据表一一对应）
│   ├── dto/                      # 请求与响应数据传输对象
│   ├── auth/
│   │   └── token.go              # JWT 签发解析、Refresh 哈希与 AES-256-GCM 加解密
│   ├── config/
│   │   └── config.go             # 环境变量加载、默认值填充与启动强校验
│   ├── database/                 # mysql.go（连接池）与 transaction.go（事务封装）
│   ├── pagination/               # 通用游标分页结构定义
│   ├── response/                 # 统一 JSON 响应格式与业务错误码映射表
│   ├── apperror/                 # 业务哨兵错误（sentinel errors）集中定义
│   ├── job/
│   │   └── job.go                # 后台定时任务：hot_score 重算、可选软删清理
│   ├── infrastructure/           # 预留：外部基础设施适配目录
│   └── module/                   # 预留：跨模块聚合目录
├── .env.example                  # 环境变量示例（不含真实密钥）
├── .gitignore
├── go.mod / go.sum               # 依赖声明与校验
├── Makefile                      # db-init 等本地开发命令封装
└── README.md
```

## API 摘要

- 前缀 `/api/v1`（健康检查 `GET /healthz`）；鉴权 `Authorization: Bearer <access_token>`（`/auth/refresh` 用 Refresh Token 自身）。
- 统一响应 `{"code":0,"message":"success","data":...}`；分页参数 `limit`（默认 20 最大 100）+ `cursor`，返回 `{items, next_cursor, has_more}`。
- 输入边界：描述 ≤2000 字、搜索词 `q` 1~50 字、请求体 ≤1MB、视频/封面/头像 URL 须为合法 `http(s)` 地址；标签每次 ≤10 个自动去重。

| 分组 | 接口（`/api/v1` 下） |
|---|---|
| 认证 | `POST /auth/{register,login,refresh}`、`POST /auth/logout`（`?all=true` 全设备登出） |
| 用户/社交 | `GET/PUT /users/me`、`GET /users/:id`、`GET /users/:id/videos`、`POST/DELETE /users/:id/follow`（禁自关注）、`GET /users/{following,followers}`、`GET /users/me/{videos,likes,favorites}` |
| 回收站 | `GET /users/me/deleted-videos`（本人软删列表，`updated_at` 即软删时间）+ `POST /videos/:id/restore`（恢复回 `pending` 重审，写 `author_restore` 流水） |
| 视频/搜索 | `POST/GET /videos`、`GET/PUT/DELETE /videos/:id`、`POST /videos/:id/resubmit`、`POST /videos/:id/views`（按人按日去重）、`GET /videos/search` |
| Feed | `GET /feed/recommend`（公开热度流）、`GET /feed/following`（登录关注流） |
| 互动/评论 | `POST/DELETE /videos/:id/{likes,favorites}`（幂等，返回成功提示）、`POST/GET /videos/:id/comments`（含最近 2 条回复预览）、`GET /videos/:id/comments/:comment_id/replies`、`DELETE /comments/:id` |
| 标签 | `GET /tags`、`GET /tags/:id/videos`、`GET/PUT /videos/:id/tags`（PUT 仅 `pending`/`rejected` 可改，`tag_ids:[]` 清空） |
| 管理员（`role=1`） | `GET /admin/videos/pending`、`POST /admin/videos/:id/{approve,reject,remove,restore}`、`GET /admin/videos/:id/reviews`（游标分页）、`POST /admin/tags`、`DELETE /admin/tags/:id` |

## 数据库与状态机

- **12 张表 / 10 组迁移**，统一 `utf8mb4`，无物理外键：`users`、`user_sessions`、`videos`、`user_follows`、`video_likes`、`video_favorites`、`video_comments`、`tags`、`video_tags`、`video_reviews`（Append-only 流水）、`video_view_logs`（按人按日唯一键去重）、`outbox_messages`（预留，未接 MQ）。
- **关键约束与索引**：用户名 `uk_username`；点赞/收藏 `(user_id, video_id)`、关注 `(follower_id, followee_id)`、视频标签 `(video_id, tag_id)` 唯一防重；浏览去重 `(video_id, viewer_key, view_date)` 唯一；`videos` 配 `(status, created_at, id)`、`(author_id, status, created_at, id)`、`(status, hot_score, id)` 复合索引。

```text
0 pending ──approve──▶ 1 published ──remove──▶ 4 removed（永不物理删，作者禁删）──管理员 restore──▶ 1 published
0 pending ──reject───▶ 2 rejected ──resubmit(≤N 次)──▶ 0 pending
0/1/2 ──作者软删──▶ 3 deleted（默认保留 30 天）──作者 restore(保留期内, author_restore 流水)──▶ 0 pending
```

## 已完成的功能

- [x] **账号认证与会话安全**：用户名密码注册（bcrypt 哈希）、登录签发双 Token；Access Token JWT（HS256）+ Refresh Token 哈希落库；Refresh CAS 轮换 + 宽限期 AES-256-GCM 密文恢复 + Token Family 重用检测全族撤销；支持单设备登出与 `all=true` 全设备登出。
- [x] **中间件与权限控制**：公开 / 登录 / 管理员（`role=1`）三级路由分组；受保护链路 `JWT → Session Family → UserStatus → Admin` 逐请求查库校验，账号封禁或会话撤销立即失效（不等 Access Token 过期）；禁用外部代理头伪造（`SetTrustedProxies(nil)`）。
- [x] **视频全生命周期**：发布视频（默认 `pending`）、编辑内容（仅限 `pending`/`rejected`）、我的视频列表、公开视频列表/详情、标题与描述关键词搜索；作者软删（`deleted`）→ 独立回收站列表 `GET /users/me/deleted-videos` → 保留期内恢复（回 `pending` 重审并写 `author_restore` 流水）；被拒重提限次（默认 3 次）。
- [x] **审核治理与审计留痕**：待审列表、通过（`approve`）、驳回（`reject`，必填理由 ≤255 字）、平台下架（`remove`，`removed` 永不物理删且作者禁删）、管理员恢复（`restore`）；审核状态更新与 `video_reviews` 流水**同事务提交**，流水接口支持完整 Keyset 游标分页。
- [x] **公开可见性与关注社交**：视频详情、视频标签、评论/回复与列表统一校验“已发布且作者启用”；用户主页、关注/取关（禁自关注、重复关注返回 40903）、关注/粉丝列表与计数（同步过滤封禁用户）；我的点赞列表与我的收藏列表。
- [x] **Feed 流与浏览量去重**：公开推荐流（按物化 `hot_score` 降序 + Keyset 游标分页）、登录关注流（按发布时间 Keyset 分页）；启动热度分预热 + 定时重算；浏览量按登录用户 ID 或匿名 IP+UA 哈希做**按人按日唯一键去重**后才加计数。
- [x] **互动、评论与标签**：点赞/收藏基于唯一索引 + 原子 SQL 计数实现幂等（计数下界防负）；两级评论体系（列表带最近 2 条回复预览、回复独立游标分页、评论删除按作者/视频作者/管理员鉴权）；标签列表、按标签查视频、作者设置/清空视频标签（限 `pending`/`rejected`、每次 ≤10 个去重）、管理员标签增删。
- [x] **工程契约与数据底座**：统一响应结构与集中错误码映射（含请求超时 `50401`）；全量列表统一 Keyset 游标分页（Base64 编码 + 边界校验）；1MB 请求体上限、描述 ≤2000 字、搜索词 1~50 字、URL 格式校验；12 张表 10 组顺序迁移、复合索引设计、后台 Job 优雅停机。

## 待实现的板块

- [ ] **Vue 3 / React 前端可视化界面**：
  - 用户端：首页推荐/关注 Feed 流、视频详情与播放、发布与编辑、标签筛选、点赞/收藏/评论互动、关注关系与个人主页、我的回收站。
  - 管理端：待审队列与审核操作台（通过/驳回/下架/恢复）、审核流水时间线、标签管理。
- [ ] **平台治理后台 API**：管理员封禁/解封用户、调整用户角色、用户检索列表接口（目前通过 SQL 修改 `users.status` / `role` 完成）。
- [ ] **媒体存储与检索增强**：视频/封面文件上传对接对象存储（如 MinIO / OSS）与转码能力（当前由客户端传入 `http(s)` URL）；接入全文检索 / Elasticsearch（当前为转义 `LIKE` 字面搜索）。
- [ ] **高并发中间件与异步链路**：接入 Redis（热榜缓存、计数缓冲、关注流预热）；接入 RabbitMQ / Kafka 消费 `outbox_messages`（表和 `model.OutboxMessage` 已预留），落地独立的 `cmd/worker` 异步进程。
- [ ] **工程化与测试配套**：单元测试与接口集成测试、GitHub Actions CI、Docker / docker-compose 一键部署、OpenAPI / Swagger 接口文档、标准压测报告（k6 / wrk）、更精细的推荐算法（协同过滤或向量召回）。

## 已知边界说明

- 点赞/收藏接口返回成功提示字符串（最新计数通过视频详情/列表字段读取），接口保持幂等成功。
- 未对极端同毫秒并发加行锁（如下架与点赞同时发生、父评论删除与新回复并发），以事务和条件更新兜底，未做强串行化。
- 代码已通过 `gofmt`、`go vet`、`go build` 编译检查；数据库迁移 SQL 尚未在当前服务实例上做自动化集成测试。

本地提交前检查：

```bash
gofmt -l . && go vet ./... && go build ./...
```

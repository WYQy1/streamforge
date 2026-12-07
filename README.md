# StreamForge

短视频信息流全栈项目，后端使用 Go + Gin + GORM + MySQL，前端规划 Vue 3。当前聚焦账号体系与基础工程骨架，数据层已为视频、互动、社交关系与事件投递预留完整表结构。

## 技术栈

| 分层 | 选型 | 职责 | 现状 |
| --- | --- | --- | --- |
| 前端 | Vue 3（Composition API，`<script setup>`） | 页面与组件开发 | 规划中 |
| 前端 | Vite | 开发服务器与生产构建 | 规划中 |
| 前端 | Vue Router + Pinia | 路由与全局状态 | 规划中 |
| 前端 | Axios | 请求封装、token 注入与刷新 | 规划中 |
| 前端 | Element Plus | 基础组件库 | 规划中 |
| 后端 | Go | 服务端语言 | 已落地 |
| 后端 | Gin | 路由、中间件、参数绑定 | 已落地 |
| 后端 | GORM + MySQL 驱动 | ORM、事务与连接池 | 已落地 |
| 存储 | MySQL 8（utf8mb4，毫秒时间戳） | 业务主存储 | 已落地 |
| 安全 | JWT（HS256）+ bcrypt | 访问令牌签发校验、密码哈希 | 已落地 |
| 配置 | godotenv + 环境变量 | 配置加载与启动前校验 | 已落地 |
| 缓存 | Redis | 热点视频与计数缓存、令牌黑名单、接口限流 | 规划中 |
| 消息 | RabbitMQ | outbox 事件投递、计数刷新与通知异步化 | 规划中 |
| 测试 | testing + testify + go-sqlmock | 后端四层单测 | 已落地 |
| 测试 | Vitest | 前端单测 | 规划中 |
| 交付 | Docker Compose + Nginx | 本地依赖编排、静态托管与反向代理 | 规划中 |
| 可观测 | 结构化日志 + Prometheus + OpenTelemetry | 日志、指标、链路追踪 | 规划中 |

仓库目前只包含后端代码，标注「规划中」的组件尚未写入代码与依赖清单，仅作为技术选型约定。

## 当前进度

### 已完成

- **分层骨架**：`cmd` → `router` → `handler` → `service` → `repository` → `model` 单向依赖，接口由使用方定义，便于替换与测试。
- **账号体系**：注册、登录；用户名 3–32 位字母/数字/下划线，密码 6–72 字节（适配 bcrypt 上限），昵称按字符数校验；用户名唯一冲突映射为业务错误。
- **认证链路**：签发与校验 access token，`Authorization: Bearer` 中间件解析后把 `user_id` 写入上下文；受保护路由分组已挂载中间件。
- **基础设施**：配置加载与启动前校验、MySQL 连接池参数与显式 Ping、`/healthz` 健康检查（带超时）、统一响应结构与错误码、HTTP 服务优雅关闭。
- **数据建模**：用户、视频、点赞、收藏、评论、关注、标签、视频标签、发件箱九张表，含唯一约束与列表查询所需的复合索引。
- **单元测试**：配置、服务、处理器、仓储四层均有测试，分别覆盖环境变量校验、业务规则、HTTP 响应映射与数据库错误转换。

### 数据表

| 表 | 用途 |
| --- | --- |
| `users` | 账号、密码哈希、昵称、头像、状态 |
| `videos` | 视频元信息、审核状态、四类计数 |
| `video_likes` / `video_favorites` | 点赞、收藏，用户与视频唯一约束保证幂等 |
| `video_comments` | 评论与二级回复，按视频+状态+时间分页 |
| `user_follows` | 关注关系，支持按被关注者拉取粉丝 |
| `tags` / `video_tags` | 标签字典与视频标签关联 |
| `outbox_messages` | 事务内事件记录，为异步投递做准备 |

### 接口

| 方法 | 路径 | 说明 | 鉴权 |
| --- | --- | --- | --- |
| GET | `/healthz` | 健康检查，包含数据库连通性 | 否 |
| POST | `/api/v1/auth/register` | 注册 | 否 |
| POST | `/api/v1/auth/login` | 登录，返回用户信息与 access token | 否 |

统一响应格式：`{"code":0,"message":"ok","data":{...}}`；错误码沿用 `0 / 40001 / 40101 / 40901 / 50000` 分段约定。

### 尚未实现

- 视频、互动、评论、关注、标签仅有模型与表结构，尚无对应仓储、服务与接口。
- 受保护路由分组为空，登录后暂无可调用的业务接口。
- 前端工程尚未建立，页面与交互没有代码。
- Redis、RabbitMQ 未接入，缓存与异步投递停留在选型阶段。
- refresh token 只有配置与过期时长，未生成、未落库、未提供刷新接口。
- 发件箱仅建表，缺少写入与投递逻辑。
- 无数据库迁移工具，表结构依赖手工执行 `database/schema.sql`；无接口文档、无结构化日志与指标。

## 后续规划

1. **视频主链路**：发布与元信息维护、审核状态流转、详情与分页列表（游标分页，复用现有复合索引）、作者主页作品列表。
2. **互动与社交**：点赞、收藏、评论、关注的增删查，幂等处理与计数更新放在同一事务内，避免计数漂移。
3. **信息流与缓存**：关注流、推荐流分离，热点视频与计数走 Redis，先做拉模式再推拉结合。
4. **异步解耦**：业务事务写 `outbox_messages`，由后台任务投递到 RabbitMQ，把计数刷新、通知移出主链路。
5. **前端**：搭建 Vue 3 工程与路由、状态、请求封装，先完成登录注册、信息流、视频详情、个人主页四类页面并对接现有接口。
6. **工程化收尾**：补齐 refresh token 与登出、迁移脚本、Docker Compose 一键起服务、接口文档、结构化日志与限流压测。

## 快速开始

前置：Go、MySQL 8。

```bash
# 1. 初始化数据库
mysql -u root -p < database/schema.sql

# 2. 配置环境变量
cp .env.example .env
# 编辑 .env，至少填写 MYSQL_USER / MYSQL_PASSWORD / JWT_SECRET

# 3. 拉取依赖并启动
go mod download
go run ./cmd/api

# 4. 运行测试
go test ./...
```

启动后访问 `http://127.0.0.1:8080/healthz` 确认服务与数据库均可用。

## 配置项

| 变量 | 说明 | 默认值 |
| --- | --- | --- |
| `APP_ENV` | 运行环境，`production` 时切换 Gin 发布模式 | `development` |
| `APP_PORT` | 监听端口 | `8080` |
| `MYSQL_HOST` / `MYSQL_PORT` | 数据库地址 | `127.0.0.1` / `3306` |
| `MYSQL_USER` / `MYSQL_PASSWORD` | 数据库账号 | 必填 |
| `MYSQL_DATABASE` | 数据库名 | 必填，`feed_system` |
| `JWT_SECRET` | 签名密钥 | 必填 |
| `JWT_ACCESS_EXPIRE` | access token 有效期 | `30m` |
| `JWT_REFRESH_EXPIRE` | refresh token 有效期，须大于 access 有效期 | `168h` |

`.env` 已被 `.gitignore` 忽略，提交时使用 `.env.example` 作为模板。Redis、RabbitMQ 接入后会同步补充连接地址与开关类配置。

## 目录结构

```
.
├── cmd/api/                 # 程序入口：装配依赖、启动与优雅关闭
├── database/schema.sql      # 建库建表脚本
├── internal/
│   ├── apperror/            # 业务错误定义
│   ├── auth/                # JWT 签发与解析
│   ├── config/              # 环境变量加载与校验
│   ├── database/            # MySQL 连接与连接池
│   ├── handler/             # HTTP 入参出参、错误到状态码映射
│   ├── middleware/          # 认证中间件
│   ├── model/               # GORM 模型
│   ├── repository/          # 数据访问
│   ├── response/            # 统一响应与错误码
│   ├── router/              # 路由注册
│   └── service/             # 业务规则与编排
└── go.mod
```

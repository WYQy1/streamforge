# StreamForge

基于 Go 开发的短视频信息流后端项目，采用 Gin + GORM + MySQL 构建，围绕用户、视频、互动和社交关系实现核心业务功能。

## 功能

### 已实现功能

| 模块 | 功能 | 状态 |
|---|---|---|
| 用户认证 | 用户注册、登录 | 已实现 |
| 用户认证 | JWT 身份认证、Refresh Token 轮换与登出 | 已实现 |
| 用户认证 | 账号禁用即时生效（受保护接口每次校验账号状态） | 已实现 |
| 用户管理 | 获取个人信息 | 已实现 |
| 用户管理 | 修改个人资料 | 已实现 |
| 用户管理 | 获取关注数、粉丝数 | 已实现 |
| 视频管理 | 创建视频（默认进入待审核） | 已实现 |
| 视频管理 | 获取视频详情 | 已实现 |
| 视频管理 | 获取已发布视频列表 | 已实现 |
| 视频管理 | 视频审核（管理员查看待审核列表、通过、拒绝并记录拒绝原因） | 已实现 |
| 视频互动 | 视频点赞、取消点赞 | 已实现 |
| 视频互动 | 视频收藏、取消收藏 | 已实现 |
| 评论系统 | 发表评论、回复评论 | 已实现 |
| 评论系统 | 获取评论列表、回复列表 | 已实现 |
| 评论系统 | 删除评论（软删除，删除顶层评论时连带删除回复） | 已实现 |
| 社交关系 | 关注用户、取消关注 | 已实现 |
| 社交关系 | 获取关注列表、粉丝列表 | 已实现 |
| 分页 | 基于 Cursor 的游标分页 | 已实现 |
| 数据库 | 核心业务表结构及迁移 | 已实现 |

### 待实现功能

| 模块 | 功能 | 状态 |
|---|---|---|
| 视频管理 | 作者删除视频 | 待实现 |
| 标签系统 | 标签管理 | 待实现 |
| 标签系统 | 视频与标签关联 | 待实现 |
| 标签系统 | 根据标签查询视频 | 待实现 |
| 视频统计 | 视频浏览量统计 | 待实现 |
| Feed 信息流 | 关注流 | 待实现 |
| Feed 信息流 | 推荐流 | 待实现 |
| 用户管理 | 用户公开主页 | 待实现 |
| 缓存 | Redis 缓存 | 待实现 |
| 消息队列 | RabbitMQ 异步处理 | 待实现 |
| 工程化 | Docker 部署 | 待实现 |
| 工程化 | 自动化测试与完善 | 待实现 |

## 技术栈

| 技术 | 用途 |
|---|---|
| Go | 后端开发语言 |
| Gin | HTTP Web 框架 |
| GORM | ORM 框架 |
| MySQL | 关系型数据库 |
| JWT | 用户身份认证 |
| bcrypt | 密码加密 |
| godotenv | 环境变量加载 |

## 项目架构

```text
streamforge/
├── cmd/
│   └── api/
├── database/
│   └── migrations/
├── internal/
│   ├── apperror/
│   ├── auth/
│   ├── config/
│   ├── database/
│   ├── dto/
│   ├── handler/
│   ├── middleware/
│   ├── model/
│   ├── pagination/
│   ├── platform/
│   ├── repository/
│   ├── response/
│   ├── router/
│   └── service/
├── .env.example
├── go.mod
└── go.sum
```

采用分层架构组织业务代码：

- Model：数据模型定义
- Repository：数据库访问
- Service：业务逻辑处理
- Handler：HTTP 请求处理
- Router：路由注册与管理

## 本地开发

```bash
# 克隆项目
git clone https://github.com/WYQy1/streamforge.git

cd streamforge

# 配置环境变量（REFRESH_ENCRYPTION_KEY 必须填写，可用 openssl rand -base64 32 生成）
cp .env.example .env

# 下载依赖
go mod download

# 执行数据库迁移（从零建库，详见 Makefile）
make db-init MYSQL_USER=root MYSQL_PASSWORD=你的密码

# 启动服务
go run ./cmd/api

# 编译检查
go build ./...
```

迁移说明：

- `make db-init` 只适合**从零建库**，它按文件名顺序重放 `database/migrations/*.up.sql`。`0001_init` 是 `CREATE TABLE IF NOT EXISTS`，可重复执行；`0003` 之后都是 `CREATE INDEX` / `ALTER TABLE`，在已有库上重跑会报 `Duplicate key name` 或 `Duplicate column name` 并中断。
- 已有库升级只补跑新增的文件，例如：

  ```bash
  mysql -h127.0.0.1 -uroot -p feed_system < database/migrations/0006_add_comment_parent_status_created_index.up.sql
  mysql -h127.0.0.1 -uroot -p feed_system < database/migrations/0007_add_video_reject_reason_reviewed_at.up.sql
  ```

- 数据库跑在 Windows 侧、服务在 WSL 里跑时，WSL 的 `127.0.0.1` 指向 WSL 自己。`make` 里默认会把 `MYSQL_HOST` 取成 WSL 的默认网关（即 Windows 宿主）；手动执行 `mysql` 命令时把 `-h` 换成该地址，或在 Windows 侧的 `mysql.exe` 里执行。

健康检查接口：

```http
GET /healthz
```

管理员账号需要手动将 `users.role` 置为 1，例如：

```sql
UPDATE users SET role = 1 WHERE id = 你的用户ID;
```

## 接口清单

统一接口前缀：`/api/v1`，响应体统一为 `{code, message, data}`，列表数据为 `{items, next_cursor, has_more}`。

### 用户认证

| 方法 | 路径 | 鉴权 | 说明 |
|---|---|---|---|
| POST | /auth/register | 否 | 用户注册 |
| POST | /auth/login | 否 | 用户登录 |
| POST | /auth/refresh | 否（使用 Refresh Token） | 刷新令牌（轮换 Refresh Token） |
| POST | /auth/logout | 是 | 登出当前会话；`?all=true` 登出全部设备 |

### 用户模块

| 方法 | 路径 | 鉴权 | 说明 |
|---|---|---|---|
| GET | /users/me | 是 | 获取个人信息（含关注数、粉丝数） |
| PUT | /users/me | 是 | 修改个人资料（昵称、头像） |
| POST | /users/:id/follow | 是 | 关注用户 |
| DELETE | /users/:id/follow | 是 | 取消关注 |
| GET | /users/following | 是 | 获取关注列表 |
| GET | /users/followers | 是 | 获取粉丝列表 |

### 视频模块

| 方法 | 路径 | 鉴权 | 说明 | 状态 |
|---|---|---|---|---|
| POST | /videos | 是 | 创建视频（进入待审核） | 已实现 |
| GET | /videos/:id | 否 | 获取视频详情（仅已发布） | 已实现 |
| GET | /videos | 否 | 获取已发布视频列表 | 已实现 |
| DELETE | /videos/:id | 是 | 作者删除视频 | 待实现 |

### 视频审核模块（管理员）

| 方法 | 路径 | 鉴权 | 说明 |
|---|---|---|---|
| GET | /admin/videos/pending | 是（管理员） | 获取待审核视频列表 |
| POST | /admin/videos/:id/approve | 是（管理员） | 审核通过 |
| POST | /admin/videos/:id/reject | 是（管理员） | 审核拒绝（可选 body：`{"reason": "..."}`，最多 255 字） |

### 视频互动模块

| 方法 | 路径 | 鉴权 | 说明 | 状态 |
|---|---|---|---|---|
| POST | /videos/:id/likes | 是 | 点赞视频 | 已实现 |
| DELETE | /videos/:id/likes | 是 | 取消点赞 | 已实现 |
| POST | /videos/:id/favorites | 是 | 收藏视频 | 已实现 |
| DELETE | /videos/:id/favorites | 是 | 取消收藏 | 已实现 |

### 评论模块

| 方法 | 路径 | 鉴权 | 说明 | 状态 |
|---|---|---|---|---|
| POST | /videos/:id/comments | 是 | 发表评论或回复（body: `content`、可选 `parent_id`） | 已实现 |
| GET | /videos/:id/comments | 否 | 获取评论列表 | 已实现 |
| GET | /videos/:id/comments/:comment_id/replies | 否 | 获取评论的回复列表（按时间正序） | 已实现 |
| DELETE | /comments/:id | 是 | 删除评论（评论作者 / 视频作者 / 管理员，软删除） | 已实现 |

## 数据库

当前包含以下核心数据表：

| 数据表 | 说明 |
|---|---|
| users | 用户信息 |
| user_sessions | 登录会话与 Refresh Token |
| videos | 视频信息 |
| video_likes | 视频点赞关系 |
| video_favorites | 视频收藏关系 |
| video_comments | 视频评论 |
| user_follows | 用户关注关系 |
| tags | 视频标签（标签系统预留） |
| video_tags | 视频与标签关联（标签系统预留） |
| outbox_messages | 消息发件箱（异步处理预留） |

审核留痕字段在 `videos` 表：`reject_reason` 记录最近一次拒绝原因，`reviewed_at` 记录最近一次审核时间；回复列表的查询走 `video_comments.idx_parent_status_created_id` 复合索引（`parent_id, status, created_at, id`），过滤和排序都由同一个索引覆盖。

## 环境变量

| 变量 | 说明 |
|---|---|
| APP_ENV | 运行环境：development / production / test |
| APP_PORT | 服务端口 |
| MYSQL_HOST | MySQL 地址（库在 Windows 侧、服务在 WSL 里时填 Windows 主机地址） |
| MYSQL_PORT | MySQL 端口 |
| MYSQL_USER | 数据库用户名（本地开发可用 root，生产环境请用只对 `feed_system` 有权限的账号） |
| MYSQL_PASSWORD | 数据库密码 |
| MYSQL_DATABASE | 数据库名称 |
| MYSQL_MAX_OPEN_CONNS | 最大连接数（默认 25） |
| MYSQL_MAX_IDLE_CONNS | 最大空闲连接数（默认 10） |
| MYSQL_CONN_MAX_LIFETIME | 连接最长存活时间（默认 1h） |
| MYSQL_CONN_MAX_IDLE_TIME | 连接最大空闲时间（默认 10m） |
| MYSQL_CONNECT_TIMEOUT | 连接超时（默认 5s） |
| MYSQL_READ_TIMEOUT | 读超时（默认 10s） |
| MYSQL_WRITE_TIMEOUT | 写超时（默认 10s） |
| JWT_SECRET | JWT 密钥（至少 32 字节） |
| JWT_ACCESS_EXPIRE | Access Token 有效期（默认 30m） |
| JWT_REFRESH_EXPIRE | Refresh Token 有效期（默认 168h） |
| JWT_REFRESH_ROTATE_GRACE | Refresh 轮换宽限期（默认 10s） |
| REFRESH_ENCRYPTION_KEY | Refresh Token 密文加密密钥，Base64 编码，解码后 32 字节 |

## 后续开发计划

1. 完善视频管理功能，包括作者删除视频。
2. 实现标签系统及视频标签关联查询。
3. 实现视频浏览量统计。
4. 实现关注流与推荐流。
5. 完善用户公开主页。
6. 引入 Redis，优化热点数据访问。
7. 引入 RabbitMQ，实现异步业务处理。
8. 完善自动化测试、Docker 部署及项目工程化。
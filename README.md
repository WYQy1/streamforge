# StreamForge

基于 Go 开发的短视频信息流后端项目，采用 Gin + GORM + MySQL 构建，围绕用户、视频、互动和社交关系实现核心业务功能。

## 功能

### 已实现功能

| 模块 | 功能 | 状态 |
|---|---|---|
| 用户认证 | 用户注册、登录 | 已实现 |
| 用户认证 | JWT 身份认证 | 已实现 |
| 用户管理 | 获取个人信息 | 已实现 |
| 用户管理 | 修改个人资料 | 已实现 |
| 用户管理 | 获取关注数、粉丝数 | 已实现 |
| 视频管理 | 创建视频 | 已实现 |
| 视频管理 | 获取视频详情 | 已实现 |
| 视频管理 | 获取已发布视频列表 | 已实现 |
| 视频互动 | 视频点赞、取消点赞 | 已实现 |
| 视频互动 | 视频收藏、取消收藏 | 已实现 |
| 评论系统 | 发表评论 | 已实现 |
| 评论系统 | 获取评论列表、回复列表 | 已实现 |
| 评论系统 | 删除评论（软删除） | 已实现 |
| 社交关系 | 关注用户、取消关注 | 已实现 |
| 社交关系 | 获取关注列表、粉丝列表 | 已实现 |
| 分页 | 基于 Cursor 的游标分页 | 已实现 |
| 数据库 | 核心业务表结构及迁移 | 已实现 |

### 待实现功能

| 模块 | 功能 | 状态 |
|---|---|---|
| 视频管理 | 作者删除视频 | 待实现 |
| 视频管理 | 视频审核与状态流转 | 待实现 |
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
| testify | 测试工具 |
| go-sqlmock | 数据库 Mock |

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
│   ├── handler/
│   ├── middleware/
│   ├── model/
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

# 配置环境变量
cp .env.example .env

# 下载依赖
go mod download

# 启动服务
go run ./cmd/api

# 编译检查
go build ./...
```

健康检查接口：

```http
GET /healthz
```

## 接口清单

统一接口前缀：`/api/v1`

### 用户认证

| 方法 | 路径 | 鉴权 | 说明 |
|---|---|---|---|
| POST | /auth/register | 否 | 用户注册 |
| POST | /auth/login | 否 | 用户登录 |

### 用户模块

| 方法 | 路径 | 鉴权 | 说明 |
|---|---|---|---|
| GET | /users/me | 是 | 获取个人信息 |
| POST | /users/:id/follow | 是 | 关注用户 |
| DELETE | /users/:id/follow | 是 | 取消关注 |
| GET | /users/following | 是 | 获取关注列表 |
| GET | /users/followers | 是 | 获取粉丝列表 |

### 视频模块

| 方法 | 路径 | 鉴权 | 说明 | 状态 |
|---|---|---|---|---|
| POST | /videos | 是 | 创建视频 | 已实现 |
| GET | /videos/:id | 否 | 获取视频详情 | 已实现 |
| GET | /videos | 否 | 获取已发布视频列表 | 已实现 |
| DELETE | /videos/:id | 是 | 作者删除视频 | 待实现 |

### 视频互动模块

| 方法 | 路径 | 鉴权 | 说明 | 状态 |
|---|---|---|---|---|
| POST | /videos/:id/like | 是 | 点赞视频 | 已实现 |
| DELETE | /videos/:id/like | 是 | 取消点赞 | 已实现 |
| POST | /videos/:id/favorite | 是 | 收藏视频 | 已实现 |
| DELETE | /videos/:id/favorite | 是 | 取消收藏 | 已实现 |

### 评论模块

| 方法 | 路径 | 鉴权 | 说明 | 状态 |
|---|---|---|---|---|
| POST | /videos/:id/comments | 是 | 发表评论 | 已实现 |
| GET | /videos/:id/comments | 否 | 获取评论列表 | 已实现 |
| DELETE | /comments/:id | 是 | 删除评论 | 已实现 |

## 数据库

当前包含以下核心数据表：

| 数据表 | 说明 |
|---|---|
| users | 用户信息 |
| videos | 视频信息 |
| video_likes | 视频点赞关系 |
| video_favorites | 视频收藏关系 |
| video_comments | 视频评论 |
| user_follows | 用户关注关系 |
| tags | 视频标签 |
| video_tags | 视频与标签关联 |
| outbox_messages | 消息发件箱 |

## 环境变量

| 变量 | 说明 |
|---|---|
| APP_ENV | 运行环境 |
| APP_PORT | 服务端口 |
| MYSQL_HOST | MySQL 地址 |
| MYSQL_PORT | MySQL 端口 |
| MYSQL_USER | 数据库用户名 |
| MYSQL_PASSWORD | 数据库密码 |
| MYSQL_DATABASE | 数据库名称 |
| JWT_SECRET | JWT 密钥 |
| JWT_ACCESS_EXPIRE | Access Token 有效期 |
| JWT_REFRESH_EXPIRE | Refresh Token 有效期配置 |

## 后续开发计划

1. 完善视频管理功能，包括删除和审核状态流转。
2. 实现标签系统及视频标签关联查询。
3. 实现视频浏览量统计。
4. 实现关注流与推荐流。
5. 完善用户公开主页。
6. 引入 Redis，优化热点数据访问。
7. 引入 RabbitMQ，实现异步业务处理。
8. 完善自动化测试、Docker 部署及项目工程化。
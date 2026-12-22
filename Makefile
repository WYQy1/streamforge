# 数据库迁移入口。表结构的唯一真相是 database/migrations，没有第二份 schema 快照。
# 用法：make db-init  /  make db-down
# 口令走变量而不是命令行提示，方便脚本化；但别把它写进仓库或 shell 历史：
#   read -s MYSQL_PASSWORD && export MYSQL_PASSWORD        # 交互输入，不进 history
#   make db-init MYSQL_USER=streamforge

.RECIPEPREFIX = >

# 客户端自动探测：WSL 里通常只有 Windows 侧装的 mysql.exe，Linux 侧不一定有 client。
# 两条路径都试，取先找到的那个；也可以用 make db-init MYSQL=/path/to/mysql 覆盖。
MYSQL          ?= $(shell command -v mysql 2>/dev/null || echo "/mnt/c/Program Files/MySQL/MySQL Server 8.4/bin/mysql.exe")
MYSQL_HOST     ?= 127.0.0.1
MYSQL_PORT     ?= 3306
MYSQL_USER     ?= root
MYSQL_PASSWORD ?=
DB             ?= feed_system
MIGRATIONS     := database/migrations

# 客户端路径可能含空格（Program Files），所以引用时一律加引号。
CONN := -h$(MYSQL_HOST) -P$(MYSQL_PORT) -u$(MYSQL_USER) $(if $(MYSQL_PASSWORD),-p$(MYSQL_PASSWORD),)

.PHONY: help db-init db-down

help:
> @echo "make db-init   按顺序执行 $(MIGRATIONS)/*.up.sql（幂等，可在新机器上从零建库）"
> @echo "make db-down   按相反顺序执行 $(MIGRATIONS)/*.down.sql（会删表，仅本地用）"
> @echo "变量：MYSQL MYSQL_USER MYSQL_PASSWORD MYSQL_HOST MYSQL_PORT DB"
> @echo "当前客户端：$(MYSQL)"

# 先生成库，再逐个 up。文件排序依赖 000N_ 前缀，所以新迁移必须按序号命名。
db-init:
> @"$(MYSQL)" $(CONN) -e "CREATE DATABASE IF NOT EXISTS \`$(DB)\` CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci"
> @set -e; for f in $(MIGRATIONS)/*.up.sql; do \
>   echo "==> $$f"; \
>   "$(MYSQL)" $(CONN) $(DB) < $$f; \
> done
> @echo "done."

# 回滚用倒序：先撤最新的迁移，否则前面的 down 会因为表已被删而报错。
db-down:
> @set -e; for f in $$(ls -1r $(MIGRATIONS)/*.down.sql); do \
>   echo "==> $$f"; \
>   "$(MYSQL)" $(CONN) $(DB) < $$f; \
> done
> @echo "done."

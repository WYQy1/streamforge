package database

import (
	"context"
	"fmt"
	"net"
	"strconv"
	"time"

	mysqlDriver "github.com/go-sql-driver/mysql"
	gormmysql "gorm.io/driver/mysql"
	"gorm.io/gorm"

	"github.com/WYQy1/streamforge/internal/config"
)

func InitMySQL(cfg config.MySQLConfig) (*gorm.DB, error) {
	// 零值兜底：直接构造 config 的调用方（测试、脚本）不会填这些字段，
	// 而 SetMaxOpenConns(0) 在 database/sql 里的含义是"不限制"，比默认值更危险。
	if cfg.MaxOpenConns <= 0 {
		cfg.MaxOpenConns = 25
	}
	if cfg.MaxIdleConns <= 0 {
		cfg.MaxIdleConns = 10
	}
	if cfg.ConnMaxLifetime <= 0 {
		cfg.ConnMaxLifetime = time.Hour
	}
	if cfg.ConnMaxIdleTime <= 0 {
		cfg.ConnMaxIdleTime = 10 * time.Minute
	}
	if cfg.ConnectTimeout <= 0 {
		cfg.ConnectTimeout = 5 * time.Second
	}
	if cfg.ReadTimeout <= 0 {
		cfg.ReadTimeout = 10 * time.Second
	}
	if cfg.WriteTimeout <= 0 {
		cfg.WriteTimeout = 10 * time.Second
	}

	// 用 driver 的 Config 构造 DSN，而不是手拼字符串：
	// 1) 密码里含 @ : / 等字符时手拼会把 DSN 切错位置，报 "access denied" 却看不出原因；
	// 2) NewConfig() 会带上 AllowNativePasswords 等默认值，直接写零值结构体会导致
	//    mysql_native_password 账号认证失败。
	dsnCfg := mysqlDriver.NewConfig()
	dsnCfg.User = cfg.User
	dsnCfg.Passwd = cfg.Password
	dsnCfg.Net = "tcp"
	dsnCfg.Addr = net.JoinHostPort(cfg.Host, strconv.Itoa(cfg.Port))
	dsnCfg.DBName = cfg.Database
	dsnCfg.ParseTime = true
	dsnCfg.Loc = time.UTC
	dsnCfg.Timeout = cfg.ConnectTimeout
	dsnCfg.ReadTimeout = cfg.ReadTimeout
	dsnCfg.WriteTimeout = cfg.WriteTimeout
	dsnCfg.Params = map[string]string{"charset": "utf8mb4"}

	db, err := gorm.Open(gormmysql.Open(dsnCfg.FormatDSN()), &gorm.Config{DisableAutomaticPing: true}) //默认会自动ping 需要的是自己显式ping
	if err != nil {
		return nil, fmt.Errorf("failed to open mysql connection: %w", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get underlying sql.DB: %w", err)
	}
	sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)
	sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)
	sqlDB.SetConnMaxLifetime(cfg.ConnMaxLifetime)
	sqlDB.SetConnMaxIdleTime(cfg.ConnMaxIdleTime)

	// 显式 ping 且带超时：配置错误在启动阶段暴露，而不是等第一个请求才 500。
	pingCtx, cancel := context.WithTimeout(context.Background(), cfg.ConnectTimeout)
	defer cancel()
	if err := sqlDB.PingContext(pingCtx); err != nil {
		if closeErr := sqlDB.Close(); closeErr != nil {
			return nil, fmt.Errorf("failed to ping mysql: %w (also failed to close connection pool: %v)", err, closeErr)
		}
		return nil, fmt.Errorf("failed to ping mysql: %w", err)
	}
	return db, nil
}

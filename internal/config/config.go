package config

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	App   AppConfig
	MySQL MySQLConfig
	JWT   JWTConfig
}

type AppConfig struct {
	Env  string
	Port int
}

type MySQLConfig struct {
	Host     string
	Port     int
	User     string
	Password string
	Database string
}

type JWTConfig struct {
	Secret        string
	AccessExpire  time.Duration
	RefreshExpire time.Duration
}

func Load() (*Config, error) {
	if err := godotenv.Load(); err != nil && !os.IsNotExist(err) {
		return nil, fmt.Errorf("failed to load .env file: %w", err)
	}
	cfg := &Config{}
	cfg.App.Env = os.Getenv("APP_ENV")
	if cfg.App.Env == "" {
		cfg.App.Env = "development"
	}
	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
	}
	portInt, err := strconv.Atoi(port)
	if err != nil {
		return nil, err
	}
	cfg.App.Port = portInt

	cfg.MySQL.Host = os.Getenv("MYSQL_HOST")
	if cfg.MySQL.Host == "" {
		cfg.MySQL.Host = "127.0.0.1"
	}
	sqlPort := os.Getenv("MYSQL_PORT")
	if sqlPort == "" {
		sqlPort = "3306"
	}
	sqlPortInt, err := strconv.Atoi(sqlPort)
	if err != nil {
		return nil, err
	}
	cfg.MySQL.Port = sqlPortInt
	cfg.MySQL.User = os.Getenv("MYSQL_USER")
	cfg.MySQL.Password = os.Getenv("MYSQL_PASSWORD")
	cfg.MySQL.Database = os.Getenv("MYSQL_DATABASE")

	cfg.JWT.Secret = os.Getenv("JWT_SECRET")
	jwtAccess := os.Getenv("JWT_ACCESS_EXPIRE")
	if jwtAccess == "" {
		jwtAccess = "30m"
	}
	accessDuration, err := time.ParseDuration(jwtAccess)
	if err != nil {
		return nil, err
	}
	cfg.JWT.AccessExpire = accessDuration
	jwtRefresh := os.Getenv("JWT_REFRESH_EXPIRE")
	if jwtRefresh == "" {
		jwtRefresh = "168h"
	}
	refreshDuration, err := time.ParseDuration(jwtRefresh)
	if err != nil {
		return nil, err
	}
	cfg.JWT.RefreshExpire = refreshDuration

	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return cfg, nil
}

func (c *Config) Validate() error {
	if c.App.Env == "" || c.App.Port < 1 || c.App.Port > 65535 {
		return fmt.Errorf("env文件为空或端口号不在合理范围内")
	}
	if c.MySQL.Host == "" || c.MySQL.Port < 1 || c.MySQL.Port > 65535 || c.MySQL.Database == "" {
		return fmt.Errorf("主机号不能为空或mysql端口号不在合理范围内或数据库为空")
	}
	if c.MySQL.User == "" || c.MySQL.Password == "" {
		return fmt.Errorf("MySQL用户名或密码错误")
	}
	if c.JWT.Secret == "" {
		return fmt.Errorf("JWT密钥不能为空")
	}
	if c.JWT.AccessExpire <= 0 {
		return fmt.Errorf("AccessExpire 必须大于0")
	}
	if c.JWT.RefreshExpire <= 0 || c.JWT.RefreshExpire <= c.JWT.AccessExpire {
		return fmt.Errorf("RefreshExpire 必须大于0且RefreshExpire必须大于AccessExpire")
	}
	return nil
}

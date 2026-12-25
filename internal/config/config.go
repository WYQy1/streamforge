package config

import (
	"encoding/base64"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

// 运行环境取值。只允许这三个，避免 "prod"、"Production" 这类拼写让
// gin.SetMode(ReleaseMode) 静默失效——生产跑在 debug 模式下是很常见的事故源。
const (
	EnvDevelopment = "development"
	EnvProduction  = "production"
	EnvTest        = "test"
)

type Config struct {
	App               AppConfig
	MySQL             MySQLConfig
	JWT               JWTConfig
	RefreshEncryption RefreshEncryptionConfig
	Feed              FeedConfig
	Cleanup           CleanupConfig
	Review            ReviewConfig
}

type FeedConfig struct {
	// ScoreInterval 是推荐热度分的重算间隔。重算间隔内排序键不变，保证翻页不漂移。
	ScoreInterval time.Duration
}

type CleanupConfig struct {
	// Enabled 默认关闭：物理删除作者软删超期视频属于不可逆操作，必须显式开启。
	Enabled   bool
	Interval  time.Duration
	Retention time.Duration
}

type ReviewConfig struct {
	// MaxResubmit 是单条被拒视频的最大重新提交次数。
	MaxResubmit int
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

	// 连接池参数：写死在代码里就没法按环境调整，生产必须能用环境变量覆盖。
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
	ConnMaxIdleTime time.Duration

	// 网络超时。
	ConnectTimeout time.Duration
	ReadTimeout    time.Duration
	WriteTimeout   time.Duration
}

type JWTConfig struct {
	Secret        string
	AccessExpire  time.Duration
	RefreshExpire time.Duration
	// RefreshRotateGrace 是轮换宽限期。
	RefreshRotateGrace time.Duration
}

type RefreshEncryptionConfig struct {
	Key []byte
}

func Load() (*Config, error) {
	if err := godotenv.Load(); err != nil && !os.IsNotExist(err) {
		return nil, fmt.Errorf("failed to load .env file: %w", err)
	}
	cfg := &Config{}
	var err error
	cfg.App.Env = getEnv("APP_ENV", "development")
	if cfg.App.Port, err = envInt("APP_PORT", 8080); err != nil {
		return nil, err
	}
	cfg.MySQL.Host = getEnv("MYSQL_HOST", "127.0.0.1")
	if cfg.MySQL.Port, err = envInt("MYSQL_PORT", 3306); err != nil {
		return nil, err
	}
	cfg.MySQL.User = os.Getenv("MYSQL_USER")
	cfg.MySQL.Password = os.Getenv("MYSQL_PASSWORD")
	cfg.MySQL.Database = os.Getenv("MYSQL_DATABASE")

	if cfg.MySQL.MaxOpenConns, err = envInt("MYSQL_MAX_OPEN_CONNS", 25); err != nil {
		return nil, err
	}
	if cfg.MySQL.MaxIdleConns, err = envInt("MYSQL_MAX_IDLE_CONNS", 10); err != nil {
		return nil, err
	}
	if cfg.MySQL.ConnMaxLifetime, err = envDuration("MYSQL_CONN_MAX_LIFETIME", time.Hour); err != nil {
		return nil, err
	}
	if cfg.MySQL.ConnMaxIdleTime, err = envDuration("MYSQL_CONN_MAX_IDLE_TIME", 10*time.Minute); err != nil {
		return nil, err
	}
	if cfg.MySQL.ConnectTimeout, err = envDuration("MYSQL_CONNECT_TIMEOUT", 5*time.Second); err != nil {
		return nil, err
	}
	if cfg.MySQL.ReadTimeout, err = envDuration("MYSQL_READ_TIMEOUT", 10*time.Second); err != nil {
		return nil, err
	}
	if cfg.MySQL.WriteTimeout, err = envDuration("MYSQL_WRITE_TIMEOUT", 10*time.Second); err != nil {
		return nil, err
	}

	cfg.JWT.Secret = os.Getenv("JWT_SECRET")
	if cfg.JWT.AccessExpire, err = envDuration("JWT_ACCESS_EXPIRE", 30*time.Minute); err != nil {
		return nil, err
	}
	if cfg.JWT.RefreshExpire, err = envDuration("JWT_REFRESH_EXPIRE", 168*time.Hour); err != nil {
		return nil, err
	}
	if cfg.JWT.RefreshRotateGrace, err = envDuration("JWT_REFRESH_ROTATE_GRACE", 10*time.Second); err != nil {
		return nil, err
	}

	rawKey := os.Getenv("REFRESH_ENCRYPTION_KEY")
	if rawKey == "" {
		return nil, fmt.Errorf("REFRESH_ENCRYPTION_KEY 未配置")
	}
	cfg.RefreshEncryption.Key, err = base64.StdEncoding.DecodeString(rawKey)
	if err != nil {
		return nil, fmt.Errorf("REFRESH_ENCRYPTION_KEY 必须是合法的 Base64: %w", err)
	}

	cfg.Feed.ScoreInterval, err = envDuration("FEED_HOT_SCORE_INTERVAL", 5*time.Minute)
	if err != nil {
		return nil, err
	}
	cfg.Cleanup.Enabled, err = envBool("CLEANUP_ENABLED", false)
	if err != nil {
		return nil, err
	}
	cfg.Cleanup.Interval, err = envDuration("CLEANUP_INTERVAL", 24*time.Hour)
	if err != nil {
		return nil, err
	}
	cfg.Cleanup.Retention, err = envDuration("CLEANUP_RETENTION", 30*24*time.Hour)
	if err != nil {
		return nil, err
	}
	cfg.Review.MaxResubmit, err = envInt("VIDEO_MAX_RESUBMIT", 3)
	if err != nil {
		return nil, err
	}

	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return cfg, nil
}

func (c *Config) Validate() error {
	switch c.App.Env {
	case EnvDevelopment, EnvProduction, EnvTest:
	default:
		return fmt.Errorf("APP_ENV 只能是 development/production/test，当前为 %q", c.App.Env)
	}
	if c.App.Port < 1 || c.App.Port > 65535 {
		return fmt.Errorf("APP_PORT 必须在 1-65535 之间，当前为 %d", c.App.Port)
	}
	if c.MySQL.Host == "" || c.MySQL.Port < 1 || c.MySQL.Port > 65535 || c.MySQL.Database == "" {
		return fmt.Errorf("主机号不能为空或mysql端口号不在合理范围内或数据库为空")
	}
	if c.MySQL.User == "" || c.MySQL.Password == "" {
		return fmt.Errorf("MySQL用户名或密码错误")
	}
	// HS256 的安全性完全依赖密钥长度：256 位 = 32 字节。
	if len(c.JWT.Secret) < 32 {
		return fmt.Errorf("JWT_SECRET 至少 32 字节（当前 %d 字节）", len(c.JWT.Secret))
	}
	if c.JWT.AccessExpire <= 0 {
		return fmt.Errorf("AccessExpire 必须大于0")
	}
	if c.JWT.RefreshExpire <= 0 || c.JWT.RefreshExpire <= c.JWT.AccessExpire {
		return fmt.Errorf("RefreshExpire 必须大于0且RefreshExpire必须大于AccessExpire")
	}
	if c.JWT.RefreshRotateGrace <= 0 {
		return fmt.Errorf("JWT_REFRESH_ROTATE_GRACE 必须大于 0")
	}
	if len(c.RefreshEncryption.Key) != 32 {
		return fmt.Errorf("REFRESH_ENCRYPTION_KEY 解码后必须为 32 字节，当前 %d 字节", len(c.RefreshEncryption.Key))
	}
	if c.Feed.ScoreInterval <= 0 {
		return fmt.Errorf("FEED_HOT_SCORE_INTERVAL 必须大于 0")
	}
	if c.Cleanup.Interval <= 0 || c.Cleanup.Retention <= 0 {
		return fmt.Errorf("CLEANUP_INTERVAL / CLEANUP_RETENTION 必须大于 0")
	}
	if c.Review.MaxResubmit <= 0 {
		return fmt.Errorf("VIDEO_MAX_RESUBMIT 必须大于 0")
	}
	return nil
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

// envInt 读取整数环境变量：为空用默认值，非法直接报错。
func envInt(key string, def int) (int, error) {
	raw := os.Getenv(key)
	if raw == "" {
		return def, nil
	}
	v, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("%s 必须是整数: %w", key, err)
	}
	return v, nil
}

// envBool 读取布尔环境变量：为空用默认值，非 true/false/1/0 直接报错。
func envBool(key string, def bool) (bool, error) {
	raw := os.Getenv(key)
	if raw == "" {
		return def, nil
	}
	v, err := strconv.ParseBool(raw)
	if err != nil {
		return false, fmt.Errorf("%s 必须是布尔值: %w", key, err)
	}
	return v, nil
}

// envDuration 读取时长环境变量，格式同 time.ParseDuration（30m、10s、168h）。
func envDuration(key string, def time.Duration) (time.Duration, error) {
	raw := os.Getenv(key)
	if raw == "" {
		return def, nil
	}
	v, err := time.ParseDuration(raw)
	if err != nil {
		return 0, fmt.Errorf("%s 必须是合法时长（如 30m、10s、168h）: %w", key, err)
	}
	return v, nil
}

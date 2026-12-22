package config

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// 32 字节以上的测试密钥，满足 HS256 的最低强度要求。
const validTestSecret = "streamforge-test-secret-key-0123456789"

// 设置一套完整有效的环境变量，供测试复用。
func setValidEnv(t *testing.T) {
	t.Helper()

	t.Setenv("APP_ENV", "test")
	t.Setenv("APP_PORT", "8080")

	t.Setenv("MYSQL_HOST", "127.0.0.1")
	t.Setenv("MYSQL_PORT", "3306")
	t.Setenv("MYSQL_USER", "streamforge")
	t.Setenv("MYSQL_PASSWORD", "test_password")
	t.Setenv("MYSQL_DATABASE", "feed_system")

	t.Setenv("JWT_SECRET", validTestSecret)
	t.Setenv("JWT_ACCESS_EXPIRE", "30m")
	t.Setenv("JWT_REFRESH_EXPIRE", "168h")
}

func TestLoadConfig(t *testing.T) {
	setValidEnv(t)

	cfg, err := Load()

	require.NoError(t, err)
	require.NotNil(t, cfg)

	require.Equal(t, "test", cfg.App.Env)
	require.Equal(t, 8080, cfg.App.Port)

	require.Equal(t, "127.0.0.1", cfg.MySQL.Host)
	require.Equal(t, 3306, cfg.MySQL.Port)
	require.Equal(t, "streamforge", cfg.MySQL.User)
	require.Equal(t, "feed_system", cfg.MySQL.Database)

	require.Equal(t, validTestSecret, cfg.JWT.Secret)
	require.Equal(t, 30*time.Minute, cfg.JWT.AccessExpire)
	require.Equal(t, 168*time.Hour, cfg.JWT.RefreshExpire)
}

func TestLoadDefaultConfig(t *testing.T) {
	setValidEnv(t)

	// 将这些环境变量设为空，触发 Load() 中的默认值逻辑。
	t.Setenv("APP_ENV", "")
	t.Setenv("APP_PORT", "")
	t.Setenv("MYSQL_HOST", "")
	t.Setenv("MYSQL_PORT", "")
	t.Setenv("JWT_ACCESS_EXPIRE", "")
	t.Setenv("JWT_REFRESH_EXPIRE", "")

	cfg, err := Load()

	require.NoError(t, err)
	require.NotNil(t, cfg)

	require.Equal(t, "development", cfg.App.Env)
	require.Equal(t, 8080, cfg.App.Port)

	require.Equal(t, "127.0.0.1", cfg.MySQL.Host)
	require.Equal(t, 3306, cfg.MySQL.Port)

	require.Equal(t, 30*time.Minute, cfg.JWT.AccessExpire)
	require.Equal(t, 168*time.Hour, cfg.JWT.RefreshExpire)
}

func TestLoadInvalidPort(t *testing.T) {
	setValidEnv(t)
	t.Setenv("APP_PORT", "99999")
	_, err := Load()
	require.Error(t, err)
}

func TestLoadInvalidDuration(t *testing.T) {
	setValidEnv(t)
	t.Setenv("JWT_ACCESS_EXPIRE", "invalid")
	_, err := Load()
	require.Error(t, err)
}

func TestValidate(t *testing.T) {
	tests := []struct {
		name    string
		config  Config
		wantErr bool
	}{
		{
			name: "valid config",
			config: Config{
				App: AppConfig{
					Env:  "test",
					Port: 8080,
				},
				MySQL: MySQLConfig{
					Host:     "127.0.0.1",
					Port:     3306,
					User:     "streamforge",
					Password: "test_password",
					Database: "feed_system",
				},
				JWT: JWTConfig{
					Secret:        validTestSecret,
					AccessExpire:  30 * time.Minute,
					RefreshExpire: 168 * time.Hour,
				},
			},
			wantErr: false,
		},
		{
			name: "invalid app port",
			config: Config{
				App: AppConfig{Env: "test", Port: 70000},
				MySQL: MySQLConfig{
					Host: "127.0.0.1", Port: 3306,
					User: "streamforge", Password: "test_password",
					Database: "feed_system",
				},
				JWT: JWTConfig{
					Secret:        validTestSecret,
					AccessExpire:  30 * time.Minute,
					RefreshExpire: 168 * time.Hour,
				},
			},
			wantErr: true,
		},
		{
			name: "empty mysql user",
			config: Config{
				App: AppConfig{Env: "test", Port: 8080},
				MySQL: MySQLConfig{
					Host: "127.0.0.1", Port: 3306,
					Password: "test_password", Database: "feed_system",
				},
				JWT: JWTConfig{
					Secret:        validTestSecret,
					AccessExpire:  30 * time.Minute,
					RefreshExpire: 168 * time.Hour,
				},
			},
			wantErr: true,
		},
		{
			name: "empty mysql database",
			config: Config{
				App: AppConfig{Env: "test", Port: 8080},
				MySQL: MySQLConfig{
					Host: "127.0.0.1", Port: 3306,
					User: "streamforge", Password: "test_password",
				},
				JWT: JWTConfig{
					Secret:        validTestSecret,
					AccessExpire:  30 * time.Minute,
					RefreshExpire: 168 * time.Hour,
				},
			},
			wantErr: true,
		},
		{
			name: "empty jwt secret",
			config: Config{
				App: AppConfig{Env: "test", Port: 8080},
				MySQL: MySQLConfig{
					Host: "127.0.0.1", Port: 3306,
					User: "streamforge", Password: "test_password",
					Database: "feed_system",
				},
				JWT: JWTConfig{
					AccessExpire:  30 * time.Minute,
					RefreshExpire: 168 * time.Hour,
				},
			},
			wantErr: true,
		},
		{
			name: "invalid access expire",
			config: Config{
				App: AppConfig{Env: "test", Port: 8080},
				MySQL: MySQLConfig{
					Host: "127.0.0.1", Port: 3306,
					User: "streamforge", Password: "test_password",
					Database: "feed_system",
				},
				JWT: JWTConfig{
					Secret:        validTestSecret,
					AccessExpire:  0,
					RefreshExpire: 168 * time.Hour,
				},
			},
			wantErr: true,
		},
		{
			name: "refresh expire not greater than access expire",
			config: Config{
				App: AppConfig{Env: "test", Port: 8080},
				MySQL: MySQLConfig{
					Host: "127.0.0.1", Port: 3306,
					User: "streamforge", Password: "test_password",
					Database: "feed_system",
				},
				JWT: JWTConfig{
					Secret:        validTestSecret,
					AccessExpire:  30 * time.Minute,
					RefreshExpire: 30 * time.Minute,
				},
			},
			wantErr: true,
		},
		{
			name: "jwt secret 太短",
			config: Config{
				App: AppConfig{Env: EnvTest, Port: 8080},
				MySQL: MySQLConfig{
					Host: "127.0.0.1", Port: 3306,
					User: "streamforge", Password: "test_password",
					Database: "feed_system",
				},
				JWT: JWTConfig{
					Secret:        "test_secret",
					AccessExpire:  30 * time.Minute,
					RefreshExpire: 168 * time.Hour,
				},
			},
			wantErr: true,
		},
		{
			name: "非法 APP_ENV",
			config: Config{
				App: AppConfig{Env: "prod", Port: 8080},
				MySQL: MySQLConfig{
					Host: "127.0.0.1", Port: 3306,
					User: "streamforge", Password: "test_password",
					Database: "feed_system",
				},
				JWT: JWTConfig{
					Secret:        validTestSecret,
					AccessExpire:  30 * time.Minute,
					RefreshExpire: 168 * time.Hour,
				},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()

			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestLoadMySQLPoolDefaults(t *testing.T) {
	setValidEnv(t)

	cfg, err := Load()

	require.NoError(t, err)
	require.Equal(t, 25, cfg.MySQL.MaxOpenConns)
	require.Equal(t, 10, cfg.MySQL.MaxIdleConns)
	require.Equal(t, time.Hour, cfg.MySQL.ConnMaxLifetime)
	require.Equal(t, 10*time.Minute, cfg.MySQL.ConnMaxIdleTime)
	require.Equal(t, 5*time.Second, cfg.MySQL.ConnectTimeout)
	require.Equal(t, 10*time.Second, cfg.MySQL.ReadTimeout)
	require.Equal(t, 10*time.Second, cfg.MySQL.WriteTimeout)
}

func TestLoadMySQLPoolOverride(t *testing.T) {
	setValidEnv(t)
	t.Setenv("MYSQL_MAX_OPEN_CONNS", "100")
	t.Setenv("MYSQL_READ_TIMEOUT", "3s")

	cfg, err := Load()

	require.NoError(t, err)
	require.Equal(t, 100, cfg.MySQL.MaxOpenConns)
	require.Equal(t, 3*time.Second, cfg.MySQL.ReadTimeout)
}

// 非法整数不能被静默当成默认值，否则 MYSQL_PORT=33o6 这类手误很难被发现。
func TestLoadInvalidIntEnv(t *testing.T) {
	setValidEnv(t)
	t.Setenv("MYSQL_MAX_OPEN_CONNS", "abc")

	_, err := Load()

	require.Error(t, err)
}

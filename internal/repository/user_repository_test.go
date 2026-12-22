package repository

import (
	"errors"
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	mysqlDriver "github.com/go-sql-driver/mysql"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"

	"github.com/WYQy1/streamforge/internal/apperror"
	"github.com/WYQy1/streamforge/internal/model"
)

func setupUserRepositoryTest(t *testing.T) (*UserRepository, sqlmock.Sqlmock) {
	t.Helper()

	sqlDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("创建 sqlmock 失败：%v", err)
	}

	db, err := gorm.Open(mysql.New(mysql.Config{
		Conn:                      sqlDB,
		SkipInitializeWithVersion: true,
	}), &gorm.Config{})
	if err != nil {
		sqlDB.Close()
		t.Fatalf("初始化 GORM 失败：%v", err)
	}

	t.Cleanup(func() {
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("数据库预期未满足：%v", err)
		}
		sqlDB.Close()
	})

	return NewUserRepository(db), mock
}

func TestUserRepositoryCreate(t *testing.T) {
	dbErr := errors.New("database connection failed")

	tests := []struct {
		name    string
		dbErr   error
		wantErr error
	}{
		{"创建成功", nil, nil},
		{"用户名唯一键冲突", &mysqlDriver.MySQLError{Number: 1062, Message: "Duplicate entry 'alice' for key 'uk_username'"}, apperror.ErrUsernameAlreadyExists},
		{"普通数据库错误", dbErr, dbErr},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo, mock := setupUserRepositoryTest(t)
			user := &model.User{Username: "alice", PasswordHash: "hashed-password", Nickname: "Alice", Status: 1}

			mock.ExpectBegin()

			if tt.dbErr == nil {
				mock.ExpectExec(regexp.QuoteMeta("INSERT INTO `users` (`username`,`password_hash`,`nickname`,`avatar_url`,`status`,`created_at`,`updated_at`) VALUES (?,?,?,?,?,?,?)")).
					WithArgs("alice", "hashed-password", "Alice", nil, uint8(1), sqlmock.AnyArg(), sqlmock.AnyArg()).
					WillReturnResult(sqlmock.NewResult(1, 1))
				mock.ExpectCommit()
			} else {
				mock.ExpectExec(regexp.QuoteMeta("INSERT INTO `users` (`username`,`password_hash`,`nickname`,`avatar_url`,`status`,`created_at`,`updated_at`) VALUES (?,?,?,?,?,?,?)")).
					WithArgs("alice", "hashed-password", "Alice", nil, uint8(1), sqlmock.AnyArg(), sqlmock.AnyArg()).
					WillReturnError(tt.dbErr)
				mock.ExpectRollback()
			}
			err := repo.Create(t.Context(), user)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("期望错误 %v，实际 %v", tt.wantErr, err)
			}

			if err == nil && user.ID != 1 {
				t.Errorf("用户 ID 错误，期望 1，实际 %d", user.ID)
			}
		})
	}
}

func TestUserRepositoryGetByID(t *testing.T) {
	tests := []struct {
		name    string
		rows    *sqlmock.Rows
		wantErr error
	}{
		{"查询成功", sqlmock.NewRows([]string{"id", "username", "password_hash", "nickname", "avatar_url", "status", "created_at", "updated_at"}).AddRow(1, "alice", "hashed-password", "Alice", nil, 1, time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC), time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC)), nil},
		{"用户不存在", sqlmock.NewRows([]string{"id", "username", "password_hash", "nickname", "avatar_url", "status", "created_at", "updated_at"}), apperror.ErrUserNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo, mock := setupUserRepositoryTest(t)
			mock.ExpectQuery("SELECT \\* FROM `users` WHERE `users`\\.`id` = \\? ORDER BY `users`\\.`id` LIMIT \\?").
				WithArgs(uint64(1), 1).
				WillReturnRows(tt.rows)

			user, err := repo.GetByID(t.Context(), 1)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("期望错误 %v，实际 %v", tt.wantErr, err)
			}

			if err == nil && (user.ID != 1 || user.Username != "alice") {
				t.Errorf("查询结果不符合预期：%+v", user)
			}
		})
	}
}

func TestUserRepositoryGetByUsername(t *testing.T) {
	tests := []struct {
		name    string
		rows    *sqlmock.Rows
		wantErr error
	}{
		{"查询成功", sqlmock.NewRows([]string{"id", "username", "password_hash", "nickname", "avatar_url", "status", "created_at", "updated_at"}).AddRow(1, "alice", "hashed-password", "Alice", nil, 1, time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC), time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC)), nil},
		{"用户不存在", sqlmock.NewRows([]string{"id", "username", "password_hash", "nickname", "avatar_url", "status", "created_at", "updated_at"}), apperror.ErrUserNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo, mock := setupUserRepositoryTest(t)
			mock.ExpectQuery("SELECT \\* FROM `users` WHERE username = \\? ORDER BY `users`\\.`id` LIMIT \\?").
				WithArgs("alice", 1).
				WillReturnRows(tt.rows)

			user, err := repo.GetByUsername(t.Context(), "alice")
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("期望错误 %v，实际 %v", tt.wantErr, err)
			}

			if err == nil && (user.ID != 1 || user.Username != "alice") {
				t.Errorf("查询结果不符合预期：%+v", user)
			}
		})
	}
}

func TestUserRepositoryUpdateProfileKeepsAvatar(t *testing.T) {
	repo, mock := setupUserRepositoryTest(t)
	nickname := "新昵称"

	mock.ExpectBegin()
	mock.ExpectExec("UPDATE `users` SET `nickname`=\\?,\\s*`updated_at`=\\? WHERE id = \\?").
		WithArgs(nickname, sqlmock.AnyArg(), uint64(1)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
	mock.ExpectQuery("SELECT \\* FROM `users` WHERE `users`\\.`id` = \\? ORDER BY `users`\\.`id` LIMIT \\?").
		WithArgs(uint64(1), 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "username", "password_hash", "nickname", "avatar_url", "status", "created_at", "updated_at"}).
			AddRow(1, "alice", "h", "新昵称", "https://cdn.example.com/a.png", 1, time.Now(), time.Now()))
	user, err := repo.UpdateProfile(t.Context(), 1, &nickname, nil)
	if err != nil {
		t.Fatalf("期望成功，实际 %v", err)
	}
	if user.AvatarURL == nil || *user.AvatarURL == "" {
		t.Fatalf("改昵称不应该清空头像，实际 %+v", user.AvatarURL)
	}
}

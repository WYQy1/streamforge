package service

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"

	"github.com/WYQy1/streamforge/internal/apperror"
	"github.com/WYQy1/streamforge/internal/model"
)

var errDatabase = errors.New("database error")

type mockUserRepository struct {
	users       map[string]*model.User
	createdUser *model.User
	createErr   error
}

func newMockUserRepository() *mockUserRepository {
	return &mockUserRepository{users: make(map[string]*model.User)}
}

func (m *mockUserRepository) Create(ctx context.Context, user *model.User) error {
	if m.createErr != nil {
		return m.createErr
	}
	m.createdUser = user
	m.users[user.Username] = user
	return nil
}

func (m *mockUserRepository) GetByID(ctx context.Context, id uint64) (*model.User, error) {
	for _, u := range m.users {
		if u.ID == id {
			return u, nil
		}
	}
	return nil, apperror.ErrUserNotFound
}

func (m *mockUserRepository) GetByUsername(ctx context.Context, username string) (*model.User, error) {
	u, ok := m.users[username]
	if !ok {
		return nil, apperror.ErrUserNotFound
	}
	return u, nil
}

func (m *mockUserRepository) UpdateProfile(ctx context.Context, id uint64, nickname *string, avatarURL *string) (*model.User, error) {
	u, ok := m.users["alice"]
	if !ok {
		return nil, apperror.ErrUserNotFound
	}
	if nickname != nil {
		u.Nickname = *nickname
	}
	if avatarURL != nil {
		if *avatarURL == "" {
			u.AvatarURL = nil
		} else {
			u.AvatarURL = avatarURL
		}
	}
	return u, nil
}

func TestUserService_Create(t *testing.T) {
	valid := CreateUserInput{Username: "test", Password: "123456", Nickname: "测试用户"}

	// 基于合法输入修改一个字段，减少重复代码。
	with := func(f func(*CreateUserInput)) CreateUserInput {
		in := valid
		f(&in)
		return in
	}

	tests := []struct {
		name    string
		input   CreateUserInput
		mock    func(*mockUserRepository)
		wantErr error // nil 表示期望成功
	}{
		{name: "正常注册", input: valid},
		{name: "昵称首尾空格会被去掉", input: with(func(in *CreateUserInput) { in.Nickname = "  小明  " })},
		{name: "密码刚好72字节", input: with(func(in *CreateUserInput) { in.Password = strings.Repeat("a", 72) })},

		{name: "用户名为空", input: with(func(in *CreateUserInput) { in.Username = "" }), wantErr: apperror.ErrInvalidUsername},
		{name: "用户名太短", input: with(func(in *CreateUserInput) { in.Username = "ab" }), wantErr: apperror.ErrInvalidUsername},
		{name: "用户名超过32位", input: with(func(in *CreateUserInput) { in.Username = strings.Repeat("a", 33) }), wantErr: apperror.ErrInvalidUsername},
		{name: "用户名含空格", input: with(func(in *CreateUserInput) { in.Username = "te st" }), wantErr: apperror.ErrInvalidUsername},
		{name: "用户名含中文", input: with(func(in *CreateUserInput) { in.Username = "测试用户" }), wantErr: apperror.ErrInvalidUsername},

		{name: "密码为空", input: with(func(in *CreateUserInput) { in.Password = "" }), wantErr: apperror.ErrInvalidPassword},
		{name: "密码太短", input: with(func(in *CreateUserInput) { in.Password = "12345" }), wantErr: apperror.ErrInvalidPassword},
		{name: "密码超过72字节", input: with(func(in *CreateUserInput) { in.Password = strings.Repeat("a", 73) }), wantErr: apperror.ErrInvalidPassword},

		{name: "昵称为空", input: with(func(in *CreateUserInput) { in.Nickname = "" }), wantErr: apperror.ErrInvalidNickname},
		{name: "昵称只有空格", input: with(func(in *CreateUserInput) { in.Nickname = "   " }), wantErr: apperror.ErrInvalidNickname},
		{name: "昵称超过32个字符", input: with(func(in *CreateUserInput) { in.Nickname = strings.Repeat("好", 33) }), wantErr: apperror.ErrInvalidNickname},

		{name: "创建时用户名唯一键冲突", input: valid, mock: func(repo *mockUserRepository) { repo.createErr = apperror.ErrUsernameAlreadyExists }, wantErr: apperror.ErrUsernameAlreadyExists},
		{name: "Repository创建失败", input: valid, mock: func(repo *mockUserRepository) { repo.createErr = errDatabase }, wantErr: errDatabase},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newMockUserRepository()
			if tt.mock != nil {
				tt.mock(repo)
			}

			svc := NewUserService(repo)

			user, err := svc.Create(context.Background(), tt.input)

			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
				require.Nil(t, user)
				require.Nil(t, repo.createdUser, "失败时不应该保存用户")
				return
			}

			require.NoError(t, err)
			require.NotNil(t, user)
			require.Same(t, repo.createdUser, user, "返回的用户应该就是被保存的用户")
			require.Equal(t, tt.input.Username, user.Username)
			require.Equal(t, strings.TrimSpace(tt.input.Nickname), user.Nickname)

			// 密码不能明文保存，且哈希能匹配原密码。
			require.NotEqual(t, tt.input.Password, user.PasswordHash)
			require.NoError(t, bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(tt.input.Password)))
		})
	}
}

func TestUserService_Authenticate(t *testing.T) {
	const password = "123456"
	// 测试里用 MinCost，避免每个用例都付 bcrypt 默认开销。
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
	require.NoError(t, err)
	hashStr := string(hash)

	active := &model.User{ID: 7, Username: "alice", PasswordHash: hashStr, Status: model.UserStatusActive}
	disabled := &model.User{ID: 8, Username: "bob", PasswordHash: hashStr, Status: model.UserStatusDisabled}

	tests := []struct {
		name     string
		user     *model.User
		username string
		password string
		wantErr  error
	}{
		{name: "认证成功", user: active, username: "alice", password: password},
		{name: "用户不存在", user: nil, username: "nobody", password: password, wantErr: apperror.ErrInvalidCredentials},
		{name: "密码错误", user: active, username: "alice", password: "wrong-password", wantErr: apperror.ErrInvalidCredentials},
		{name: "账号已停用", user: disabled, username: "bob", password: password, wantErr: apperror.ErrInvalidCredentials},
		{name: "用户名格式不合法", user: nil, username: "a", password: password, wantErr: apperror.ErrInvalidCredentials},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newMockUserRepository()
			if tt.user != nil {
				repo.users[tt.user.Username] = tt.user
			}
			svc := NewUserService(repo)

			user, err := svc.Authenticate(context.Background(), tt.username, tt.password)

			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
				require.Nil(t, user, "失败时不能返回用户")
				return
			}
			require.NoError(t, err)
			require.Equal(t, tt.user.ID, user.ID)
		})
	}
}

func TestUserService_UpdateProfile(t *testing.T) {
	nickname := "新昵称"
	empty := ""
	avatar := "https://cdn.example.com/a.png"
	longAvatar := strings.Repeat("a", 513)

	tests := []struct {
		name    string
		input   UpdateProfileInput
		wantErr error
	}{
		{name: "只改头像", input: UpdateProfileInput{AvatarURL: &avatar}},
		{name: "只改昵称", input: UpdateProfileInput{Nickname: &nickname}},
		{name: "昵称首尾空格被裁掉", input: UpdateProfileInput{Nickname: ptr("  新昵称  ")}},
		{name: "清空头像", input: UpdateProfileInput{AvatarURL: &empty}},
		{name: "两个字段都不传", input: UpdateProfileInput{}, wantErr: apperror.ErrNothingToUpdate},
		{name: "昵称为空字符串", input: UpdateProfileInput{Nickname: ptr("")}, wantErr: apperror.ErrInvalidNickname},
		{name: "头像 URL 过长", input: UpdateProfileInput{AvatarURL: &longAvatar}, wantErr: apperror.ErrInvalidAvatarURL},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newMockUserRepository()
			repo.users["alice"] = &model.User{ID: 1, Username: "alice", Nickname: "旧昵称", Status: model.UserStatusActive}
			svc := NewUserService(repo)

			user, err := svc.UpdateProfile(context.Background(), 1, tt.input)
			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
			require.NotNil(t, user)
		})
	}
}

func ptr(s string) *string { return &s }

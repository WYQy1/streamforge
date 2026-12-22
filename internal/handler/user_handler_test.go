package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"

	"github.com/WYQy1/streamforge/internal/apperror"
	"github.com/WYQy1/streamforge/internal/model"
	"github.com/WYQy1/streamforge/internal/response"
	"github.com/WYQy1/streamforge/internal/service"
)

type stubUserService struct {
	user *model.User
	err  error
}

func (s stubUserService) GetByID(ctx context.Context, id uint64) (*model.User, error) {
	return nil, nil
}

func (s stubUserService) UpdateProfile(ctx context.Context, id uint64, input service.UpdateProfileInput) (*model.User, error) {
	return s.user, s.err
}

func (s stubUserService) Create(ctx context.Context, in service.CreateUserInput) (*model.User, error) {
	return s.user, s.err
}

func TestUserHandler_Register(t *testing.T) {
	gin.SetMode(gin.TestMode)

	const body = `{"username":"alice","password":"123456","nickname":"Alice"}`

	created := &model.User{
		ID:           1,
		Username:     "alice",
		Nickname:     "Alice",
		PasswordHash: "secret-hash",
	}

	tests := []struct {
		name       string
		body       string
		svc        stubUserService
		wantStatus int
		wantCode   int
	}{
		{"注册成功", body, stubUserService{user: created}, http.StatusCreated, response.CodeOK},
		{"请求体不是合法JSON", `{bad`, stubUserService{}, http.StatusBadRequest, response.CodeInvalidParam},
		{"用户名不合法", body, stubUserService{err: apperror.ErrInvalidUsername}, http.StatusBadRequest, response.CodeInvalidParam},
		{"密码不合法", body, stubUserService{err: apperror.ErrInvalidPassword}, http.StatusBadRequest, response.CodeInvalidParam},
		{"昵称不合法", body, stubUserService{err: apperror.ErrInvalidNickname}, http.StatusBadRequest, response.CodeInvalidParam},
		{"用户名已存在", body, stubUserService{err: apperror.ErrUsernameAlreadyExists}, http.StatusConflict, response.CodeUsernameTaken},
		{"未知错误", body, stubUserService{err: errors.New("boom")}, http.StatusInternalServerError, response.CodeInternal},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := gin.New()
			r.POST("/register", NewUserHandler(tt.svc).Register)

			req := httptest.NewRequest(
				http.MethodPost,
				"/register",
				strings.NewReader(tt.body),
			)
			req.Header.Set("Content-Type", "application/json")

			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			require.Equal(t, tt.wantStatus, w.Code)

			var resp response.Response
			require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
			require.Equal(t, tt.wantCode, resp.Code)

			// 无论成功失败，响应里都不能出现密码哈希或内部错误细节。
			require.NotContains(t, w.Body.String(), "secret-hash")
			require.NotContains(t, w.Body.String(), "boom")
		})
	}
}

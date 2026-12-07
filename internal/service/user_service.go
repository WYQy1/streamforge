package service

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"

	"github.com/WYQy1/streamforge/internal/apperror"
	"github.com/WYQy1/streamforge/internal/auth"
	"github.com/WYQy1/streamforge/internal/model"
)

const (
	usernameMinLen = 3
	usernameMaxLen = 32
	passwordMinLen = 6
	passwordMaxLen = 72 // bcrypt 只处理前 72 字节，超过会报错
	nicknameMinLen = 1
	nicknameMaxLen = 32
)

var usernamePattern = regexp.MustCompile(`^[A-Za-z0-9_]+$`)

type UserRepository interface {
	Create(ctx context.Context, user *model.User) error
	GetByID(ctx context.Context, id uint64) (*model.User, error)
	GetByUsername(ctx context.Context, username string) (*model.User, error)
}

type UserService struct {
	repo         UserRepository
	tokenManager *auth.TokenManager
}

func NewUserService(repo UserRepository, tokenManager *auth.TokenManager) *UserService {
	return &UserService{repo: repo, tokenManager: tokenManager}
}

type CreateUserInput struct {
	Username string
	Password string
	Nickname string
}

func (s *UserService) Create(ctx context.Context, input CreateUserInput) (*model.User, error) {
	nickname := strings.TrimSpace(input.Nickname)
	if err := validateUsername(input.Username); err != nil {
		return nil, err
	}
	if err := validatePassword(input.Password); err != nil {
		return nil, err
	}
	if err := validateNickname(nickname); err != nil {
		return nil, err
	}
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user := model.User{Username: input.Username, PasswordHash: string(hashedPassword), Nickname: nickname}
	if err := s.repo.Create(ctx, &user); err != nil {
		return nil, err
	}
	return &user, nil
}

type LoginUser struct {
	ID       uint64 `json:"id"`
	Username string `json:"username"`
	Nickname string `json:"nickname"`
}

type LoginResult struct {
	User        LoginUser `json:"user"`
	AccessToken string    `json:"access_token"`
}

func (s *UserService) Login(ctx context.Context, username, password string) (LoginResult, error) {
	if err := validateUsername(username); err != nil {
		return LoginResult{}, apperror.ErrInvalidCredentials
	}
	user, err := s.repo.GetByUsername(ctx, username)
	if errors.Is(err, apperror.ErrUserNotFound) {
		return LoginResult{}, apperror.ErrInvalidCredentials
	}
	if err != nil {
		return LoginResult{}, err
	}
	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password))
	if err != nil {
		return LoginResult{}, apperror.ErrInvalidCredentials
	}
	token, err := s.tokenManager.GenerateAccessToken(user.ID)
	if err != nil {
		return LoginResult{}, err
	}
	return LoginResult{User: LoginUser{ID: user.ID, Username: user.Username, Nickname: user.Nickname}, AccessToken: token}, nil
}

func validateUsername(username string) error {
	if l := len(username); l < usernameMinLen || l > usernameMaxLen || !usernamePattern.MatchString(username) {
		return apperror.ErrInvalidUsername
	}
	return nil
}

func validatePassword(password string) error {
	if l := len(password); l < passwordMinLen || l > passwordMaxLen {
		return apperror.ErrInvalidPassword
	}
	return nil
}

func validateNickname(nickname string) error {
	if n := utf8.RuneCountInString(nickname); n < nicknameMinLen || n > nicknameMaxLen {
		return apperror.ErrInvalidNickname
	}
	return nil
}

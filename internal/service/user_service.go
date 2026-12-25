package service

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"

	"github.com/WYQy1/streamforge/internal/apperror"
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
	UpdateProfile(ctx context.Context, id uint64, nickname *string, avatarURL *string, bio *string) (*model.User, error)
	UpdatePassword(ctx context.Context, id uint64, passwordHash string) error
}

type UserFollowCounter interface {
	CountByFollowerID(ctx context.Context, followerID uint64) (int64, error)
	CountByFolloweeID(ctx context.Context, followeeID uint64) (int64, error)
}

type UserVideoCounter interface {
	CountPublishedByAuthor(ctx context.Context, authorID uint64) (int64, error)
	SumLikesByAuthor(ctx context.Context, authorID uint64) (int64, error)
}

type UserService struct {
	repo       UserRepository
	followRepo UserFollowCounter
	videoRepo  UserVideoCounter
}

type UserMe struct {
	User           *model.User
	FollowingCount int64
	FollowersCount int64
}

type UserProfile struct {
	User           *model.User
	FollowingCount int64
	FollowersCount int64
	VideoCount     int64
	TotalLikes     int64
}

type CreateUserInput struct {
	Username string
	Password string
	Nickname string
}

type UpdateProfileInput struct {
	Nickname  *string
	AvatarURL *string
	Bio       *string
}

func NewUserService(repo UserRepository, followRepo UserFollowCounter, videoRepo UserVideoCounter) *UserService {
	return &UserService{repo: repo, followRepo: followRepo, videoRepo: videoRepo}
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

	user := model.User{
		Username:     input.Username,
		PasswordHash: string(hashedPassword),
		Nickname:     nickname,
		Status:       model.UserStatusActive,
	}
	if err := s.repo.Create(ctx, &user); err != nil {
		return nil, err
	}
	return &user, nil
}

// Authenticate 只回答"你是谁"，不签发任何凭证。
// 签发交给 SessionService：认证（凭证校验）与授权（凭证发放）分开后，
// service 层不再依赖 JWT，测试也不必构造 TokenManager。
func (s *UserService) Authenticate(ctx context.Context, username, password string) (*model.User, error) {
	if err := validateUsername(username); err != nil {
		return nil, apperror.ErrInvalidCredentials
	}
	user, err := s.repo.GetByUsername(ctx, username)
	if errors.Is(err, apperror.ErrUserNotFound) {
		return nil, apperror.ErrInvalidCredentials
	}
	if err != nil {
		return nil, err
	}
	// 先验密码，再判状态：两种情况对外是同一个错误，不新增可枚举信号。
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return nil, apperror.ErrInvalidCredentials
	}
	if user.Status != model.UserStatusActive {
		return nil, apperror.ErrInvalidCredentials
	}
	return user, nil
}

func (s *UserService) GetMe(ctx context.Context, userID uint64) (*UserMe, error) {
	user, err := s.repo.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	followingCount, err := s.followRepo.CountByFollowerID(ctx, userID)
	if err != nil {
		return nil, err
	}
	followersCount, err := s.followRepo.CountByFolloweeID(ctx, userID)
	if err != nil {
		return nil, err
	}
	return &UserMe{User: user, FollowingCount: followingCount, FollowersCount: followersCount}, nil
}

func (s *UserService) UpdateProfile(ctx context.Context, id uint64, input UpdateProfileInput) (*model.User, error) {
	var nickname *string
	if input.Nickname != nil {
		trimmed := strings.TrimSpace(*input.Nickname)
		if err := validateNickname(trimmed); err != nil {
			return nil, err
		}
		nickname = &trimmed
	}
	var avatarURL *string
	if input.AvatarURL != nil {
		v := strings.TrimSpace(*input.AvatarURL)
		if len(v) > 512 || (v != "" && !isValidHTTPURL(v)) {
			return nil, apperror.ErrInvalidAvatarURL
		}
		avatarURL = &v
	}
	var bio *string
	if input.Bio != nil {
		trimmed := strings.TrimSpace(*input.Bio)
		if utf8.RuneCountInString(trimmed) > 200 {
			return nil, apperror.ErrInvalidBio
		}
		bio = &trimmed
	}
	if nickname == nil && avatarURL == nil && bio == nil {
		return nil, apperror.ErrNothingToUpdate
	}
	return s.repo.UpdateProfile(ctx, id, nickname, avatarURL, bio)
}

func (s *UserService) GetProfile(ctx context.Context, userID uint64) (*UserProfile, error) {
	user, err := s.repo.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if !canViewUser(user) {
		return nil, apperror.ErrUserNotFound
	}
	followingCount, err := s.followRepo.CountByFollowerID(ctx, userID)
	if err != nil {
		return nil, err
	}
	followersCount, err := s.followRepo.CountByFolloweeID(ctx, userID)
	if err != nil {
		return nil, err
	}
	videoCount, err := s.videoRepo.CountPublishedByAuthor(ctx, userID)
	if err != nil {
		return nil, err
	}
	totalLikes, err := s.videoRepo.SumLikesByAuthor(ctx, userID)
	if err != nil {
		return nil, err
	}
	return &UserProfile{
		User:           user,
		FollowingCount: followingCount,
		FollowersCount: followersCount,
		VideoCount:     videoCount,
		TotalLikes:     totalLikes,
	}, nil
}

// ChangePassword 校验旧密码并写入新密码哈希；全设备会话撤销由上层在成功后调用 LogoutAll 完成。
func (s *UserService) ChangePassword(ctx context.Context, userID uint64, oldPassword, newPassword string) error {
	if userID == 0 {
		return apperror.ErrUserNotFound
	}
	if err := validatePassword(newPassword); err != nil {
		return err
	}
	user, err := s.repo.GetByID(ctx, userID)
	if err != nil {
		return err
	}
	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(oldPassword)) != nil {
		return apperror.ErrInvalidCredentials
	}
	hashed, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	return s.repo.UpdatePassword(ctx, userID, string(hashed))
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

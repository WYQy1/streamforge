package apperror

import (
	"errors"

	"github.com/go-sql-driver/mysql"
)

var (
	ErrUsernameAlreadyExists = errors.New("username already exists")
	ErrUserNotFound          = errors.New("user not found")

	ErrInvalidUsername    = errors.New("invalid username: must be 3-32 characters of letters, digits or underscore")
	ErrInvalidPassword    = errors.New("invalid password: must be 6-72 bytes")
	ErrInvalidNickname    = errors.New("invalid nickname: must be 1-32 characters")
	ErrInvalidCredentials = errors.New("invalid username or password")
	ErrNothingToUpdate    = errors.New("nothing to update")
	ErrInvalidAvatarURL   = errors.New("invalid avatar url: must be at most 512 bytes")

	// 会话相关。对外统一表现为 401，具体原因只进日志。
	ErrInvalidRefreshToken = errors.New("invalid refresh token")
	ErrRefreshRace         = errors.New("refresh token rotated concurrently")
	ErrSessionNotFound     = errors.New("session not found")

	ErrInvalidVideo         = errors.New("invalid video")
	ErrVideoNotFound        = errors.New("video not found")
	ErrVideoUnavailable     = errors.New("video is not available")
	ErrInvalidVideoTitle    = errors.New("invalid video title")
	ErrInvalidVideoURL      = errors.New("invalid video url")
	ErrInvalidVideoDuration = errors.New("invalid video duration")

	ErrDuplicateLike     = errors.New("video already liked")
	ErrDuplicateFavorite = errors.New("video already favorited")

	ErrCommentNotFound = errors.New("video already commented")
	ErrInvalidComment  = errors.New("comment empty")
	ErrCommentToLong   = errors.New("comment too long")

	ErrCannotFollowYourself = errors.New("cannot follow yourself")
	ErrAlreadyFollowing     = errors.New("already following")
)

func IsDuplicateKeyError(err error) bool {
	var mysqlErr *mysql.MySQLError
	return errors.As(err, &mysqlErr) && mysqlErr.Number == 1062
}

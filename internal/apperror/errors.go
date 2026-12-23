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

	ErrInvalidVideo     = errors.New("invalid video")
	ErrVideoNotFound    = errors.New("video not found")
	ErrVideoUnavailable = errors.New("video is not available")
	// ErrVideoNotPending 专供审核状态流转使用：视频当前不是待审核状态。
	ErrVideoNotPending      = errors.New("video is not pending")
	ErrInvalidVideoTitle    = errors.New("invalid video title")
	ErrInvalidVideoURL      = errors.New("invalid video url")
	ErrInvalidCoverURL      = errors.New("invalid cover url")
	ErrInvalidVideoDuration = errors.New("invalid video duration")
	ErrInvalidRejectReason  = errors.New("invalid reject reason: must be at most 255 characters")

	ErrDuplicateLike     = errors.New("video already liked")
	ErrDuplicateFavorite = errors.New("video already favorited")

	ErrCommentNotFound = errors.New("comment not found")
	ErrInvalidComment  = errors.New("invalid comment")
	ErrCommentTooLong  = errors.New("comment too long")

	ErrCannotFollowYourself = errors.New("cannot follow yourself")
	ErrAlreadyFollowing     = errors.New("already following")

	// ErrForbidden 表示"身份合法但没有权限操作这个资源"（例如删别人的评论）。
	ErrForbidden = errors.New("forbidden")
)

func IsDuplicateKeyError(err error) bool {
	var mysqlErr *mysql.MySQLError
	return errors.As(err, &mysqlErr) && mysqlErr.Number == 1062
}

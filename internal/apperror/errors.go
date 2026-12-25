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
	ErrInvalidBio         = errors.New("invalid bio: must be at most 200 characters")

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

	ErrVideoNotEditable    = errors.New("video is not editable")
	ErrVideoNotRejected    = errors.New("video is not rejected")
	ErrVideoNotDeleted     = errors.New("video is not deleted")
	ErrVideoNotRemoved     = errors.New("video is not removed")
	ErrRestoreExpired      = errors.New("deleted video restore window expired")
	ErrResubmitLimit       = errors.New("video resubmit limit exceeded")
	ErrInvalidReasonCode   = errors.New("invalid reason code")
	ErrTakedownReasonEmpty = errors.New("takedown reason is required")

	ErrDuplicateLike     = errors.New("video already liked")
	ErrDuplicateFavorite = errors.New("video already favorited")

	ErrCommentNotFound = errors.New("comment not found")
	ErrInvalidComment  = errors.New("invalid comment")
	ErrCommentTooLong  = errors.New("comment too long")

	ErrCannotFollowYourself = errors.New("cannot follow yourself")
	ErrAlreadyFollowing     = errors.New("already following")

	// ErrForbidden 表示"身份合法但没有权限操作这个资源"（例如删别人的评论）。
	ErrForbidden = errors.New("forbidden")

	ErrTagNotFound      = errors.New("tag not found")
	ErrTagAlreadyExists = errors.New("tag already exists")
	ErrInvalidTagName   = errors.New("invalid tag name: must be 1-64 characters")
	ErrInvalidVideoTags = errors.New("invalid video tags: at most 10 distinct tags")

	ErrInvalidSearch = errors.New("invalid search: keyword must not be empty")
)

func IsDuplicateKeyError(err error) bool {
	var mysqlErr *mysql.MySQLError
	return errors.As(err, &mysqlErr) && mysqlErr.Number == 1062
}

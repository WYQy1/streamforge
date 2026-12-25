package response

import (
	"context"
	"errors"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/WYQy1/streamforge/internal/apperror"
)

const (
	CodeOK                 = 0
	CodeInvalidParam       = 40001
	CodeUnauthorized       = 40101
	CodeForbidden          = 40301
	CodeNotFound           = 40401
	CodeUsernameTaken      = 40901
	CodeRefreshRace        = 40902
	CodeInvalidFollow      = 40903
	CodeInvalidVideoStatus = 40904
	CodeDuplicateLike      = 40905
	CodeDuplicateFavorite  = 40906
	CodeTagAlreadyExists   = 40907
	CodeResubmitLimit      = 40908
	CodeGatewayTimeout     = 50401
	CodeInternal           = 50000
)

func Ok(c *gin.Context, status int, data any) {
	c.JSON(status, gin.H{"code": CodeOK, "message": "success", "data": data})
}

func Fail(c *gin.Context, status, code int, message string) {
	c.JSON(status, gin.H{"code": code, "message": message})
}

// ResponseError 是 handler 层统一的错误出口：业务错误按集中映射表转成
// HTTP 状态码、业务码和提示文案；未识别的错误记录日志并返回通用 500。
func ResponseError(c *gin.Context, err error) {
	if err == nil {
		return
	}
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		Fail(c, http.StatusGatewayTimeout, CodeGatewayTimeout, "request timeout")

	case errors.Is(err, apperror.ErrUsernameAlreadyExists):
		Fail(c, http.StatusConflict, CodeUsernameTaken, "username already exists")

	case errors.Is(err, apperror.ErrUserNotFound),
		errors.Is(err, apperror.ErrVideoNotFound),
		errors.Is(err, apperror.ErrCommentNotFound):
		Fail(c, http.StatusNotFound, CodeNotFound, "resource not found")

	case errors.Is(err, apperror.ErrForbidden):
		Fail(c, http.StatusForbidden, CodeForbidden, "permission denied")

	case errors.Is(err, apperror.ErrVideoUnavailable):
		Fail(c, http.StatusNotFound, CodeNotFound, "video not found")

	case errors.Is(err, apperror.ErrVideoNotPending):
		Fail(c, http.StatusConflict, CodeInvalidVideoStatus, "video is not pending")
	case errors.Is(err, apperror.ErrVideoNotEditable):
		Fail(c, http.StatusConflict, CodeInvalidVideoStatus, "video is not editable")
	case errors.Is(err, apperror.ErrVideoNotRejected):
		Fail(c, http.StatusConflict, CodeInvalidVideoStatus, "video is not rejected")
	case errors.Is(err, apperror.ErrVideoNotDeleted):
		Fail(c, http.StatusConflict, CodeInvalidVideoStatus, "video is not deleted")
	case errors.Is(err, apperror.ErrVideoNotRemoved):
		Fail(c, http.StatusConflict, CodeInvalidVideoStatus, "video is not removed")
	case errors.Is(err, apperror.ErrRestoreExpired):
		Fail(c, http.StatusConflict, CodeInvalidVideoStatus, "restore window expired")
	case errors.Is(err, apperror.ErrResubmitLimit):
		Fail(c, http.StatusConflict, CodeResubmitLimit, "resubmit limit exceeded")
	case errors.Is(err, apperror.ErrInvalidReasonCode):
		Fail(c, http.StatusBadRequest, CodeInvalidParam, "invalid reason code")
	case errors.Is(err, apperror.ErrTakedownReasonEmpty):
		Fail(c, http.StatusBadRequest, CodeInvalidParam, "takedown reason is required")

	case errors.Is(err, apperror.ErrInvalidCredentials),
		errors.Is(err, apperror.ErrInvalidRefreshToken),
		errors.Is(err, apperror.ErrSessionNotFound):
		Fail(c, http.StatusUnauthorized, CodeUnauthorized, "unauthorized")

	case errors.Is(err, apperror.ErrRefreshRace):
		Fail(c, http.StatusConflict, CodeRefreshRace, "refresh token rotated, retry")

	case errors.Is(err, apperror.ErrAlreadyFollowing):
		Fail(c, http.StatusConflict, CodeInvalidFollow, "already following")

	case errors.Is(err, apperror.ErrDuplicateLike):
		Fail(c, http.StatusConflict, CodeDuplicateLike, "video already liked")

	case errors.Is(err, apperror.ErrDuplicateFavorite):
		Fail(c, http.StatusConflict, CodeDuplicateFavorite, "video already favorited")

	case errors.Is(err, apperror.ErrCannotFollowYourself):
		Fail(c, http.StatusBadRequest, CodeInvalidParam, "cannot follow yourself")

	case errors.Is(err, apperror.ErrInvalidUsername):
		Fail(c, http.StatusBadRequest, CodeInvalidParam, "invalid username")
	case errors.Is(err, apperror.ErrInvalidPassword):
		Fail(c, http.StatusBadRequest, CodeInvalidParam, "invalid password")
	case errors.Is(err, apperror.ErrInvalidNickname):
		Fail(c, http.StatusBadRequest, CodeInvalidParam, "invalid nickname")
	case errors.Is(err, apperror.ErrNothingToUpdate):
		Fail(c, http.StatusBadRequest, CodeInvalidParam, "nothing to update")
	case errors.Is(err, apperror.ErrInvalidAvatarURL):
		Fail(c, http.StatusBadRequest, CodeInvalidParam, "invalid avatar url")
	case errors.Is(err, apperror.ErrInvalidBio):
		Fail(c, http.StatusBadRequest, CodeInvalidParam, "invalid bio: at most 200 characters")

	case errors.Is(err, apperror.ErrInvalidVideo):
		Fail(c, http.StatusBadRequest, CodeInvalidParam, "invalid video")
	case errors.Is(err, apperror.ErrInvalidVideoTitle):
		Fail(c, http.StatusBadRequest, CodeInvalidParam, "invalid video title")
	case errors.Is(err, apperror.ErrInvalidVideoURL):
		Fail(c, http.StatusBadRequest, CodeInvalidParam, "invalid video url")
	case errors.Is(err, apperror.ErrInvalidCoverURL):
		Fail(c, http.StatusBadRequest, CodeInvalidParam, "invalid cover url")
	case errors.Is(err, apperror.ErrInvalidVideoDuration):
		Fail(c, http.StatusBadRequest, CodeInvalidParam, "invalid video duration")
	case errors.Is(err, apperror.ErrInvalidRejectReason):
		Fail(c, http.StatusBadRequest, CodeInvalidParam, "invalid reject reason")

	case errors.Is(err, apperror.ErrInvalidComment):
		Fail(c, http.StatusBadRequest, CodeInvalidParam, "invalid comment")
	case errors.Is(err, apperror.ErrCommentTooLong):
		Fail(c, http.StatusBadRequest, CodeInvalidParam, "comment too long")
	case errors.Is(err, apperror.ErrTagNotFound):
		Fail(c, http.StatusNotFound, CodeNotFound, "tag not found")
	case errors.Is(err, apperror.ErrTagAlreadyExists):
		Fail(c, http.StatusConflict, CodeTagAlreadyExists, "tag already exists")
	case errors.Is(err, apperror.ErrInvalidTagName):
		Fail(c, http.StatusBadRequest, CodeInvalidParam, "invalid tag name")
	case errors.Is(err, apperror.ErrInvalidVideoTags):
		Fail(c, http.StatusBadRequest, CodeInvalidParam, "invalid video tags")
	// 搜索关键词为空属于参数错误；之前没有这个分支，会落到 default 返回 500。
	case errors.Is(err, apperror.ErrInvalidSearch):
		Fail(c, http.StatusBadRequest, CodeInvalidParam, "invalid search keyword")
	default:
		log.Printf("unhandled error on %s %s: %v", c.Request.Method, c.FullPath(), err)
		Fail(c, http.StatusInternalServerError, CodeInternal, "internal error")
	}
}

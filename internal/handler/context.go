package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/WYQy1/streamforge/internal/response"
)

// 上下文键与 middleware 中 c.Set 的键保持一致，避免各处手写字符串。
const (
	contextKeyUserID    = "user_id"
	contextKeySessionID = "session_id"
)

func getCurrentUserID(c *gin.Context) (uint64, bool) {
	userID, exists := c.Get(contextKeyUserID)
	if !exists {
		return 0, false
	}
	id, ok := userID.(uint64)
	if !ok {
		return 0, false
	}
	return id, true
}

// requireUserID 取当前登录用户；失败时已写出 401 响应，调用方直接 return 即可。
func requireUserID(c *gin.Context) (uint64, bool) {
	userID, ok := getCurrentUserID(c)
	if !ok {
		response.Fail(c, http.StatusUnauthorized, response.CodeUnauthorized, "invalid token")
		return 0, false
	}
	return userID, true
}

// lookupPathID 解析路径里的正整数参数（如 :id、:comment_id）；失败时已写出 400 响应。
// label 用于错误文案，例如 "video" -> "invalid video id"。
func lookupPathID(c *gin.Context, param, label string) (uint64, bool) {
	id, err := strconv.ParseUint(c.Param(param), 10, 64)
	if err != nil || id == 0 {
		response.Fail(c, http.StatusBadRequest, response.CodeInvalidParam, "invalid "+label+" id")
		return 0, false
	}
	return id, true
}

// requireUserAndVideoID 提取当前登录用户与路径中的视频 ID；失败时已写出错误响应。
func requireUserAndVideoID(c *gin.Context) (uint64, uint64, bool) {
	userID, ok := requireUserID(c)
	if !ok {
		return 0, 0, false
	}
	videoID, ok := lookupPathID(c, "id", "video")
	if !ok {
		return 0, 0, false
	}
	return userID, videoID, true
}

func getCurrentSessionID(c *gin.Context) (string, bool) {
	sessionID, exists := c.Get(contextKeySessionID)
	if !exists {
		return "", false
	}
	sid, ok := sessionID.(string)
	if !ok || sid == "" {
		return "", false
	}
	return sid, true
}

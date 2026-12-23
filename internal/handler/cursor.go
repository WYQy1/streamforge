package handler

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/WYQy1/streamforge/internal/pagination"
	"github.com/WYQy1/streamforge/internal/response"
)

const (
	defaultPageLimit = 20
	maxPageLimit     = 100
)

// encodeCursor 把游标编码成不透明字符串，各列表接口统一用这一套。
func encodeCursor(cursor *pagination.Cursor) (string, error) {
	data, err := json.Marshal(cursor)
	if err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(data), nil
}

func decodeCursor(value string) (*pagination.Cursor, error) {
	if len(value) == 0 || len(value) > 1024 {
		return nil, errors.New("invalid cursor")
	}
	data, err := base64.RawURLEncoding.DecodeString(value)
	if err != nil {
		return nil, err
	}
	var cursor pagination.Cursor
	if err := json.Unmarshal(data, &cursor); err != nil {
		return nil, err
	}
	if cursor.ID == 0 || cursor.CreatedAt.IsZero() {
		return nil, errors.New("invalid cursor")
	}
	return &cursor, nil
}

// parsePagination 解析列表接口共用的 limit / cursor 查询参数。
// 参数非法时已写出 400 响应并返回 ok=false，调用方直接 return 即可。
func parsePagination(c *gin.Context) (limit int, cursor *pagination.Cursor, ok bool) {
	limit = defaultPageLimit
	if value := c.Query("limit"); value != "" {
		n, err := strconv.Atoi(value)
		if err != nil || n <= 0 || n > maxPageLimit {
			response.Fail(c, http.StatusBadRequest, response.CodeInvalidParam, "invalid limit")
			return 0, nil, false
		}
		limit = n
	}
	if value := c.Query("cursor"); value != "" {
		decoded, err := decodeCursor(value)
		if err != nil {
			response.Fail(c, http.StatusBadRequest, response.CodeInvalidParam, "invalid cursor")
			return 0, nil, false
		}
		cursor = decoded
	}
	return limit, cursor, true
}

// encodeNextCursor 把分页结果里的游标转成响应里的 *string，没有下一页时为 nil。
func encodeNextCursor(cursor *pagination.Cursor) (*string, error) {
	if cursor == nil {
		return nil, nil
	}
	value, err := encodeCursor(cursor)
	if err != nil {
		return nil, err
	}
	return &value, nil
}

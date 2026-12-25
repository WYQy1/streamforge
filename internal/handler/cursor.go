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

// parsePagination 解析列表接口共用的 limit / cursor 查询参数。
// 参数非法时已写出 400 响应并返回 ok=false，调用方直接 return 即可。
func parsePagination(c *gin.Context) (limit int, cursor *pagination.Cursor, ok bool) {
	limit, ok = parsePageLimit(c)
	if !ok {
		return 0, nil, false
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

func parseRankedPagination(c *gin.Context) (limit int, cursor *pagination.ScoreCursor, ok bool) {
	limit, ok = parsePageLimit(c)
	if !ok {
		return 0, nil, false
	}
	if value := c.Query("cursor"); value != "" {
		decoded, err := decodeScoreCursor(value)
		if err != nil {
			response.Fail(c, http.StatusBadRequest, response.CodeInvalidParam, "invalid cursor")
			return 0, nil, false
		}
		cursor = decoded
	}
	return limit, cursor, true
}

func parsePageLimit(c *gin.Context) (int, bool) {
	if value := c.Query("limit"); value != "" {
		n, err := strconv.Atoi(value)
		if err != nil || n <= 0 || n > maxPageLimit {
			response.Fail(c, http.StatusBadRequest, response.CodeInvalidParam, "invalid limit")
			return 0, false
		}
		return n, true
	}
	return defaultPageLimit, true
}

func decodeCursor(value string) (*pagination.Cursor, error) {
	return decodeOpaqueCursor(value, func(c pagination.Cursor) bool {
		return c.ID != 0 && !c.CreatedAt.IsZero()
	})
}

// encodeNextCursor 把分页结果里的游标转成响应里的 *string，没有下一页时为 nil。
func encodeNextCursor(cursor *pagination.Cursor) (*string, error) {
	return encodeNextOpaqueCursor(cursor)
}

func decodeScoreCursor(value string) (*pagination.ScoreCursor, error) {
	return decodeOpaqueCursor(value, func(c pagination.ScoreCursor) bool {
		return c.ID != 0 && c.Score >= 0
	})
}

func encodeNextScoreCursor(cursor *pagination.ScoreCursor) (*string, error) {
	return encodeNextOpaqueCursor(cursor)
}

func encodeOpaqueCursor[T any](cursor *T) (string, error) {
	data, err := json.Marshal(cursor)
	if err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(data), nil
}

func decodeOpaqueCursor[T any](value string, valid func(T) bool) (*T, error) {
	if len(value) == 0 || len(value) > 1024 {
		return nil, errors.New("invalid cursor")
	}
	data, err := base64.RawURLEncoding.DecodeString(value)
	if err != nil {
		return nil, err
	}
	var cursor T
	if err := json.Unmarshal(data, &cursor); err != nil {
		return nil, err
	}
	if !valid(cursor) {
		return nil, errors.New("invalid cursor")
	}
	return &cursor, nil
}

func encodeNextOpaqueCursor[T any](cursor *T) (*string, error) {
	if cursor == nil {
		return nil, nil
	}
	value, err := encodeOpaqueCursor(cursor)
	if err != nil {
		return nil, err
	}
	return &value, nil
}

// respondPage 统一处理分页接口的“查询结果 → 响应 DTO → JSON 输出”尾部流程。
func respondPage[T any, R any](c *gin.Context, page pagination.Page[T], err error, convert func(pagination.Page[T]) (R, error)) {
	if err != nil {
		response.ResponseError(c, err)
		return
	}
	resp, err := convert(page)
	if err != nil {
		response.ResponseError(c, err)
		return
	}
	response.Ok(c, http.StatusOK, resp)
}

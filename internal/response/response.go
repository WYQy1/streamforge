package response

import "github.com/gin-gonic/gin"

const (
	CodeOK            = 0
	CodeInvalidParam  = 40001
	CodeUnauthorized  = 40101
	CodeNotFound      = 40401
	CodeUsernameTaken = 40901
	CodeRefreshRace   = 40902
	CodeInternal      = 50000
	CodeInvalidFollow = 40902
)

type Response struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

func Ok(c *gin.Context, status int, data any) {
	c.JSON(status, Response{Code: CodeOK, Message: "ok", Data: data})
}

func Fail(c *gin.Context, status int, code int, message string) {
	c.JSON(status, Response{Code: code, Message: message})
}

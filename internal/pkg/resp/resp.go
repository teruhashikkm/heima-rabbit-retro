package resp

import "github.com/gin-gonic/gin"

// 业务状态码，1 成功，其余失败。沿用原接口的字符串风格。
const (
	CodeOK       = "1"
	CodeParam    = "10017"
	CodeNoLogin  = "10019"
	CodeNotExist = "17001"
	CodeStock    = "18001"
	CodeServer   = "10001"
)

// Body 错误响应体。前端 axios 拦截器读的是 message 字段，msg 一并给。
type Body struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Msg     string `json:"msg"`
}

// Fail 直接写错误响应。
func Fail(c *gin.Context, status int, code, msg string) {
	c.JSON(status, Body{Code: code, Message: msg, Msg: msg})
}

// Abort 写错误响应并终止后续 handler。
func Abort(c *gin.Context, status int, code, msg string) {
	c.AbortWithStatusJSON(status, Body{Code: code, Message: msg, Msg: msg})
}

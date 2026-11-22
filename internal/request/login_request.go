package request

// LoginRequest 账号密码登录。
type LoginRequest struct {
	Account  string `json:"account" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// CodeSendQuery 获取短信验证码。
type CodeSendQuery struct {
	Mobile string `form:"mobile" binding:"required"`
}

// CodeLoginRequest 手机验证码登录。
type CodeLoginRequest struct {
	Mobile string `json:"mobile" binding:"required"`
	Code   string `json:"code"`
}

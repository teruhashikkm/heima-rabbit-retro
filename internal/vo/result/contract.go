package result

// Result 是所有响应体的公共契约：业务状态码 + 提示信息 + 数据。
// 所有接口统一返回这三个字段，具体类型由 Body 实现。
type Result interface {
	GetCode() string
	GetMsg() string
	GetData() any
}

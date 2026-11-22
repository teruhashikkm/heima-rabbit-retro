package result

// 常用业务码，1 成功。
const (
	CodeOK   = "1"
	CodeFail = "0"
)

// Body 统一的成功响应体，字段名与原接口一致。
type Body struct {
	Code string `json:"code"`
	Msg  string `json:"msg"`
	Data any    `json:"result"`
}

func (b Body) GetCode() string { return b.Code }
func (b Body) GetMsg() string  { return b.Msg }
func (b Body) GetData() any    { return b.Data }

// OK 成功响应，msg 固定"操作成功"。
func OK(data any) Body {
	return Body{Code: CodeOK, Msg: "操作成功", Data: data}
}

// OKWith 成功响应，自定义 msg。
func OKWith(data any, msg string) Body {
	return Body{Code: CodeOK, Msg: msg, Data: data}
}

// Of 自定义业务码，用于业务失败但仍返回 200 的场景。
func Of(code, msg string, data any) Body {
	return Body{Code: code, Msg: msg, Data: data}
}

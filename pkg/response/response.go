// response 包定义统一响应格式，对标原项目 AjaxResult 和 TableDataInfo
package response

const (
	CodeSuccess      = 200
	CodeUnauthorized = 401
	CodeError        = 500
	CodeWarn         = 601
)

// Response 统一 JSON 响应结构体
type Response struct {
	Code int         `json:"code"`
	Msg  string      `json:"msg"`
	Data interface{} `json:"data,omitempty"`
}

// PageResult 分页查询响应结构体
type PageResult struct {
	Code  int         `json:"code"`
	Msg   string      `json:"msg"`
	Total int64       `json:"total"`
	Rows  interface{} `json:"rows"`
}

// Success 返回操作成功的响应（msg 默认为"操作成功"）
func Success(data interface{}) *Response {
	return &Response{Code: CodeSuccess, Msg: "操作成功", Data: data}
}

// SuccessWithMsg 返回成功响应并指定自定义消息
func SuccessWithMsg(msg string, data interface{}) *Response {
	return &Response{Code: CodeSuccess, Msg: msg, Data: data}
}

// Error 返回操作失败响应（code=500）
func Error(msg string) *Response {
	return &Response{Code: CodeError, Msg: msg}
}

// ErrorWithCode 返回自定义错误码的失败响应
func ErrorWithCode(code int, msg string) *Response {
	return &Response{Code: code, Msg: msg}
}

// Warn 返回警告响应（code=601）
func Warn(msg string) *Response {
	return &Response{Code: CodeWarn, Msg: msg}
}

// Page 返回分页查询结果
func Page(total int64, rows interface{}) *PageResult {
	return &PageResult{
		Code:  CodeSuccess,
		Msg:   "查询成功",
		Total: total,
		Rows:  rows,
	}
}

// ToAjax 根据 rowsAffected 返回成功或失败响应
func ToAjax(rowsAffected int64) *Response {
	if rowsAffected > 0 {
		return Success(nil)
	}
	return Error("操作失败")
}

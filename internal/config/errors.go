package config

import (
	"net/http"
)

// CodeError 自定义错误类型，携带HTTP状态码
type CodeError struct {
	Code    int    `json:"code"`    // HTTP状态码
	Message string `json:"message"` // 错误信息
}

func (e *CodeError) Error() string {
	return e.Message
}

// NewCodeError 创建一个新的CodeError
func NewCodeError(code int, message string) *CodeError {
	return &CodeError{
		Code:    code,
		Message: message,
	}
}

// 预定义错误
var (
	// 400 错误
	ErrorParameterInvalid      = NewCodeError(http.StatusBadRequest, "parameter_invalid")        // 请求参数错误
	ErrorEmailInvalid          = NewCodeError(http.StatusBadRequest, "email_invalid")            // 邮箱格式错误
	ErrorEmailRegistered       = NewCodeError(http.StatusBadRequest, "email_registered")         // 邮箱已注册
	ErrorPasswordTooShort      = NewCodeError(http.StatusBadRequest, "password_too_short")       // 密码太短
	ErrorVerificationTimeout   = NewCodeError(http.StatusBadRequest, "verification_timeout")     // 校验码超过有效期
	ErrorTooFrequently         = NewCodeError(http.StatusBadRequest, "too_frequently")           // 过于频繁
	ErrorEmailNotRegistered    = NewCodeError(http.StatusUnauthorized, "email_not_registered")   // 邮箱尚未注册
	ErrorPasswordIncorrect     = NewCodeError(http.StatusUnauthorized, "password_incorrect")     // 密码错误
	ErrorVerificationIncorrect = NewCodeError(http.StatusUnauthorized, "verification_incorrect") // 校验码错误
	ErrorPasswordInvalid       = NewCodeError(http.StatusUnauthorized, "password_invalid")       // 密码格式错误
)

// WrapError 包装普通error为CodeError
func WrapError(err error) *CodeError {
	if err == nil {
		return nil
	}

	// 如果已经是CodeError，直接返回
	if ce, ok := err.(*CodeError); ok {
		return ce
	}

	// 默认包装为500错误
	return NewCodeError(http.StatusInternalServerError, err.Error())
}

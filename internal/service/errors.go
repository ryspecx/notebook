// Package service 实现笔记应用的业务逻辑。
package service

import (
	"errors"
	"fmt"
)

// 服务层通用错误。
var (
	// ErrUnauthorized 认证失败或会话无效。
	ErrUnauthorized = errors.New("认证失败")
)

// ValidationError 表示请求参数不合法，携带可直接展示给用户的原因。
type ValidationError struct {
	Message string
}

// Error 实现 error 接口。
func (e *ValidationError) Error() string {
	return e.Message
}

// invalid 构造参数校验错误。
func invalid(format string, args ...any) error {
	return &ValidationError{Message: fmt.Sprintf(format, args...)}
}

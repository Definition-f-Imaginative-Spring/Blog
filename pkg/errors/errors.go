package errors

import "fmt"

// BizError 业务错误
type BizError struct {
	Code    int
	Message string
	Err     error
}

func (e *BizError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("[%d] %s: %v", e.Code, e.Message, e.Err)
	}
	return fmt.Sprintf("[%d] %s", e.Code, e.Message)
}

// New 创建新的业务错误
func New(code int, message string) *BizError {
	return &BizError{
		Code:    code,
		Message: message,
	}
}

// NewWithErr 创建带原始错误的业务错误
func NewWithErr(code int, message string, err error) *BizError {
	return &BizError{
		Code:    code,
		Message: message,
		Err:     err,
	}
}

// NewDefault 创建使用默认消息的业务错误
func NewDefault(code int) *BizError {
	return &BizError{
		Code:    code,
		Message: GetMessage(code),
	}
}

var (
	ErrUserNotFound       = NewDefault(CodeUserNotFound)
	ErrUserAlreadyExists  = NewDefault(CodeUserAlreadyExists)
	ErrUserDisabled       = NewDefault(CodeUserDisabled)
	ErrInvalidCredentials = NewDefault(CodeInvalidCredentials)
	ErrInvalidCaptcha     = NewDefault(CodeInvalidCaptcha)
	ErrRoleNotFound       = NewDefault(CodeRoleNotFound)
	ErrMenuNotFound       = NewDefault(CodeMenuNotFound)
)

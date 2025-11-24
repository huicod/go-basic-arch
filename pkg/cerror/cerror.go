package cerror

import "fmt"

type CodeError struct {
	Code int32
	Msg  string
}

// Error 实现 error 接口
func (e *CodeError) Error() string {
	return fmt.Sprintf("Code: %d, Message: %s", e.Code, e.Msg)
}

func NewCodeError(code int32, msg string) *CodeError {
	return &CodeError{
		Code: code,
		Msg:  msg,
	}
}

func NoError() *CodeError {
	return nil
}

package dto

// BaseResponse 统一响应结构
type BaseResponse struct {
	Code      int    `json:"code"`
	Msg       string `json:"msg"`
	RequestID string `json:"request_id"`
}

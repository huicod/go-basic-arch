package dto

// UserSupportRequest 点赞/取消点赞 请求
type UserSupportRequest struct {
	CommentId uint `json:"comment_id" binding:"required"`
}

// UserSupportTestRequest 查询点赞状态请求
type UserSupportTestRequest struct {
	CommentId uint `json:"comment_id" binding:"required"`
}

// UserSupportTestResponse 查询点赞状态响应
type UserSupportTestResponse struct {
	BaseResponse
	Status bool `json:"status"` // true: 已点赞, false: 未点赞
}

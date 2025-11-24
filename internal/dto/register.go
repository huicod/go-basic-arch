package dto

// 注册请求
type RegisterRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Username string `json:"username" binding:"required"`
	Nickname string `json:"nickname"`
	Password string `json:"password" binding:"required,min=6,max=12"`
}

// 注册响应
type RegisterResponse struct {
	BaseResponse
}

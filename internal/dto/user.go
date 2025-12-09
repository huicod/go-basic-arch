package dto

// 用户信息
type UserInfo struct {
	Email    string `json:"email"`
	Username string `json:"username"`
	Nickname string `json:"nickname"`
	Avatar   string `json:"avatar"`
	UUID     string `json:"uuid"`
}

// 获取用户信息响应
type GetUserInfoResponse struct {
	BaseResponse
	UserInfo UserInfo `json:"user_info,omitempty"`
}

// 更新用户信息请求
type UpdateUserReq struct {
	Nickname string `json:"nickname,omitempty" binding:"omitempty,min=1,max=50"`
	Avatar   string `json:"avatar,omitempty" binding:"omitempty,url"`
}

// 更新用户信息响应
type UpdateUserResponse struct {
	BaseResponse
}

// 修改密码请求
type UpdatePasswordReq struct {
	OldPassword string `json:"old_password" binding:"required,min=6,max=20"`
	NewPassword string `json:"new_password" binding:"required,min=6,max=20"`
}

type UploadAvatarResponse struct {
	BaseResponse
	AvatarUrl string `json:"avatar_url"`
}

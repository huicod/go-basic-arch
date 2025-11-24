package dto

// refresh请求 刷新令牌请求
type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

// refresh response 刷新令牌响应 返回一个新的 accesstoken
type RefreshTokenResponse struct {
	BaseResponse
	AccessToken  string `json:"access_token,omitempty"`
	RefreshToken string `json:"refresh_token,omitempty"`
}

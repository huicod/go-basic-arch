package dto

// FollowRequest 关注/取消关注/查询状态
type FollowRequest struct {
	// 修复：添加 form 标签以支持 ShouldBindQuery
	Type int  `json:"type" form:"type" binding:"oneof=0 1"`
	ID   uint `json:"id" form:"id" binding:"required"`
}

// FollowStatusResponse
type FollowStatusResponse struct {
	BaseResponse
	Status bool `json:"status"`
}

// FollowListRequest 获取关注/粉丝列表
type FollowListRequest struct {
	Page     int  `form:"page,default=1"`
	PageSize int  `form:"pageSize,default=20"`
	Type     *int `form:"type" binding:"omitempty,oneof=0 1"` // 选填筛选
}

// FollowItem 列表项
type FollowItem struct {
	ID           uint   `json:"id"`
	Type         int    `json:"type"`
	Name         string `json:"name"`
	Avatar       string `json:"avatar"`
	Introduction string `json:"introduction"`
}

// FollowListResponse
type FollowListResponse struct {
	BaseResponse
	Data  []FollowItem `json:"data"`
	Total int64        `json:"total"`
}

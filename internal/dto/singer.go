package dto

// AddSingerRequest 添加歌手请求参数
type AddSingerRequest struct {
	// binding:"required" 表示必填
	Name         string `json:"name" binding:"required"`
	Sex          int    `json:"sex" binding:"gte=0,lte=3"`                     // 限制 0-3
	Pic          string `json:"pic" binding:"omitempty,url"`                   // 可选，如果是URL格式最好
	Birth        string `json:"birth" binding:"omitempty,datetime=2006-01-02"` // 字符串转时间
	Location     string `json:"location"`
	Introduction string `json:"introduction"`
}

// AddSingerResponse 响应（复用 BaseResponse 即可，不需要额外数据）
type AddSingerResponse struct {
	BaseResponse
}

// UpdateSingerRequest 更新歌手信息请求
type UpdateSingerRequest struct {
	ID           uint   `json:"id" binding:"required"`
	Name         string `json:"name"`
	Sex          int    `json:"sex" binding:"omitempty,gte=0,lte=3"`
	Birth        string `json:"birth" binding:"omitempty,datetime=2006-01-02"`
	Location     string `json:"location"`
	Introduction string `json:"introduction"`
}

// deleteSingerRequest 删除歌手请求
type DeleteSingerRequest struct {
	ID int `json:"id" binding:"required"`
}

// SingerListRequest 通用列表查询 (分页)
type SingerListRequest struct {
	Page     int    `json:"page" form:"page,default=1"`                     // 页码
	PageSize int    `json:"pageSize" form:"pageSize,default=20"`            // 每页数量
	Name     string `json:"name" form:"name"`                               // 选填：歌手名模糊查询
	Sex      *int   `json:"sex" form:"sex" binding:"omitempty,gte=0,lte=3"` // 选填：性别 (使用指针以区分 0 和 空)
}

// SingerInfo 用于列表返回的歌手详情
type SingerInfo struct {
	Id           uint   `json:"id"`
	Name         string `json:"name"`
	Sex          int    `json:"sex"`
	Pic          string `json:"pic"`
	Birth        string `json:"birth"` // 返回格式化后的日期字符串
	Location     string `json:"location"`
	Introduction string `json:"introduction"`
}

// SingerListResponse 歌手列表响应
type SingerListResponse struct {
	BaseResponse
	Data  []SingerInfo `json:"data"`
	Total int64        `json:"total"`
}

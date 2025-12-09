package dto

import "time"

// AddSongListRequest 添加歌单请求
type AddSongListRequest struct {
	Title        string `json:"title" binding:"required"`
	Pic          string `json:"pic" binding:"omitempty,url"` // 图片路径
	Introduction string `json:"introduction"`
	Style        string `json:"style"`
}

// UpdateSongListRequest 更新歌单信息
type UpdateSongListRequest struct {
	ID           uint   `json:"id" binding:"required"`
	Title        string `json:"title"`
	Introduction string `json:"introduction"`
	Style        string `json:"style"`
}

// SongSheetInfo 歌单详情 (单条)
// 避免使用 SongListInfo，以免混淆
type SongSheetInfo struct {
	Id           uint      `json:"id"`
	Title        string    `json:"title"`
	Pic          string    `json:"pic"`
	Introduction string    `json:"introduction"`
	Style        string    `json:"style"`
	CreateAt     time.Time `json:"create_at"` // 这里的字段类型要和 Model 保持一致
}

// SongSheetListResponse 歌单列表响应
// 注意：不要命名为 SongListResponse，因为 dto/song.go 已经占用了
type SongSheetListResponse struct {
	BaseResponse
	Data  []SongSheetInfo `json:"data"`
	Total int64           `json:"total"`
}

// GetSongListRequest 查询请求 (支持分页、标题模糊、风格模糊)
type GetSongListRequest struct {
	Page     int    `json:"page" form:"page,default=1"`
	PageSize int    `json:"pageSize" form:"pageSize,default=20"`
	Title    string `json:"title" form:"title"` // 标题模糊搜索
	Style    string `json:"style" form:"style"` // 风格模糊搜索
}

// UpdateSongListPicResponse 更新图片响应
type UpdateSongListPicResponse struct {
	BaseResponse
	Url string `json:"url"`
}

package dto

import "time"

// AddSongRequest 添加歌曲请求 (Service层接收的数据)
// 注意：API层会处理文件上传，将路径赋值给 Url, Pic, Lyric
type AddSongRequest struct {
	SingerId     uint   `json:"singer_id" form:"singer_id" binding:"required"`
	Name         string `json:"name" form:"name" binding:"required"`
	Introduction string `json:"introduction" form:"introduction"`
	Url          string `json:"url"`   // 歌曲文件路径 (API处理后填入)
	Pic          string `json:"pic"`   // 封面图片路径 (API处理后填入)
	Lyric        string `json:"lyric"` // 歌词内容或路径 (API处理后填入)
}

// AddSongResponse
type AddSongResponse struct {
	BaseResponse
}

// UpdateSongRequest 更新歌曲信息 (不包含文件，文件单独接口更新)
type UpdateSongRequest struct {
	ID           uint   `json:"id" binding:"required"`
	Name         string `json:"name"`
	Introduction string `json:"introduction"`
	Lyric        string `json:"lyric"` // 支持直接更新文本歌词
}

// UpdateSongResponse 通用更新响应
type UpdateSongResponse struct {
	BaseResponse
}

// UpdateSongUrlResponse 更新文件路径响应
type UpdateSongUrlResponse struct {
	BaseResponse
	Url string `json:"url"` // 返回新的文件路径
}

// SongListRequest 歌曲列表查询
type SongListRequest struct {
	Page       int    `json:"page" form:"page,default=1"`
	PageSize   int    `json:"pageSize" form:"pageSize,default=20"`
	Name       string `json:"name" form:"name"`               // 歌名模糊搜索
	SingerId   uint   `json:"singer_id" form:"singer_id"`     // 按歌手筛选
	SingerName string `json:"singer_name" form:"singer_name"` // 按歌手名模糊搜索
}

// SongDetailInfo 歌曲详情 (包含关联的统计数据)
type SongDetailInfo struct {
	Id           uint      `json:"id"`
	SingerId     uint      `json:"singer_id"`
	Name         string    `json:"name"`
	Introduction string    `json:"introduction"`
	Pic          string    `json:"pic"`
	Lyric        string    `json:"lyric"`
	Url          string    `json:"url"`
	CreateAt     time.Time `json:"create_at"`

	// 统计数据 (来自 SongStat)
	PlayCount    uint64 `json:"play_count"`
	CollectCount uint64 `json:"collect_count"`
	CommentCount uint64 `json:"comment_count"`
	ShareCount   uint64 `json:"share_count"`
}

// SongListResponse
type SongListResponse struct {
	BaseResponse
	Data  []SongDetailInfo `json:"data"`
	Total int64            `json:"total"`
}

// SongDetailRequest 获取歌曲详情请求
type SongDetailRequest struct {
	ID uint `form:"id" json:"id" binding:"required"`
}

// SongDetailResponse 响应（复用 SongDetailInfo）
type SongDetailResponse struct {
	BaseResponse
	Data SongDetailInfo `json:"data"`
}

// SongStatRequest 获取歌曲统计数据请求
type SongStatRequest struct {
	ID uint `form:"id" json:"id" binding:"required"`
}

// SongStatInfo 纯统计数据
type SongStatInfo struct {
	PlayCount    uint64 `json:"play_count"`
	CollectCount uint64 `json:"collect_count"`
	CommentCount uint64 `json:"comment_count"`
	ShareCount   uint64 `json:"share_count"`
}

// SongStatResponse
type SongStatResponse struct {
	BaseResponse
	Data SongStatInfo `json:"data"`
}

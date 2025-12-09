package dto

// AddListSongRequest 给歌单添加歌曲请求
type AddListSongRequest struct {
	SongListId uint `json:"songListId" binding:"required"`
	SongId     uint `json:"songId" binding:"required"`
}

// DeleteListSongRequest 从歌单删除歌曲请求
type DeleteListSongRequest struct {
	SongListId uint `json:"songListId" binding:"required"`
	SongId     uint `json:"songId" binding:"required"`
}

// ListSongDetailRequest 获取歌单详情(歌曲列表)请求
type ListSongDetailRequest struct {
	SongListId uint `form:"songListId" json:"songListId" binding:"required"`
	Page       int  `form:"page,default=1" json:"page"`
	PageSize   int  `form:"pageSize,default=20" json:"pageSize"`
}

// ListSongDetailResponse 歌单详情响应 (复用 SongDetailInfo)
type ListSongDetailResponse struct {
	BaseResponse
	Data  []SongDetailInfo `json:"data"` // 复用 song.go 中的详情结构
	Total int64            `json:"total"`
}

package dto

// AddCollectionRequest 添加收藏请求
type AddCollectionRequest struct {
	Type       int  `json:"type" binding:"oneof=0 1"` // 0:歌曲, 1:歌单
	SongId     uint `json:"song_id"`                  // 当 type=0 时必填
	SongListId uint `json:"song_list_id"`             // 当 type=1 时必填
}

// DeleteCollectionRequest 取消收藏请求 (参数同添加)
type DeleteCollectionRequest struct {
	Type       int  `json:"type" form:"type" binding:"oneof=0 1"`
	SongId     uint `json:"song_id" form:"song_id"`
	SongListId uint `json:"song_list_id" form:"song_list_id"`
}

// CollectionStatusRequest 查询收藏状态请求
type CollectionStatusRequest struct {
	Type       int  `form:"type" binding:"oneof=0 1"`
	SongId     uint `form:"song_id"`
	SongListId uint `form:"song_list_id"`
}

// CollectionStatusResponse
type CollectionStatusResponse struct {
	BaseResponse
	Status bool `json:"status"` // true: 已收藏, false: 未收藏
}

// GetCollectionListRequest 获取收藏列表请求
type GetCollectionListRequest struct {
	UserId   uint `form:"user_id" binding:"required"` // 查看谁的收藏列表
	Type     int  `form:"type" binding:"oneof=0 1"`   // 必须指定查看哪种类型的收藏
	Page     int  `form:"page,default=1"`
	PageSize int  `form:"pageSize,default=20"`
}

// CollectionListResponse 收藏列表响应
// 由于歌曲和歌单结构不同，Data 使用 interface{}，在 Service 层根据 Type 填充不同结构
type CollectionListResponse struct {
	BaseResponse
	Data  interface{} `json:"data"` // []SongDetailInfo 或 []SongSheetInfo
	Total int64       `json:"total"`
}

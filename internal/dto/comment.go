package dto

// AddCommentRequest 发布评论
type AddCommentRequest struct {
	Type        int    `json:"type" binding:"oneof=0 1"`   // 0:歌曲, 1:歌单
	SongId      *uint  `json:"song_id"`                    // 歌曲ID
	SongListId  *uint  `json:"song_list_id"`               // 歌单ID
	Content     string `json:"content" binding:"required"` // 内容
	ParentId    *uint  `json:"parent_id"`                  // 父评论ID
	ReplyUserId *uint  `json:"reply_user_id"`              // 被回复人ID
}

// DeleteCommentRequest 删除评论
type DeleteCommentRequest struct {
	// 兼容 Query 和 JSON 删除，加上 form 标签
	ID uint `json:"id" form:"id" binding:"required"`
}

// LikeCommentRequest 点赞评论
type LikeCommentRequest struct {
	ID uint `json:"id" form:"id" binding:"required"`
}

// CommentListRequest 获取评论列表
type CommentListRequest struct {
	Page       int   `form:"page,default=1"`
	PageSize   int   `form:"pageSize,default=20"`
	SongId     *uint `form:"songId"`     // 注意：对应 URL ?songId=1
	SongListId *uint `form:"songListId"` // 对应 URL ?songListId=1
}

// CommentUserInfo 评论用户信息
type CommentUserInfo struct {
	Id       uint   `json:"id"`
	Nickname string `json:"nickname"`
	Avatar   string `json:"avatar"`
}

// CommentInfo 评论详情(树状)
type CommentInfo struct {
	Id        uint             `json:"id"`
	UserInfo  CommentUserInfo  `json:"user_info"`
	ReplyUser *CommentUserInfo `json:"reply_user"`
	Content   string           `json:"content"`
	Up        int              `json:"up"`
	CreateAt  string           `json:"create_at"`
	IsOwner   bool             `json:"is_owner"`
	Children  []CommentInfo    `json:"children"`
}

// CommentListResponse
type CommentListResponse struct {
	BaseResponse
	Data  []CommentInfo `json:"data"`
	Total int64         `json:"total"`
}

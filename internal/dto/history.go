package dto

import "time"

// AddHistoryRequest 上报播放记录请求
type AddHistoryRequest struct {
	SongId   uint   `json:"song_id" binding:"required"`
	Progress int    `json:"progress"` // 播放进度(秒)，用于防抖判断 (如 <30s 不记录)
	Duration int    `json:"duration"` // 歌曲总时长(秒)
	Platform string `json:"platform"` // 来源平台 (web, mobile)
}

// HistoryMessage 发送到 Kafka 的消息结构体
// 消费者将解析这个结构体进行落库
type HistoryMessage struct {
	UserId   uint      `json:"user_id"`
	SongId   uint      `json:"song_id"`
	PlayTime time.Time `json:"play_time"`
	Progress int       `json:"progress"`
	Duration int       `json:"duration"`
	Platform string    `json:"platform"`
}

// HistoryItem 历史记录列表返回项
type HistoryItem struct {
	SongDetailInfo        // 复用 SongDetailInfo
	PlayTimeStr    string `json:"play_time_str"` // 格式化后的时间
}

// GetHistoryResponse 响应
type GetHistoryResponse struct {
	BaseResponse
	Data []HistoryItem `json:"data"`
}

package service

import (
	"context"
	"encoding/json"
	"fmt"
	"go-basic-arch/internal/dao"
	"go-basic-arch/internal/dao/model"
	"go-basic-arch/internal/dto"
	"go-basic-arch/pkg/cerror"
	"go-basic-arch/pkg/coder"
	"go-basic-arch/pkg/config"
	"go-basic-arch/pkg/logger"
	"strconv"
	"time"

	"github.com/IBM/sarama"
	"go.uber.org/zap"
)

// AddPlayHistory 上报播放记录 (生产者)
// 核心逻辑：不查库，直接丢入 Kafka
func AddPlayHistory(userId uint, req *dto.AddHistoryRequest) *cerror.CodeError {
	// 1. 组装消息体
	msgObj := dto.HistoryMessage{
		UserId:   userId,
		SongId:   req.SongId,
		PlayTime: time.Now(),
		Progress: req.Progress,
		Duration: req.Duration,
		Platform: req.Platform,
	}

	// 2. 序列化
	msgBytes, err := json.Marshal(msgObj)
	if err != nil {
		logger.Error("历史记录消息序列化失败", zap.Error(err))
		return cerror.NewCodeError(coder.JSON_BIND_ERROR, "数据处理异常")
	}

	// 3. 构建 Kafka 消息
	// Key: 使用 UserId 转字符串。
	// 作用：Kafka 的 HashPartitioner 会根据 Key 确保同一个用户的消息总是进入同一个 Partition。
	// 这对于后续如果需要保证"顺序消费"非常重要（虽然历史记录对严格顺序要求不高，但这是好习惯）。
	kafkaMsg := &sarama.ProducerMessage{
		Topic: config.AppConfig.Kafka.TopicPlayHistory,
		Key:   sarama.StringEncoder(strconv.Itoa(int(userId))),
		Value: sarama.ByteEncoder(msgBytes),
	}

	// 4. 发送消息
	partition, offset, err := dao.KafkaProducer.SendMessage(kafkaMsg)
	if err != nil {
		logger.Error("发送播放记录到Kafka失败",
			zap.Uint("user_id", userId),
			zap.Error(err))
		// 在高并发场景下，如果 Kafka 挂了，可以降级为直接丢弃或写入本地日志，避免阻塞 API
		// 这里为了演示严谨性，返回错误
		return cerror.NewCodeError(coder.KAFKA_SEND_FAILED, "服务繁忙，请稍后重试")
	}

	// 可选：Debug 日志
	logger.Debug("播放记录已投递",
		zap.Int32("partition", partition),
		zap.Int64("offset", offset),
		zap.Uint("user_id", userId))

	return nil
}

// GetRecentHistory 获取最近播放列表
func GetRecentHistory(userId uint, page, pageSize int) ([]dto.HistoryItem, int64, *cerror.CodeError) {
	ctx := context.Background()
	redisKey := fmt.Sprintf("user:history:%d", userId)

	// 计算 Redis 索引 (ZRevRange 是按分数从大到小，0是最新)
	start := int64((page - 1) * pageSize)
	stop := start + int64(pageSize) - 1

	// 1. 尝试从 Redis 获取 SongIDs (倒序)
	songIdStrs, err := dao.RedisClient.ZRevRange(ctx, redisKey, start, stop).Result()

	var songIds []uint
	// 如果 Redis 挂了或者 Key 不存在，err 可能是 nil 但结果为空，或者 redis.Nil
	// 这里做个简单判断：如果有数据，直接用；没数据，走降级
	if err == nil && len(songIdStrs) > 0 {
		for _, s := range songIdStrs {
			// Redis 返回的是 string，需要转换
			// 略去错误处理，假设存进去的是 int
			var id uint
			fmt.Sscanf(s, "%d", &id)
			songIds = append(songIds, id)
		}
		// 获取总数
		total, _ := dao.RedisClient.ZCard(ctx, redisKey).Result()

		// 组装详情
		items := fetchSongDetails(songIds, userId)
		return items, total, nil
	}

	// 2. 降级：Redis 未命中，查 MySQL play_history 表
	logger.Info("历史记录缓存未命中，查询数据库", zap.Uint("user_id", userId))

	var histories []model.PlayHistory
	var total int64

	db := dao.DB.Model(&model.PlayHistory{}).Where("user_id = ?", userId)
	db.Count(&total)

	if err := db.Order("play_time DESC").
		Offset(int(start)).Limit(pageSize).
		Find(&histories).Error; err != nil {
		return nil, 0, cerror.NewCodeError(coder.DB_QUERY_FAILED, err.Error())
	}

	if len(histories) == 0 {
		return []dto.HistoryItem{}, 0, nil
	}

	for _, h := range histories {
		songIds = append(songIds, h.SongId)
	}

	// 3. 组装详情
	items := fetchSongDetails(songIds, userId)
	// 注意：MySQL 查出来的 items 可能顺序乱了（因为 fetchSongDetails 是 IN 查询），需要重新按 songIds 排序
	// 或者 fetchSongDetails 内部处理好 Map。

	// 简单的重新排序逻辑
	orderedItems := make([]dto.HistoryItem, 0, len(items))
	itemMap := make(map[uint]dto.HistoryItem)
	for _, item := range items {
		itemMap[item.Id] = item
	}
	for _, id := range songIds {
		if item, ok := itemMap[id]; ok {
			// 这里如果是 DB 查出来的，可以用 DB 的 PlayTime 覆盖
			// 但 fetchSongDetails 没这个参数。简单起见，仅返回歌曲信息。
			orderedItems = append(orderedItems, item)
		}
	}

	return orderedItems, total, nil
}

// 辅助函数：根据 ID 批量查歌曲详情并转换为 HistoryItem
func fetchSongDetails(songIds []uint, userId uint) []dto.HistoryItem {
	if len(songIds) == 0 {
		return []dto.HistoryItem{}
	}

	var songs []model.Song
	dao.DB.Where("id IN ?", songIds).Find(&songs)

	// 查统计
	var stats []model.SongStat
	statMap := make(map[uint]model.SongStat)
	dao.DB.Where("song_id IN ?", songIds).Find(&stats)
	for _, s := range stats {
		statMap[s.SongId] = s
	}

	// 构造结果
	var result []dto.HistoryItem
	for _, s := range songs {
		st := statMap[s.Id]

		// 指针处理
		pic := ""
		if s.Pic != nil {
			pic = *s.Pic
		}
		// ... 其他字段处理略 ...

		item := dto.HistoryItem{
			SongDetailInfo: dto.SongDetailInfo{
				Id:        s.Id,
				Name:      s.Name,
				Pic:       pic,
				Url:       s.Url,
				SingerId:  s.SingerId,
				PlayCount: st.PlayCount,
				// ...
			},
			// 注意：Redis ZSet 取出来只有 ID，没有具体的 PlayTime（虽然 Score 是时间戳，但 ZRevRange 不返回 Score）
			// 如果需要精确显示“10分钟前”，需要用 ZRevRangeWithScores。
			// 这里简化，暂不返回具体时间字符串，或者前端根据排序自己展示
			PlayTimeStr: "",
		}
		result = append(result, item)
	}
	return result
}

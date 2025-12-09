package service

import (
	"context"
	"encoding/json"
	"fmt"
	"go-basic-arch/internal/dao"
	"go-basic-arch/internal/dao/model"
	"go-basic-arch/internal/dto"
	"go-basic-arch/pkg/config"
	"go-basic-arch/pkg/logger"
	"time"

	"github.com/IBM/sarama"
	"github.com/go-redis/redis/v8"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// HistoryConsumer 历史记录消费者处理器
type HistoryConsumer struct{}

// Setup 在会话开始前运行
func (h *HistoryConsumer) Setup(sarama.ConsumerGroupSession) error {
	logger.Info("历史记录消费者: Session 开始")
	return nil
}

// Cleanup 在会话结束后运行
func (h *HistoryConsumer) Cleanup(sarama.ConsumerGroupSession) error {
	logger.Info("历史记录消费者: Session 结束")
	return nil
}

// ConsumeClaim 核心消费循环
func (h *HistoryConsumer) ConsumeClaim(session sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
	// 循环读取消息通道
	for msg := range claim.Messages() {
		// 1. 处理消息
		processHistoryMessage(msg.Value)

		// 2. 标记消息已处理 (Commit Offset)
		session.MarkMessage(msg, "")
	}
	return nil
}

// processHistoryMessage 处理单条业务逻辑
func processHistoryMessage(value []byte) {
	var msg dto.HistoryMessage
	if err := json.Unmarshal(value, &msg); err != nil {
		logger.Error("历史记录反序列化失败", zap.Error(err))
		return
	}

	// === 业务逻辑 1: 有效性校验 (防抖) ===
	// 规则：实际播放进度 < 30秒 且 不足总时长的 10%，视为无效试听
	// 注意：这里需要前端传准确的 Duration 和 Progress
	if msg.Duration > 0 {
		threshold := 30
		if msg.Duration/10 < threshold {
			threshold = msg.Duration / 10 // 取较小值
		}
		if msg.Progress < threshold {
			// logger.Debug("播放时间过短，忽略记录", zap.Int("progress", msg.Progress))
			return
		}
	}

	ctx := context.Background()

	// === 业务逻辑 2: 写入热数据 (Redis ZSet) ===
	// Key: user:history:{uid}
	// Score: 当前时间戳 (保证最新播放排在最前)
	// Member: song_id
	redisKey := fmt.Sprintf("user:history:%d", msg.UserId)

	// 使用 Pipeline 减少网络 RTT
	pipe := dao.RedisClient.Pipeline()

	// ZADD: 添加或更新分数
	pipe.ZAdd(ctx, redisKey, &redis.Z{
		Score:  float64(time.Now().Unix()),
		Member: msg.SongId,
	})

	// ZREMRANGEBYRANK: 保持列表长度（例如只保留最近 300 首）
	// 删除排名 0 到 -301 的元素（即保留分数最高的300个）
	// Redis ZRemRangeByRank 删除的是“低分”数据吗？
	// 默认 ZSet 是按分数从小到大排。我们要保留分数（时间）最大的。
	// 所以我们要删除的是 0 到 (总数 - 301)。
	// 简便写法：ZRemRangeByRank(key, 0, -301)
	pipe.ZRemRangeByRank(ctx, redisKey, 0, -301)

	// 设置过期时间 (例如 30 天不听就过期，节省内存)
	pipe.Expire(ctx, redisKey, 30*24*time.Hour)

	if _, err := pipe.Exec(ctx); err != nil {
		logger.Error("Redis 写入失败", zap.Error(err))
		// Redis 失败通常不阻断流程，继续写 DB
	}

	// === 业务逻辑 3: 写入冷数据 (MySQL) ===
	// 使用 GORM 的 Upsert (On Conflict Update)
	history := model.PlayHistory{
		UserId:   msg.UserId,
		SongId:   msg.SongId,
		PlayTime: msg.PlayTime,
		CreateAt: time.Now(),
		UpdateAt: time.Now(),
		Count:    1,
	}

	// SQL 逻辑:
	// INSERT INTO play_history ...
	// ON DUPLICATE KEY UPDATE play_time = VALUES(play_time), count = count + 1, updated_at = NOW()
	err := dao.DB.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "user_id"}, {Name: "song_id"}}, // 联合唯一索引列
		DoUpdates: clause.Assignments(map[string]interface{}{
			"play_time":  msg.PlayTime,
			"updated_at": time.Now(),
			"count":      gorm.Expr("count + 1"), // 播放次数 +1
		}),
	}).Create(&history).Error

	if err != nil {
		logger.Error("MySQL 写入失败", zap.Error(err))
		// 严重错误，实际生产中可能需要重试队列或死信队列
	}
}

// StartHistoryConsumer 启动入口 (在 main.go 调用)
func StartHistoryConsumer() {
	consumer := &HistoryConsumer{}
	ctx := context.Background()

	// 必须在一个死循环中运行，因为 Rebalance 会导致 ConsumeClaim 返回
	go func() {
		for {
			topic := config.AppConfig.Kafka.TopicPlayHistory
			if topic == "" {
				logger.Warn("未配置历史记录 Topic，消费者退出")
				return
			}

			err := dao.KafkaConsumerGroup.Consume(ctx, []string{topic}, consumer)
			if err != nil {
				logger.Error("消费者 Consume 错误", zap.Error(err))
				time.Sleep(2 * time.Second) // 避免错误死循环占满 CPU
			}
		}
	}()
	logger.Info("历史记录消费者服务已启动")
}

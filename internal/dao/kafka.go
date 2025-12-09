package dao

import (
	"go-basic-arch/pkg/config"
	"go-basic-arch/pkg/logger"
	"time"

	"github.com/IBM/sarama"
	"go.uber.org/zap"
)

var (
	KafkaProducer      sarama.SyncProducer
	KafkaConsumerGroup sarama.ConsumerGroup
)

// InitKafkaProducer 初始化 Kafka 同步生产者
// 为什么选 SyncProducer?
// 在 API 层，我们需要确保消息"确实"进入了缓冲队列，以便给前端返回 200 OK。
// 虽然 AsyncProducer 更快，但在高可靠性要求下（虽然日志允许少量丢失，但面试时强调可靠性更好），Sync 模式更稳健。
func InitKafkaProducer() {
	if len(config.AppConfig.Kafka.Addr) == 0 {
		logger.Warn("Kafka地址未配置，跳过初始化")
		return
	}

	cfg := sarama.NewConfig()
	// 生产者配置
	cfg.Producer.RequiredAcks = sarama.WaitForLocal      // 只等待 Leader 确认
	cfg.Producer.Partitioner = sarama.NewHashPartitioner // 基于 Key 的 Hash 分区，保证同一个 User 的消息去往同一个 Partition
	cfg.Producer.Return.Successes = true                 // 成功交付的消息将在 Successes 通道返回
	cfg.Producer.Timeout = 5 * time.Second

	var err error
	KafkaProducer, err = sarama.NewSyncProducer(config.AppConfig.Kafka.Addr, cfg)
	if err != nil {
		logger.Fatal("Kafka生产者初始化失败", zap.Error(err))
	}

	logger.Info("Kafka生产者初始化成功", zap.Strings("addr", config.AppConfig.Kafka.Addr))
}

// InitKafkaConsumer 初始化 Kafka 消费者组
func InitKafkaConsumer() {
	if len(config.AppConfig.Kafka.Addr) == 0 {
		return
	}

	cfg := sarama.NewConfig()
	cfg.Version = sarama.V2_8_0_0 // 指定版本，防止兼容性问题
	cfg.Consumer.Return.Errors = true
	// OffsetNewest: 仅消费启动后的新消息（视业务需求而定，也可以用 OffsetOldest）
	cfg.Consumer.Offsets.Initial = sarama.OffsetNewest
	// 分区分配策略
	cfg.Consumer.Group.Rebalance.GroupStrategies = []sarama.BalanceStrategy{sarama.NewBalanceStrategyRange()}

	var err error
	KafkaConsumerGroup, err = sarama.NewConsumerGroup(
		config.AppConfig.Kafka.Addr,
		config.AppConfig.Kafka.ConsumerGroup, // 在 config.yaml 中配置 group_id
		cfg,
	)
	if err != nil {
		logger.Fatal("Kafka消费者组初始化失败", zap.Error(err))
	}

	logger.Info("Kafka消费者组初始化成功", zap.String("group", config.AppConfig.Kafka.ConsumerGroup))
}

// CloseKafka 资源释放 (更新)
func CloseKafka() {
	if KafkaProducer != nil {
		KafkaProducer.Close()
	}
	if KafkaConsumerGroup != nil {
		KafkaConsumerGroup.Close()
	}
}

package dao

import (
	"context"

	"github.com/go-redis/redis/v8"
)

var (
	// RedisClient 全局Redis客户端
	RedisClient *redis.Client
)

// InitRedis 初始化Redis连接
func InitRedis(addr, password string, db, poolSize, minIdle int) {
	if addr == "" {
		return
	}
	RedisClient = redis.NewClient(&redis.Options{
		Addr:         addr,
		Password:     password,
		DB:           db,
		PoolSize:     poolSize,
		MinIdleConns: minIdle,
	})
}

// PingRedis 测试Redis连接
func PingRedis(ctx context.Context) error {
	if RedisClient == nil {
		return nil
	}
	_, err := RedisClient.Ping(ctx).Result()
	return err
}

package gopool

import (
	"go-basic-arch/pkg/logger"

	"github.com/panjf2000/ants/v2"
	"go.uber.org/zap"
)

var GlobalPool *ants.Pool

// Init 初始化全局协程池
// size: 协程池容量
func Init(size int) {
	var err error
	// GlobalPool, err = ants.NewPool(size, ants.WithNonblocking(true)) // 非阻塞模式，池满时返回错误而不是阻塞
	GlobalPool, err = ants.NewPool(size, ants.WithNonblocking(false))
	if err != nil {
		logger.Fatal("初始化协程池失败", zap.Error(err))
	}
	logger.Info("协程池初始化成功", zap.Int("size", size))
}

// Submit 提交任务到协程池
func Submit(task func()) {
	if GlobalPool == nil {
		logger.Warn("协程池未初始化，使用原生 goroutine 执行")
		go task()
		return
	}

	err := GlobalPool.Submit(task)
	if err != nil {
		// 假如池满了，根据业务重要性决定策略：
		// 1. 降级为原生 go func() (这里采用此策略，保证业务执行) ???
		// 2. 丢弃任务并记录日志
		// 3. 阻塞等待 (需去掉 WithNonblocking 选项)

		// !!!这里修改成了阻塞等待
		logger.Warn("提交任务到协程池失败(可能已满)，降级为原生goroutine", zap.Error(err))
		// go task()
	}
}

// Release 释放资源
func Release() {
	if GlobalPool != nil {
		GlobalPool.Release()
	}
}

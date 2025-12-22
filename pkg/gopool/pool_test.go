package gopool

import (
	"fmt"
	"go-basic-arch/pkg/logger"
	"os"
	"runtime"
	"sync"
	"testing"
	"time"

	"github.com/panjf2000/ants/v2"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// TestMain 是测试的入口，用于进行全局初始化
func TestMain(m *testing.M) {
	// 1. 初始化一个简单的 Logger，避免 gopool.Init() 时因为 logger 为 nil 而 panic
	initTestLogger()

	// 2. 初始化 gopool
	Init(5000)

	// 3. 运行所有测试
	code := m.Run()

	// 4. 清理资源
	Release()

	os.Exit(code)
}

// initTestLogger 初始化一个仅控制台输出的 Logger
func initTestLogger() {
	encoderConfig := zapcore.EncoderConfig{
		TimeKey:      "time",
		LevelKey:     "level",
		MessageKey:   "msg",
		EncodeLevel:  zapcore.LowercaseLevelEncoder,
		EncodeTime:   zapcore.ISO8601TimeEncoder,
		EncodeCaller: zapcore.ShortCallerEncoder,
	}
	// 仅输出到 stdout
	core := zapcore.NewCore(
		zapcore.NewConsoleEncoder(encoderConfig),
		zapcore.Lock(os.Stdout),
		// 注意：这里设置为 InfoLevel 以便你可以看到 "Gopool Running" 等日志，
		// 如果觉得太吵可以改为 ErrorLevel
		zap.NewAtomicLevelAt(zapcore.InfoLevel),
	)
	logger.Logger = zap.New(core)
}

// 模拟一个简单的计算任务
func demoTask() {
	var j int
	for i := 0; i < 1000; i++ {
		j++
	}
}

// 辅助函数：打印内存和协程状态
func printMemStats(tag string) {
	// 强制 GC 排除干扰
	runtime.GC()
	time.Sleep(10 * time.Millisecond)

	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	fmt.Printf("[%s]\tGoroutines: %d\tStackInUse: %.2f MB\tHeapAlloc: %.2f MB\n",
		tag,
		runtime.NumGoroutine(),
		float64(m.StackInuse)/1024/1024,
		float64(m.HeapAlloc)/1024/1024,
	)
}

// --- 单元测试 ---

// TestMemoryUsage 对比原生协程与 Gopool 的内存占用
func TestMemoryUsage(t *testing.T) {
	const TaskCount = 100000 // 模拟 10万 个任务并发

	// 任务：模拟耗时操作，持有协程一段时间
	task := func(wg *sync.WaitGroup) {
		defer wg.Done()
		time.Sleep(500 * time.Millisecond)
	}

	// 1. 原生 Goroutine 测试
	fmt.Println("\n------ 开始原生 Goroutine 测试 ------")
	var wg1 sync.WaitGroup
	wg1.Add(TaskCount)

	start := time.Now()
	// 启动监控协程
	go func() {
		time.Sleep(200 * time.Millisecond)
		printMemStats("Native Running")
	}()

	for i := 0; i < TaskCount; i++ {
		go task(&wg1)
	}
	wg1.Wait()
	fmt.Printf("原生耗时: %v\n", time.Since(start))

	// 休息一下让资源回收
	time.Sleep(1 * time.Second)
	runtime.GC()

	// 2. Gopool 测试
	fmt.Println("\n------ 开始 Gopool 测试 (强制阻塞模式) ------")
	Release() // 释放旧池

	// 【关键修改】为了展示省内存效果，我们必须强制使用“阻塞模式”
	// 如果使用 Nonblocking=true (你原本的配置)，池满后会降级为 go func()，导致内存无法节省。
	var err error
	GlobalPool, err = ants.NewPool(5000, ants.WithNonblocking(false))
	if err != nil {
		t.Fatal(err)
	}

	var wg2 sync.WaitGroup
	wg2.Add(TaskCount)

	start = time.Now()
	// 启动监控协程
	go func() {
		time.Sleep(200 * time.Millisecond) // 等待任务填满池子
		printMemStats("Gopool Running")
	}()

	for i := 0; i < TaskCount; i++ {
		// 注意：因为是阻塞模式，当池满时，这里的 Submit 会阻塞，直到有 Worker 空闲
		err := GlobalPool.Submit(func() {
			task(&wg2)
		})
		if err != nil {
			t.Error(err)
		}
	}
	wg2.Wait()
	fmt.Printf("Gopool耗时: %v\n", time.Since(start))
}

func TestSubmit(t *testing.T) {
	var wg sync.WaitGroup
	wg.Add(1)
	Submit(func() {
		defer wg.Done()
		t.Log("任务在协程池中执行")
	})
	wg.Wait()
}

// --- 基准测试 ---

func BenchmarkNativeGo_Concurrent(b *testing.B) {
	const BatchSize = 100
	for i := 0; i < b.N; i++ {
		var wg sync.WaitGroup
		wg.Add(BatchSize)
		for j := 0; j < BatchSize; j++ {
			go func() {
				defer wg.Done()
				demoTask()
			}()
		}
		wg.Wait()
	}
}

func BenchmarkGopool_Concurrent(b *testing.B) {
	const BatchSize = 100
	for i := 0; i < b.N; i++ {
		var wg sync.WaitGroup
		wg.Add(BatchSize)
		for j := 0; j < BatchSize; j++ {
			Submit(func() {
				defer wg.Done()
				demoTask()
			})
		}
		wg.Wait()
	}
}

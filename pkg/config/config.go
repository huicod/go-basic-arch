package config

import (
	"fmt"
	"go-basic-arch/pkg/logger"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/viper"
	"go.uber.org/zap"
)

// Config 应用配置结构
type Config struct {
	MySQL struct {
		DSN             string `mapstructure:"dsn"`
		MaxIdleConns    int    `mapstructure:"max_idle_conns" default:"10"`
		MaxOpenConns    int    `mapstructure:"max_open_conns" default:"100"`
		ConnMaxLifetime int    `mapstructure:"conn_max_lifetime" default:"3600"` // 秒
	} `mapstructure:"mysql"` // 确保 mapstructure 标签存在
	JWT struct {
		// 修复：将 ApiSecret 更改为 SigningKey 以匹配 .yaml 和 token.go
		SigningKey              string `mapstructure:"signing_key"`
		ExpiresTime             int    `mapstructure:"expires_time" default:"86400"` // 秒
		RefreshTokenSecret      string `mapstructure:"refresh_token_secret"`         // <-- 新增
		RefreshTokenExpiresTime int    `mapstructure:"refresh_token_expires_time"`   // <-- 新增
		Issuer                  string `mapstructure:"issuer" default:"chat-lion"`
		RefreshTime             int    `mapstructure:"refresh_time" default:"43200"` // 秒 (此字段在go-basic-arch中未使用，但保留)
	} `mapstructure:"jwt"` // 确保 mapstructure 标签存在
	Server struct {
		Port         int      `mapstructure:"port" default:"8081"`
		Host         string   `mapstructure:"host" default:"127.0.0.1"`
		Environment  string   `mapstructure:"environment" default:"development"`
		ServiceName  string   `mapstructure:"service_name" default:"chat-lion"`
		ReadTimeout  int      `mapstructure:"read_timeout" default:"60"`  // 秒
		WriteTimeout int      `mapstructure:"write_timeout" default:"60"` // 秒
		CorsOrigins  []string `mapstructure:"cors_origins"`               // CORS允许的源
		Mode         string   `mapstructure:"mode" default:"debug"`       // 修复：添加 Mode 字段以匹配 dev.yaml
	} `mapstructure:"server"` // 确保 mapstructure 标签存在
	Redis struct {
		Addr         string `mapstructure:"addr" default:"localhost:6379"`
		Password     string `mapstructure:"password"`
		DB           int    `mapstructure:"db" default:"0"`
		PoolSize     int    `mapstructure:"pool_size" default:"100"`
		MinIdleConns int    `mapstructure:"min_idle_conns" default:"10"`
	} `mapstructure:"redis"` // 确保 mapstructure 标签存在
	Log struct {
		Level      string `mapstructure:"level" default:"info"`
		FilePath   string `mapstructure:"file_path" default:"logs"`
		MaxSize    int    `mapstructure:"max_size" default:"100"`   // MB
		MaxBackups int    `mapstructure:"max_backups" default:"10"` // 保留的旧文件个数
		MaxAge     int    `mapstructure:"max_age" default:"30"`     // 天
		Compress   bool   `mapstructure:"compress" default:"true"`
		Format     string `mapstructure:"format" default:"console"` // 修复：添加 Format
		Output     string `mapstructure:"output" default:"stdout"`  // 修复：添加 Output
	} `mapstructure:"log"` // 确保 mapstructure 标签存在
	Upload struct {
		SavePath string `mapstructure:"save_path" default:"./static/uploads"`
		MaxSize  int    `mapstructure:"max_size" default:"10"` // MB
		Domain   string `mapstructure:"domain" default:"http://localhost:9922"`
	} `mapstructure:"upload"`
	Kafka struct {
		Addr             []string `mapstructure:"addr"`
		TopicPlayHistory string   `mapstructure:"topic_play_history"`
		ConsumerGroup    string   `mapstructure:"consumer_group"`
		MaxRetries       int      `mapstructure:"max_retries" default:"3"`
	} `mapstructure:"kafka"`
}

var (
	// AppConfig 全局配置对象
	AppConfig Config
	// configPaths 配置文件搜索路径
	configPaths = []string{
		"config/",
		"../config/",
		"../../config/",
	}
)

// LoadConfig 加载配置
func LoadConfig(env string) Config {
	// 设置环境变量前缀
	viper.SetEnvPrefix("CHAT") // 使用 "CHAT" 还是 "APP" 取决于你的部署习惯，这里保持原样
	viper.AutomaticEnv()
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	// 根据环境参数设置配置文件名
	configName := fmt.Sprintf("config.%s", env)
	viper.SetConfigName(configName)
	logger.Info("加载配置文件", zap.String("config_name", configName))

	viper.SetConfigType("yaml")

	// 添加配置文件搜索路径
	for _, path := range configPaths {
		viper.AddConfigPath(path)
	}
	logger.Info("配置文件搜索路径", zap.Strings("paths", configPaths))

	// 读取环境变量中的配置文件路径
	if configPath := os.Getenv("CHAT_CONFIG_PATH"); configPath != "" {
		viper.AddConfigPath(configPath)
	}

	// 读取配置文件
	if err := viper.ReadInConfig(); err != nil {
		logger.Error("读取配置文件失败", zap.Error(err))
		// 如果是配置文件不存在，则创建默认配置文件
		if _, ok := err.(viper.ConfigFileNotFoundError); ok {
			if err := createDefaultConfig(); err != nil {
				logger.Fatal("创建默认配置文件失败", zap.Error(err))
			}
		} else {
			logger.Fatal("配置文件错误", zap.Error(err))
		}
	}

	// 解析配置到结构体
	if err := viper.Unmarshal(&AppConfig); err != nil {
		logger.Fatal("解析配置文件失败", zap.Error(err))
	}

	// 打印当前使用的配置文件路径
	logger.Info("加载配置文件成功",
		zap.String("config_file", viper.ConfigFileUsed()),
		zap.String("environment", AppConfig.Server.Environment))

	return AppConfig
}

// createDefaultConfig 创建默认配置文件
func createDefaultConfig() error {
	// 确保配置目录存在
	configDir := "config"
	if err := os.MkdirAll(configDir, 0755); err != nil {
		return fmt.Errorf("创建配置目录失败: %w", err)
	}

	// 修复：创建与 go-basic-arch 匹配的默认 config.yaml
	configPath := filepath.Join(configDir, "config.yaml")
	defaultConfig := `mysql:
  dsn: "root:0220059cyCY@tcp(localhost:3306)/lionchat_base?charset=utf8mb4&parseTime=True&loc=Local"
  max_idle_conns: 10
  max_open_conns: 100
  conn_max_lifetime: 3600

jwt:
  signing_key: "chat-lion-key"
  expires_time: 86400
  refresh_token_secret: "refresh-secret"
  refresh_token_expires_time: 2419200
  issuer: "go-basic-arch"

server:
  port: 9922
  host: "127.0.0.1"
  environment: "development"
  service_name: "go-basic-arch"
  read_timeout: 60
  write_timeout: 60
  mode: "debug"
  cors_origins:
    - "http://localhost:3000"

redis:
  addr: "localhost:6379"
  password: ""
  db: 0
  pool_size: 100
  min_idle_conns: 10

log:
  level: "debug"
  file_path: "logs"
  max_size: 100
  max_backups: 10
  max_age: 30
  compress: true
  format: "console"
  output: "stdout"
`

	// 写入默认配置
	if err := os.WriteFile(configPath, []byte(defaultConfig), 0644); err != nil {
		return fmt.Errorf("写入默认配置文件失败: %w", err)
	}

	// 重新加载配置
	return viper.ReadInConfig()
}

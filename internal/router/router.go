package router

import (
	"context"
	"go-basic-arch/api"
	"go-basic-arch/internal/middlewares"
	"go-basic-arch/pkg/config"
	"go-basic-arch/pkg/logger"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	"reflect"
	"strings"

	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
)

var webEngine *gin.Engine

var AppRouterGroups map[string]*gin.RouterGroup = map[string]*gin.RouterGroup{}

var server *http.Server

func InitWebEngine(c *config.Config) {
	gin.SetMode(gin.ReleaseMode)
	gin.DefaultWriter = io.Discard
	gin.DefaultErrorWriter = io.Discard

	if c.Server.Mode == "debug" {
		gin.SetMode(gin.DebugMode)
	}

	webEngine = gin.New()

	// Validator 验证器
	if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
		// 注册一个自定义函数，让 validator 在返回错误时使用 json 标签作为字段名
		v.RegisterTagNameFunc(func(fld reflect.StructField) string {
			name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
			if name == "-" {
				return ""
			}
			return name
		})
	}

	webEngine.Use(middlewares.RequestID())

	if c.Server.Mode == "debug" {
		webEngine.Use(gin.Recovery())
	}

	InitCors(c)
	InitRouterGroups()
	InitMiddleware()
	InitRouter()
	logger.Info("Web引擎初始化完成")
}

func RunEngine(c *config.Config) {
	server = &http.Server{
		Addr:         ":" + strconv.Itoa(c.Server.Port),
		Handler:      webEngine,
		ReadTimeout:  time.Duration(c.Server.ReadTimeout) * time.Second,
		WriteTimeout: time.Duration(c.Server.WriteTimeout) * time.Second,
	}

	logger.Info("启动Web服务器", zap.String("addr", server.Addr))
	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("启动Web服务器失败", zap.Error(err))
		}
	}()
}

func StopEngine() {
	if server == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second) // 5秒超时
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		logger.Error("Web服务器优雅下线失败", zap.Error(err))
	} else {
		logger.Info("Web服务器已优雅关闭")
	}
}

func InitRouterGroups() {
	// 公共路由组
	AppRouterGroups["user"] = webEngine.Group("v1/api/user")
	AppRouterGroups["admin-public"] = webEngine.Group("v1/api/admin") // 用于 Admin 登录

	// 受保护的路由组
	AppRouterGroups["profile"] = webEngine.Group("v1/api/profile")
	AppRouterGroups["admin-protected"] = webEngine.Group("v1/api/admin") // 用于 Admin 鉴权
}

func InitCors(c *config.Config) {
	corsOrigins := c.Server.CorsOrigins
	if len(corsOrigins) == 0 {
		corsOrigins = []string{"http://localhost:3000"}
	}

	webEngine.Use(cors.New(cors.Config{
		AllowOrigins:     corsOrigins,
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization", "Accept", "X-Requested-With", middlewares.XRequestIDKey},
		ExposeHeaders:    []string{"Content-Length", middlewares.XRequestIDKey},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))
}

func InitMiddleware() {
	// 保护 Profile 路由 (需要 user 或 admin 角色)
	AppRouterGroups["profile"].Use(middlewares.JwtMiddleware()).Use(middlewares.CasbinMiddleware())

	// 保护 Admin 路由 (需要 admin 角色)
	AppRouterGroups["admin-protected"].Use(middlewares.JwtMiddleware()).Use(middlewares.CasbinMiddleware())
}

func InitRouter() {
	// *** 用户相关的路由 (公共)
	AppRouterGroups["user"].POST("/login", api.Login)
	AppRouterGroups["user"].POST("/register", api.Register)
	AppRouterGroups["user"].POST("/refresh", api.RefreshToken)

	// *** 个人资料相关的路由 (受 'user'/'admin' 保护)
	AppRouterGroups["profile"].GET("/info", api.GetUserInfo)
	AppRouterGroups["profile"].POST("/update", api.UpdateUserInfo)

	// *** Admin 相关的路由
	// 公共
	AppRouterGroups["admin-public"].POST("/login", api.AdminLogin)

	// 受保护 (示例)
	// AppRouterGroups["admin-protected"].GET("/users", api.ListAllUsers)
}

// InitSwaggerRouter 初始化 Swagger 路由
func InitSwaggerRouter() {
	if webEngine == nil {
		logger.Error("Gin引擎未初始化")
		return
	}
	// 访问localhost:xxxx/swagger/index.html
	logger.Info("注册Swagger路由 /swagger/*any")
	webEngine.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
}

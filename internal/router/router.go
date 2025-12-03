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
	"strings"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	"reflect"

	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
)

var webEngine *gin.Engine

var AppRouterGroups map[string]*gin.RouterGroup = map[string]*gin.RouterGroup{}

var server *http.Server

func InitWebEngine(c *config.Config) {
	// 设置 Gin 模式
	if c.Server.Mode == "debug" {
		gin.SetMode(gin.DebugMode)
	} else {
		gin.SetMode(gin.ReleaseMode)
	}

	gin.DefaultWriter = io.Discard
	gin.DefaultErrorWriter = io.Discard

	webEngine = gin.New()

	if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
		v.RegisterTagNameFunc(func(fld reflect.StructField) string {
			name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
			if name == "-" {
				return ""
			}
			return name
		})
	}
	// --- [关键修改] 中间件注册顺序很重要 ---
	// 1. RequestID 最先执行，确保后续日志都有 ID
	webEngine.Use(middlewares.RequestID())
	// 2. Logger 记录请求详情
	webEngine.Use(middlewares.ZapLogger())
	// 3. Recovery 捕获 Panic，防止崩溃
	webEngine.Use(middlewares.CustomRecovery())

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
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		logger.Error("Web服务器优雅下线失败", zap.Error(err))
	} else {
		logger.Info("Web服务器已优雅关闭")
	}
}

func InitRouterGroups() {
	AppRouterGroups["user"] = webEngine.Group("v1/api/user")
	AppRouterGroups["admin-public"] = webEngine.Group("v1/api/admin")
	AppRouterGroups["profile"] = webEngine.Group("v1/api/profile")
	AppRouterGroups["admin-protected"] = webEngine.Group("v1/api/admin")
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
	// 保护 Profile 路由
	// 只允许 "user" 角色访问 (管理员如果有自己的资料接口应另开)
	AppRouterGroups["profile"].Use(middlewares.JwtMiddleware()).Use(middlewares.RoleRequired("user"))

	// 保护 Admin 路由
	// 允许 "admin" 或 "superadmin" 访问
	AppRouterGroups["admin-protected"].Use(middlewares.JwtMiddleware()).Use(middlewares.RoleRequired("admin", "superadmin"))
}

func InitRouter() {
	AppRouterGroups["user"].POST("/login", api.Login)
	AppRouterGroups["user"].POST("/register", api.Register)
	AppRouterGroups["user"].POST("/refresh", api.RefreshToken)

	AppRouterGroups["profile"].GET("/info", api.GetUserInfo)
	AppRouterGroups["profile"].POST("/update", api.UpdateUserInfo)

	AppRouterGroups["admin-public"].POST("/login", api.AdminLogin)
}

func InitSwaggerRouter() {
	if webEngine == nil {
		logger.Error("Gin引擎未初始化")
		return
	}
	logger.Info("注册Swagger路由 /swagger/*any")
	webEngine.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
}

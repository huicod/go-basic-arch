package router

import (
	"context"
	"go-basic-arch/api"
	"go-basic-arch/internal/middlewares"
	"go-basic-arch/pkg/config"
	"go-basic-arch/pkg/logger"
	"io"
	"net/http"
	"net/http/pprof"
	"strconv"
	"strings"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"go.uber.org/zap"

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
	AppRouterGroups["singer"] = webEngine.Group("v1/api/singer")
	AppRouterGroups["static-source"] = webEngine.Group("v1/api")
	AppRouterGroups["song"] = webEngine.Group("v1/api/song")
	AppRouterGroups["songList"] = webEngine.Group("v1/api/songList")
	AppRouterGroups["listSong"] = webEngine.Group("v1/api/listSong")
	AppRouterGroups["collection"] = webEngine.Group("v1/api/collection")
	AppRouterGroups["comment"] = webEngine.Group("v1/api/comment")
	AppRouterGroups["userSupport"] = webEngine.Group("v1/api/userSupport")
	AppRouterGroups["follow"] = webEngine.Group("v1/api/follow")
	AppRouterGroups["history"] = webEngine.Group("v1/api/history")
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
	AppRouterGroups["singer"].Use(middlewares.JwtMiddleware()).Use(middlewares.RoleRequired("admin", "superadmin"))
	AppRouterGroups["song"].Use(middlewares.JwtMiddleware()).Use(middlewares.RoleRequired("admin", "superadmin"))
	AppRouterGroups["songList"].Use(middlewares.JwtMiddleware()).Use(middlewares.RoleRequired("admin", "superadmin"))
	AppRouterGroups["listSong"].Use(middlewares.JwtMiddleware()).Use(middlewares.RoleRequired("admin", "superadmin"))
	AppRouterGroups["collection"].Use(middlewares.JwtMiddleware()).Use(middlewares.RoleRequired("user", "admin", "superadmin"))
	AppRouterGroups["history"].Use(middlewares.JwtMiddleware()).Use(middlewares.RoleRequired("user", "admin", "superadmin"))
}

func InitRouter() {
	AppRouterGroups["user"].POST("/login", api.Login)
	AppRouterGroups["user"].POST("/register", api.Register)
	AppRouterGroups["user"].POST("/refresh", api.RefreshToken)

	AppRouterGroups["profile"].GET("/info", api.GetUserInfo)
	AppRouterGroups["profile"].POST("/update", api.UpdateUserInfo)
	AppRouterGroups["profile"].POST("/avatar/update", api.UpdateAvatar)
	AppRouterGroups["profile"].POST("/updatePassword", api.UpdatePassword)

	AppRouterGroups["admin-public"].POST("/login", api.AdminLogin)

	// --- 歌手模块 (管理端 - 需要鉴权) ---
	singerAdmin := AppRouterGroups["singer"]
	{
		singerAdmin.POST("/add", api.AddSinger)
		singerAdmin.DELETE("/delete", api.DeleteSinger)
		singerAdmin.POST("/update", api.UpdateSinger)
		singerAdmin.POST("/avatar/update", api.UpdateSingerAvatar)
	}

	// --- 歌手模块 (公开端 - 无需鉴权) ---
	singerPublic := webEngine.Group("v1/api/singer")
	{
		singerPublic.GET("", api.GetAllSingers) // GET /singer
		singerPublic.GET("/name/detail", api.GetSingerByName)
		singerPublic.GET("/sex/detail", api.GetSingerBySex)
	}

	// --- 歌曲模块 (公开端) ---
	// 注意：Song 模块很多是公开读的，写操作才需要 admin 权限
	// 建议把读接口放在 Public 组
	songPublic := webEngine.Group("v1/api/song")
	{
		songPublic.GET("", api.GetSongList) // 原有的
		songPublic.GET("/detail", api.GetSongDetail)
		songPublic.GET("/stat", api.GetSongStat)
		songPublic.GET("/singer/detail", api.GetSongsBySingerID)
		songPublic.GET("/singerName/detail", api.GetSongsBySingerName)
	}

	// --- 歌曲模块 (管理端 - 写操作) ---
	songAdmin := AppRouterGroups["song"] // 这在 InitRouterGroups 里定义，且应用了鉴权中间件
	{
		songAdmin.POST("/add", api.AddSong)
		songAdmin.DELETE("/delete", api.DeleteSong)
		songAdmin.POST("/update", api.UpdateSongInfo)
		songAdmin.POST("/img/update", api.UpdateSongPic)
		songAdmin.POST("/url/update", api.UpdateSongUrl)
		songAdmin.POST("/lrc/update", api.UpdateSongLrc)
	}

	staticGroup := AppRouterGroups["static-source"]
	{
		// 1. 获取歌曲文件
		staticGroup.GET("/user01/:fileName", api.GetSongFile)
		// 2. 获取歌手图片
		staticGroup.GET("/user01/singer/img/:fileName", api.GetSingerImg)
		// 3. 获取歌单图片
		staticGroup.GET("/user01/songlist/:fileName", api.GetSongListImg)
		// 4. 获取歌曲封面
		staticGroup.GET("/user01/singer/song/:fileName", api.GetSongImg)
		// 5. 获取用户头像
		staticGroup.GET("/img/avatorImages/:fileName", api.GetUserAvatar)
		// FileDownloadController 路由 (强制下载)
		staticGroup.GET("/download/:fileName", api.DownloadFile)
	}

	songListPublic := webEngine.Group("v1/api/songList")
	{
		songListPublic.GET("", api.GetSongLists)                        // 获取所有
		songListPublic.GET("/likeTitle/detail", api.GetSongListByTitle) // 按标题搜
		songListPublic.GET("/style/detail", api.GetSongListByStyle)     // 按风格搜
	}

	// --- 歌单模块 (管理端 - 写操作) ---
	// 使用带鉴权的路由组
	songListAdmin := AppRouterGroups["songList"]
	{
		songListAdmin.POST("/add", api.AddSongList)
		songListAdmin.DELETE("/delete", api.DeleteSongList)
		songListAdmin.POST("/update", api.UpdateSongListInfo)
		songListAdmin.POST("/img/update", api.UpdateSongListPic)
	}

	listSongPublic := webEngine.Group("v1/api/listSong")
	{
		listSongPublic.GET("/detail", api.GetListSongDetail) // 获取歌单内的歌曲
	}

	// --- 歌单歌曲关联 (管理端 - 写) ---
	listSongAdmin := AppRouterGroups["listSong"]
	{
		listSongAdmin.POST("/add", api.AddListSong)         // 添加歌曲到歌单
		listSongAdmin.DELETE("/delete", api.DeleteListSong) // 从歌单删除歌曲
		// 暂时不实现 update，因为 ListSong 表通常只有关联关系，没有额外信息需要更新
	}

	colGroup := AppRouterGroups["collection"]
	{
		colGroup.POST("/add", api.AddCollection)
		colGroup.DELETE("/delete", api.DeleteCollection)
		colGroup.GET("/status", api.GetCollectionStatus) // 查询“我”是否收藏
	}

	// --- 收藏模块 (公开 - 查看列表) ---
	// 假设查看某人的收藏是公开的，如果只能看自己的，则移到上面的 group 中
	// newdemand.md 中是 /collection/detail，这里我们放在 public 组
	colPublic := webEngine.Group("v1/api/collection")
	{
		colPublic.GET("/detail", api.GetCollectionDetail)
	}

	commentGroup := AppRouterGroups["comment"]
	{
		// 1. 需要鉴权的接口 (Add, Delete, Like)
		// 使用 Group 生成一个新的子组来应用中间件
		protected := commentGroup.Group("")
		protected.Use(middlewares.JwtMiddleware())
		{
			protected.POST("/add", api.AddComment)
			protected.POST("/like", api.LikeComment)
			// 删除接口允许 User 删除自己的，也允许 Admin 删除
			// RoleRequired 比较严格，这里使用普通 JWT，在 Service 层判断是否是 Owner 或 Admin
			protected.DELETE("/delete", api.DeleteComment)
		}

		// 2. 公开接口 (Get List)
		// 注意：虽然是公开，但如果用户登录了，最好能解析出 token 获取 userId 以判断 IsOwner
		// 但目前的中间件架构如果 Token 错误会直接 401。
		// 为了简便，未登录用户无法判断 IsOwner (默认为 false)，已登录前端需带 Token。
		// 这里我们可以做一个 SoftAuth 中间件，或者直接公开，不解析 Token (IsOwner=false)
		commentGroup.GET("/song/detail", api.GetSongComments)
		commentGroup.GET("/songList/detail", api.GetSongListComments)
	}

	userSupportGroup := AppRouterGroups["userSupport"]
	userSupportGroup.Use(middlewares.JwtMiddleware())
	{
		userSupportGroup.POST("/insert", api.InsertUserSupport) // 点赞
		userSupportGroup.POST("/delete", api.DeleteUserSupport) // 取消点赞
		userSupportGroup.POST("/test", api.TestUserSupport)     // 查询状态
	}

	// --- 社交模块 (需要鉴权) ---
	followGroup := AppRouterGroups["follow"]
	followGroup.Use(middlewares.JwtMiddleware())
	{
		followGroup.POST("/add", api.AddFollow)         // 关注
		followGroup.POST("/delete", api.DeleteFollow)   // 取消关注
		followGroup.GET("/status", api.GetFollowStatus) // 查询状态
		followGroup.GET("/list", api.GetMyFollows)      // 我的关注
		followGroup.GET("/fans", api.GetMyFans)         // 我的粉丝
	}

	// --- 历史记录模块 ---
	historyGroup := AppRouterGroups["history"]
	{
		historyGroup.POST("/add", api.AddHistory)
		historyGroup.GET("/recent", api.GetRecentHistory)
	}

	monitorGroup := webEngine.Group("/ops")
	{
		// 1. Prometheus 指标接口
		monitorGroup.GET("/metrics", gin.WrapH(promhttp.Handler()))

		// 2. pprof 性能剖析接口 (简单粗暴的挂载方式)
		// 访问 http://localhost:9922/ops/pprof/ 可以看到菜单
		monitorGroup.GET("/pprof/*any", gin.WrapH(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			path := r.URL.Path
			path = strings.TrimPrefix(path, "/ops/pprof/")

			switch path {
			case "":
				pprof.Index(w, r)
			case "cmdline":
				pprof.Cmdline(w, r)
			case "profile":
				pprof.Profile(w, r)
			case "symbol":
				pprof.Symbol(w, r)
			case "trace":
				pprof.Trace(w, r)
			default:
				pprof.Index(w, r)
			}
		})))
	}
}

func InitSwaggerRouter() {
	if webEngine == nil {
		logger.Error("Gin引擎未初始化")
		return
	}
	logger.Info("注册Swagger路由 /swagger/*any")
	webEngine.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
}

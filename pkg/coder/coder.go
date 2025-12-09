package coder

// 错误码定义
const (
	// ========== 通用错误 (1000-1099) ==========
	SUCCESS            = 0    // 成功
	JSON_BIND_ERROR    = 1000 // JSON绑定错误
	INVALID_PARAMETER  = 1001 // 参数无效
	RESOURCE_NOT_FOUND = 1008 // 资源未找到
	SERVER_PANIC       = 1009 //服务器内部错误

	// ========== 用户相关错误 (1100-1199) ==========
	USER_NOT_FOUND = 1100 // 用户不存在

	// ========== 歌手相关错误 (1200-1299) ==========
	SINGER_NOT_FOUND      = 1200 // 歌手不存在
	SINGER_ALREADY_EXISTS = 1201 // 歌手已存在
	SINGER_CREATE_FAILED  = 1202 // 歌手创建失败
	SINGER_UPDATE_FAILED  = 1203 // 歌手更新失败
	SINGER_DELETE_FAILED  = 1204 // 歌手删除失败
	SINGER_GET_FAILED     = 1205 // 歌手获取失败
	SINGER_LIST_FAILED    = 1206 // 歌手列表获取失败
	SINGER_COUNT_FAILED   = 1207 // 歌手数量获取失败

	// ========== 歌曲相关错误 (1300-1399) ==========
	SONG_NOT_FOUND      = 1300 // 歌曲不存在
	SONG_ALREADY_EXISTS = 1301 // 歌曲已存在
	SONG_CREATE_FAILED  = 1302 // 歌曲创建失败
	SONG_UPDATE_FAILED  = 1303 // 歌曲更新失败
	SONG_DELETE_FAILED  = 1304 // 歌曲删除失败
	SONG_GET_FAILED     = 1305 // 歌曲获取失败
	SONG_LIST_FAILED    = 1306 // 歌曲列表获取失败
	SONG_COUNT_FAILED   = 1307 // 歌曲数量获取失败

	// ========== 收藏相关错误 (1400-1499) ==========
	COLLECTION_ALREADY_EXISTS = 1400 // 已收藏
	COLLECTION_NOT_FOUND      = 1401 // 未收藏
	COLLECTION_FAILED         = 1402 // 收藏失败

	// ========== 歌单相关错误 (1500-1599) ==========
	SONGLIST_NOT_FOUND      = 1500 // 歌单不存在
	SONGLIST_ALREADY_EXISTS = 1501 // 歌单已存在
	SONGLIST_CREATE_FAILED  = 1502 // 歌单创建失败
	SONGLIST_UPDATE_FAILED  = 1503 // 歌单更新失败
	SONGLIST_DELETE_FAILED  = 1504 // 歌单删除失败
	SONGSLIST_GET_FAILED    = 1505 // 歌单获取失败
	SONGLIST_LIST_FAILED    = 1506 // 歌单列表获取失败
	SONGLIST_COUNT_FAILED   = 1507 // 歌单数量获取失败

	// ========== 评论相关错误 (1600-1699) ==========
	COMMENT_NOT_FOUND     = 1600 // 评论不存在
	COMMENT_CONTENT_EMPTY = 1601 // 评论内容为空
	COMMENT_FORBIDDEN     = 1602 // 无权操作该评论
	COMMENT_TARGET_ERROR  = 1603 // 评论目标不存在(歌曲或歌单不存在)

	// ========== 点赞/支持相关错误 (1700-1799) ==========
	SUPPORT_REPEAT    = 1700 // 重复点赞
	SUPPORT_NOT_FOUND = 1701 // 未点赞
	SUPPORT_FAILED    = 1702 // 点赞失败

	// ========== 认证相关错误 (1800-1899) ==========
	AUTH_TOKEN_INVALID           = 1800 // 认证令牌无效
	AUTH_TOKEN_EXPIRED           = 1801 // 认证令牌已过期
	AUTH_TOKEN_MISSING           = 1802 // 认证令牌缺失
	AUTH_LOGIN_FAILED            = 1803 // 登录失败
	AUTH_PASSWORD_INCORRECT      = 1804 // 密码错误
	AUTH_ACCOUNT_NOT_EXIST       = 1805 // 账户不存在
	AUTH_ACCOUNT_DISABLED        = 1806 // 账户已禁用 (***新增***)
	AUTH_REGISTER_FAILED         = 1810 // 注册失败
	AUTH_EMAIL_EXISTS            = 1811 // 邮箱已存在
	AUTH_USERNAME_EXISTS         = 1812 // 用户名已存在
	AUTH_PASSWORD_ENCRYPT_FAILED = 1813 // 密码加密失败
	AUTH_TOKEN_GENERATE_FAILED   = 1814 // 令牌生成失败AUTH_REFRESH_TOKEN_INVALID   = 1815 // 刷新令牌无效   <-- 新增
	AUTH_REFRESH_TOKEN_INVALID   = 1815 // 刷新令牌无效
	AUTH_REFRESH_TOKEN_EXPIRED   = 1816 // 刷新令牌已过期
	AUTH_PERMISSION_DENIED       = 1817 // 权限不足

	// ========== 数据库相关错误 (1900-1999) ==========
	DB_QUERY_FAILED  = 1901 // 数据库查询失败
	DB_INSERT_FAILED = 1902 // 数据库插入失败
	DB_UPDATE_FAILED = 1903 // 数据库更新失败

	// ========== 文件/资源相关错误 (2000-2099) ========
	FILE_UPLOAD_FAILED    = 2001 // 文件上传失败
	FILE_SAVE_FAILED      = 2002 // 文件保存失败
	FILE_TOO_LARGE        = 2003 // 文件过大
	FILE_TYPE_NOT_SUPPORT = 2004 // 文件类型不支持

	// ========== 关注/社交相关错误 (2100-2199) ==========
	FOLLOW_ALREADY_EXISTS   = 2100 // 已关注
	FOLLOW_NOT_FOUND        = 2101 // 未关注
	FOLLOW_SELF_FORBIDDEN   = 2102 // 不能关注自己
	FOLLOW_TARGET_NOT_FOUND = 2103 // 关注的目标不存在

	// ========== 历史记录/Kafka 相关 (2200-2299) ==========
	HISTORY_ADD_FAILED = 2200 // 添加历史记录失败
	KAFKA_SEND_FAILED  = 2201 // 消息投递失败
	KAFKA_INIT_FAILED  = 2202 // Kafka初始化失败

)

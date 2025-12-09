package coder

// ErrorMessage 错误码对应的错误消息映射
var ErrorMessage = map[int]string{
	SUCCESS: "成功",

	// ========== 通用错误 (1000-1099) ==========
	JSON_BIND_ERROR:    "JSON绑定错误",
	INVALID_PARAMETER:  "参数无效",
	RESOURCE_NOT_FOUND: "资源未找到",
	SERVER_PANIC:       "服务器内部错误",

	// ========== 用户相关错误 (1100-1199) ==========
	USER_NOT_FOUND: "用户不存在",

	// ========== 歌手相关错误 (1200-1299) ==========
	SINGER_NOT_FOUND:      "歌手不存在",
	SINGER_ALREADY_EXISTS: "歌手已存在",
	SINGER_CREATE_FAILED:  "歌手创建失败",
	SINGER_UPDATE_FAILED:  "歌手更新失败",
	SINGER_DELETE_FAILED:  "歌手删除失败",
	SINGER_GET_FAILED:     "歌手获取失败",
	SINGER_LIST_FAILED:    "歌手列表获取失败",
	SINGER_COUNT_FAILED:   "歌手数量获取失败",

	// ========== 歌曲相关错误 (1300-1399) ==========
	SONG_NOT_FOUND:      "歌曲不存在",
	SONG_ALREADY_EXISTS: "歌曲已存在",
	SONG_CREATE_FAILED:  "歌曲创建失败",
	SONG_UPDATE_FAILED:  "歌曲更新失败",
	SONG_DELETE_FAILED:  "歌曲删除失败",
	SONG_GET_FAILED:     "歌曲获取失败",
	SONG_LIST_FAILED:    "歌曲列表获取失败",
	SONG_COUNT_FAILED:   "歌曲数量获取失败",

	// ========= 收藏相关错误 (1400-1499)===========
	COLLECTION_ALREADY_EXISTS: "已收藏",
	COLLECTION_NOT_FOUND:      "未收藏或资源不存在",
	COLLECTION_FAILED:         "操作失败",

	// ========== 歌单相关错误 (1500-1599) ==========
	SONGLIST_NOT_FOUND:      "歌单不存在",
	SONGLIST_ALREADY_EXISTS: "歌单已存在",
	SONGLIST_CREATE_FAILED:  "歌单创建失败",
	SONGLIST_UPDATE_FAILED:  "歌单更新失败",
	SONGLIST_DELETE_FAILED:  "歌单删除失败",
	SONGSLIST_GET_FAILED:    "歌单获取失败",
	SONGLIST_LIST_FAILED:    "歌单列表获取失败",
	SONGLIST_COUNT_FAILED:   "歌单数量获取失败",

	// ========== 评论相关错误 ==========
	COMMENT_NOT_FOUND:     "评论不存在或已被删除",
	COMMENT_CONTENT_EMPTY: "评论内容不能为空",
	COMMENT_FORBIDDEN:     "无权删除该评论",
	COMMENT_TARGET_ERROR:  "评论的目标资源不存在",

	// ========== 点赞/支持相关错误 ==========
	SUPPORT_REPEAT:    "已经点赞过了",
	SUPPORT_NOT_FOUND: "尚未点赞",
	SUPPORT_FAILED:    "操作失败",

	// ========== 关注相关错误 ==========
	FOLLOW_ALREADY_EXISTS:   "您已关注该用户/歌手",
	FOLLOW_NOT_FOUND:        "您尚未关注",
	FOLLOW_SELF_FORBIDDEN:   "不能关注自己",
	FOLLOW_TARGET_NOT_FOUND: "关注的对象不存在",

	// ========== 认证相关错误 (1800-1899) ==========
	AUTH_TOKEN_INVALID:           "认证令牌无效",
	AUTH_TOKEN_EXPIRED:           "认证令牌已过期",
	AUTH_TOKEN_MISSING:           "认证令牌缺失",
	AUTH_LOGIN_FAILED:            "登录失败",
	AUTH_PASSWORD_INCORRECT:      "密码错误",
	AUTH_ACCOUNT_NOT_EXIST:       "账户不存在",
	AUTH_ACCOUNT_DISABLED:        "账户已禁用", // (***新增***)
	AUTH_REGISTER_FAILED:         "注册失败",
	AUTH_EMAIL_EXISTS:            "邮箱已存在",
	AUTH_USERNAME_EXISTS:         "用户名已存在",
	AUTH_PASSWORD_ENCRYPT_FAILED: "密码加密失败",
	AUTH_TOKEN_GENERATE_FAILED:   "令牌生成失败",
	AUTH_REFRESH_TOKEN_INVALID:   "刷新令牌无效",
	AUTH_REFRESH_TOKEN_EXPIRED:   "刷新令牌已过期",
	AUTH_PERMISSION_DENIED:       "权限不足",

	// ========== 数据库相关错误 (1900-1999) ==========
	DB_QUERY_FAILED:  "数据库查询失败",
	DB_INSERT_FAILED: "数据库插入失败",
	DB_UPDATE_FAILED: "数据库更新失败",

	// ========== 文件/资源相关错误 (2000-2099)========
	FILE_UPLOAD_FAILED:    "文件上传失败",
	FILE_SAVE_FAILED:      "文件保存至服务器失败",
	FILE_TOO_LARGE:        "文件大小超出限制",
	FILE_TYPE_NOT_SUPPORT: "不支持该文件类型",

	// ========= 历史记录/kafka =============
	HISTORY_ADD_FAILED: "历史记录上报失败",
	KAFKA_SEND_FAILED:  "系统繁忙，消息投递失败",
	KAFKA_INIT_FAILED:  "消息队列服务异常",
}

// GetErrorMessage 根据错误码获取错误消息
func GetErrorMessage(code int) string {
	if msg, exists := ErrorMessage[code]; exists {
		return msg
	}
	return "未知错误"
}

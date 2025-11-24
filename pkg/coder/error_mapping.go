package coder

// ErrorMessage 错误码对应的错误消息映射
var ErrorMessage = map[int]string{
	SUCCESS: "成功",

	// ========== 通用错误 (1000-1099) ==========
	JSON_BIND_ERROR:    "JSON绑定错误",
	INVALID_PARAMETER:  "参数无效",
	RESOURCE_NOT_FOUND: "资源未找到",

	// ========== 用户相关错误 (1100-1199) ==========
	USER_NOT_FOUND: "用户不存在",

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

	// ========== 授权相关错误 (2300-2399) ==========
	CASBIN_ROLE_ASSIGN_FAILED:  "角色分配失败",
	CASBIN_POLICY_CHECK_FAILED: "权限检查失败",
}

// GetErrorMessage 根据错误码获取错误消息
func GetErrorMessage(code int) string {
	if msg, exists := ErrorMessage[code]; exists {
		return msg
	}
	return "未知错误"
}

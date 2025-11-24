package coder

// 错误码定义
const (
	// ========== 通用错误 (1000-1099) ==========
	SUCCESS            = 0    // 成功
	JSON_BIND_ERROR    = 1000 // JSON绑定错误
	INVALID_PARAMETER  = 1001 // 参数无效
	RESOURCE_NOT_FOUND = 1008 // 资源未找到

	// ========== 用户相关错误 (1100-1199) ==========
	USER_NOT_FOUND = 1100 // 用户不存在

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

	// ========== 授权相关错误 (2300-2399) ==========
	CASBIN_ROLE_ASSIGN_FAILED  = 2300 // 角色分配失败
	CASBIN_POLICY_CHECK_FAILED = 2301 // 权限检查失败

)

package constant

// 用户状态
const (
	UserStatusActive   = 1 // 正常
	UserStatusDisabled = 0 // 禁用
)

// 角色类型
const (
	RoleAdmin = "admin" // 管理员
	RoleUser  = "user"  // 普通用户
)

// HTTP 状态码
const (
	CodeSuccess = 200
	CodeError   = 500
)

// 错误消息
const (
	ErrUserNotFound     = "用户不存在"
	ErrUserExists       = "用户已存在"
	ErrInvalidPassword  = "密码错误"
	ErrUserDisabled     = "用户已被禁用"
	ErrUnauthorized     = "未授权"
	ErrInvalidToken     = "无效的令牌"
	ErrTokenExpired     = "令牌已过期"
	ErrPermissionDenied = "权限不足"
)

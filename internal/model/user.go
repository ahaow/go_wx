package model

import "time"

// User 对应数据库 users 表。
// db tag 给 sqlx 用，json tag 给接口返回用。
type User struct {
	// 数据库自增 ID，服务内部使用
	ID uint64 `db:"id" json:"id"`

	// 对外用户编号，后面加好友、聊天时建议优先使用它
	UserNo string `db:"user_no" json:"user_no"`

	// 登录手机号
	Phone string `db:"phone" json:"phone"`

	// 密码哈希值，只用于服务端校验，接口返回时隐藏
	PasswordHash string `db:"password_hash" json:"-"`

	// 用户昵称
	Nickname string `db:"nickname" json:"nickname"`

	// 用户头像 URL
	AvatarURL string `db:"avatar_url" json:"avatar_url"`

	// 用户状态：1 正常，2 禁用
	Status int `db:"status" json:"status"`

	// 创建时间
	CreatedAt time.Time `db:"created_at" json:"created_at"`

	// 更新时间
	UpdatedAt time.Time `db:"updated_at" json:"updated_at"`
}

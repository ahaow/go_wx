package model

import "time"

// 好友申请状态
const (
	FriendRequestPending  = 1 // 待处理
	FriendRequestAccepted = 2 // 已同意
	FriendRequestRejected = 3 // 已拒绝
)

// FriendRequest 对应 friend_requests 表。
type FriendRequest struct {
	ID         uint64    `db:"id" json:"id"`
	FromUserID uint64    `db:"from_user_id" json:"from_user_id"`
	ToUserID   uint64    `db:"to_user_id" json:"to_user_id"`
	Message    string    `db:"message" json:"message"`
	Status     int       `db:"status" json:"status"`
	CreatedAt  time.Time `db:"created_at" json:"created_at"`
	UpdatedAt  time.Time `db:"updated_at" json:"updated_at"`
}

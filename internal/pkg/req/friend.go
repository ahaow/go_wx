package req

// CreateFriendRequest 是发起好友申请的请求体。
type CreateFriendRequest struct {
	ToUserID uint64 `json:"to_user_id" binding:"required"`
	Message  string `json:"message" binding:"max=255"`
}

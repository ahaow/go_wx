package response

import "go_wx/internal/model"

// FriendRequestResponse 返回好友申请信息。
type FriendRequestResponse struct {
	ID             uint64 `db:"id" json:"id"`
	FromUserID     uint64 `db:"from_user_id" json:"from_user_id"`
	FromUserName   string `db:"from_user_name" json:"from_user_name"`
	FromUserAvatar string `db:"from_user_avatar" json:"from_user_avatar"`
	ToUserID       uint64 `db:"to_user_id" json:"to_user_id"`
	ToUserName     string `db:"to_user_name" json:"to_user_name"`
	Message        string `db:"message" json:"message"`
	Status         int    `db:"status" json:"status"`
}

// FriendItemResponse 返回好友列表单项。
// 这里直接带上好友基础信息，Flutter 展示列表会方便很多。
type FriendItemResponse struct {
	UserID    uint64 `db:"user_id" json:"user_id"`
	UserNo    string `db:"user_no" json:"user_no"`
	Phone     string `db:"phone" json:"phone"`
	Nickname  string `db:"nickname" json:"nickname"`
	AvatarURL string `db:"avatar_url" json:"avatar_url"`
	Remark    string `db:"remark" json:"remark"`
}

func ToFriendRequestResponse(item *model.FriendRequest) *FriendRequestResponse {
	return &FriendRequestResponse{
		ID:         item.ID,
		FromUserID: item.FromUserID,
		ToUserID:   item.ToUserID,
		Message:    item.Message,
		Status:     item.Status,
	}
}

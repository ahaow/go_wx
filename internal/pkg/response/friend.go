package response

import "go_wx/internal/model"

// FriendRequestResponse 返回好友申请信息。
type FriendRequestResponse struct {
	ID         uint64 `json:"id"`
	FromUserID uint64 `json:"from_user_id"`
	ToUserID   uint64 `json:"to_user_id"`
	Message    string `json:"message"`
	Status     int    `json:"status"`
}

// FriendItemResponse 返回好友列表单项。
// 这里直接带上好友基础信息，Flutter 展示列表会方便很多。
type FriendItemResponse struct {
	UserID    uint64 `json:"user_id"`
	UserNo    string `json:"user_no"`
	Phone     string `json:"phone"`
	Nickname  string `json:"nickname"`
	AvatarURL string `json:"avatar_url"`
	Remark    string `json:"remark"`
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

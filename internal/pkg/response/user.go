package response

import "go_wx/internal/model"

// UserResponse 是返回给前端的用户信息。
// 注意不要返回 PasswordHash。
type UserResponse struct {
	ID        uint64 `json:"id"`
	UserNo    string `json:"user_no"`
	Phone     string `json:"phone"`
	Nickname  string `json:"nickname"`
	AvatarURL string `json:"avatar_url"`
	Status    int    `json:"status"`
}

// ToUserResponse 把数据库模型转换成接口响应结构。
func ToUserResponse(user *model.User) *UserResponse {
	return &UserResponse{
		ID:        user.ID,
		UserNo:    user.UserNo,
		Phone:     user.Phone,
		Nickname:  user.Nickname,
		AvatarURL: user.AvatarURL,
		Status:    user.Status,
	}
}

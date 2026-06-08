package service

import (
	"context"
	"fmt"
	"go_wx/internal/model"
	"go_wx/internal/pkg/response"
	"go_wx/internal/repository"
)

// CreateFriendRequestInput 是发起好友申请的业务入参。
// handler 会把 HTTP 请求体和当前登录用户 ID 转成这个结构。
type CreateFriendRequestInput struct {
	FromUserID uint64
	ToUserID   uint64
	Message    string
}

// FriendService 定义好友业务能力。
// service 层负责业务规则，比如不能加自己、不能重复申请、只能处理发给自己的申请。
type FriendService interface {
	CreateRequest(ctx context.Context, input CreateFriendRequestInput) (*response.FriendRequestResponse, error)
	ListReceivedRequests(ctx context.Context, userID uint64) ([]response.FriendRequestResponse, error)
	AcceptRequest(ctx context.Context, userID, requestID uint64) error
	RejectRequest(ctx context.Context, userID, requestID uint64) error
	ListFriends(ctx context.Context, userID uint64) ([]response.FriendItemResponse, error)
}

type friendService struct {
	// friendRepo 操作 friend_requests/friends 表。
	friendRepo repository.FriendRepository

	// userRepo 用来确认目标用户是否存在。
	userRepo repository.UserRepository
}

// NewFriendService 创建好友服务。
func NewFriendService(friendRepo repository.FriendRepository, userRepo repository.UserRepository) FriendService {
	return &friendService{
		friendRepo: friendRepo,
		userRepo:   userRepo,
	}
}

// CreateRequest 发起好友申请。
func (s *friendService) CreateRequest(ctx context.Context, input CreateFriendRequestInput) (*response.FriendRequestResponse, error) {
	// 不能添加自己为好友。
	if input.FromUserID == input.ToUserID {
		return nil, fmt.Errorf("friend request: %w", ErrForbidden)
	}

	// 先确认目标用户存在，否则不能发起申请。
	fromUser, err := s.userRepo.FindByID(ctx, input.FromUserID)
	if err != nil {
		return nil, err
	}
	if fromUser == nil {
		return nil, fmt.Errorf("user: %w", ErrNotFound)
	}

	toUser, err := s.userRepo.FindByID(ctx, input.ToUserID)
	if err != nil {
		return nil, err
	}
	if toUser == nil {
		return nil, fmt.Errorf("user: %w", ErrNotFound)
	}

	// 已经是好友时，不允许再发起申请。
	isFriend, err := s.friendRepo.IsFriend(ctx, input.FromUserID, input.ToUserID)
	if err != nil {
		return nil, err
	}
	if isFriend {
		return nil, fmt.Errorf("friend: %w", ErrConflict)
	}

	// 已经有待处理申请时，不允许重复发送。
	// 注意这里只查 From -> To 方向；如果后面要支持“对方也申请了我，直接同意”，可以再查反方向。
	existing, err := s.friendRepo.FindPendingRequest(ctx, input.FromUserID, input.ToUserID)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, fmt.Errorf("friend request: %w", ErrConflict)
	}

	// 组装数据库模型，状态默认是待处理。
	item := &model.FriendRequest{
		FromUserID: input.FromUserID,
		ToUserID:   input.ToUserID,
		Message:    input.Message,
		Status:     model.FriendRequestPending,
	}

	if err := s.friendRepo.CreateRequest(ctx, item); err != nil {
		return nil, err
	}

	return &response.FriendRequestResponse{
		ID:             item.ID,
		FromUserID:     item.FromUserID,
		FromUserName:   fromUser.Nickname,
		FromUserAvatar: fromUser.AvatarURL,
		ToUserID:       item.ToUserID,
		ToUserName:     toUser.Nickname,
		Message:        item.Message,
		Status:         item.Status,
	}, nil

}

// ListReceivedRequests 查询我收到的好友申请。
func (s *friendService) ListReceivedRequests(ctx context.Context, userID uint64) ([]response.FriendRequestResponse, error) {
	return s.friendRepo.ListReceivedRequests(ctx, userID)
}

// AcceptRequest 同意好友申请。
func (s *friendService) AcceptRequest(ctx context.Context, userID, requestID uint64) error {
	// 先查申请详情，才能确认这条申请是不是发给当前用户的。
	item, err := s.friendRepo.FindRequestByID(ctx, requestID)
	if err != nil {
		return err
	}
	if item == nil {
		return fmt.Errorf("friend request: %w", ErrNotFound)
	}

	// 只有申请接收人能同意这条申请。
	if item.ToUserID != userID {
		return ErrForbidden
	}

	// 只有待处理申请可以被同意，已经同意/拒绝的不能重复处理。
	if item.Status != model.FriendRequestPending {
		return ErrConflict
	}

	// 真正的“改状态 + 写好友关系”放到 repository 事务里完成。
	return s.friendRepo.AcceptRequest(ctx, item)
}

// RejectRequest 拒绝好友申请。
func (s *friendService) RejectRequest(ctx context.Context, userID, requestID uint64) error {
	// 拒绝前也要先查申请，确认存在且属于当前用户。
	item, err := s.friendRepo.FindRequestByID(ctx, requestID)
	if err != nil {
		return err
	}
	if item == nil {
		return fmt.Errorf("friend request: %w", ErrNotFound)
	}
	if item.ToUserID != userID {
		return ErrForbidden
	}

	// 只有待处理申请可以被拒绝。
	if item.Status != model.FriendRequestPending {
		return ErrConflict
	}
	return s.friendRepo.RejectRequest(ctx, requestID)
}

// ListFriends 查询好友列表。
func (s *friendService) ListFriends(ctx context.Context, userID uint64) ([]response.FriendItemResponse, error) {
	// 当前没有额外业务规则，直接交给 repository 查询好友资料。
	return s.friendRepo.ListFriends(ctx, userID)
}

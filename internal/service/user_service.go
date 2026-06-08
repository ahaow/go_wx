package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"go_wx/config"
	"go_wx/internal/model"
	"go_wx/internal/pkg/jwtutil"
	"go_wx/internal/pkg/pwd"
	"go_wx/internal/pkg/response"
	"go_wx/internal/repository"
)

// CreateUserInput 是 service 层的注册入参。
// handler 的 req 不直接传进来，避免 HTTP 请求结构污染业务层。
type CreateUserInput struct {
	Phone    string
	Password string
	Nickname string
}

// LoginInput 是登录入参。
type LoginInput struct {
	Phone    string
	Password string
}

// UserService 定义用户业务能力。
// handler 层只依赖这个接口，不直接依赖具体实现。
type UserService interface {
	Register(ctx context.Context, input CreateUserInput) (*response.UserResponse, error)
	Login(ctx context.Context, input LoginInput) (string, error)
	GetByID(ctx context.Context, id uint64) (*response.UserResponse, error)
	GetByPhone(ctx context.Context, phone string) (*response.UserResponse, error)
}

type userService struct {
	userRepo repository.UserRepository
	jwtCfg   config.JwtConfig
}

// NewUserService 创建用户服务实例。
func NewUserService(userRepo repository.UserRepository, jwtCfg config.JwtConfig) UserService {
	return &userService{
		userRepo: userRepo,
		jwtCfg:   jwtCfg,
	}
}

// Register 注册用户。
// 流程：检查手机号是否存在 -> 加密密码 -> 创建用户 -> 返回安全的用户信息。
func (s *userService) Register(ctx context.Context, input CreateUserInput) (*response.UserResponse, error) {
	existing, err := s.userRepo.FindByPhone(ctx, input.Phone)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, fmt.Errorf("user: %w", ErrConflict)
	}
	passwordHash, err := pwd.GenerateFromPassword(input.Password)
	if err != nil {
		return nil, err
	}

	user := &model.User{
		UserNo:       newUserNo(),
		Phone:        input.Phone,
		PasswordHash: passwordHash,
		Nickname:     input.Nickname,
		AvatarURL:    "",
		Status:       1,
	}
	if user.Nickname == "" {
		user.Nickname = input.Phone
	}

	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, err
	}

	return response.ToUserResponse(user), nil
}

func (s *userService) Login(ctx context.Context, input LoginInput) (string, error) {
	user, err := s.userRepo.FindByPhone(ctx, input.Phone)
	if err != nil {
		return "", err
	}
	if user == nil {
		return "", ErrInvalidLogin
	}

	if user.Status != 1 {
		return "", ErrForbidden
	}

	if !pwd.CompareHashAndPassword(user.PasswordHash, input.Password) {
		return "", ErrInvalidLogin
	}

	token, err := jwtutil.GenerateToken(s.jwtCfg, user.ID, user.UserNo, user.Phone)
	if err != nil {
		return "", err
	}

	return token, nil

}

// GetByID 获取用户信息。
// 后面做好友资料页、聊天用户信息时会用到。
func (s *userService) GetByID(ctx context.Context, id uint64) (*response.UserResponse, error) {
	user, err := s.userRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, fmt.Errorf("user: %w", ErrNotFound)
	}

	return response.ToUserResponse(user), nil
}

// GetByPhone 根据手机号获取用户信息。
// 后面做“输入手机号搜索用户并添加好友”时会用到。
func (s *userService) GetByPhone(ctx context.Context, phone string) (*response.UserResponse, error) {
	user, err := s.userRepo.FindByPhone(ctx, phone)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, fmt.Errorf("user: %w", ErrNotFound)
	}

	return response.ToUserResponse(user), nil
}

// newUserNo 生成对外用户编号。
// 第一版用随机字符串即可，后面可以换成微信号规则。
func newUserNo() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

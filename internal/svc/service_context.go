package svc

import (
	"go_wx/config"
	"go_wx/internal/repository"
	"go_wx/internal/service"

	"github.com/jmoiron/sqlx"
)

// ServiceContext 集中管理项目依赖。
// 新增模块时，在这里完成 repo -> service 的接线。
type ServiceContext struct {
	Config        *config.Config
	db            *sqlx.DB
	UserService   service.UserService
	FriendService service.FriendService
}

// NewServiceContext 根据配置和基础设施创建依赖容器。
func NewServiceContext(cfg *config.Config, db *sqlx.DB) *ServiceContext {
	userRepo := repository.NewUserRepository(db)
	userService := service.NewUserService(userRepo, cfg.Jwt)

	friendRepo := repository.NewFriendRepository(db)
	friendService := service.NewFriendService(friendRepo, userRepo)

	return &ServiceContext{
		Config:        cfg,
		db:            db,
		UserService:   userService,
		FriendService: friendService,
	}
}

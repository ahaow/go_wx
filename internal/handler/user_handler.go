package handler

import (
	"errors"
	"net/http"

	"go_wx/internal/pkg/req"
	"go_wx/internal/pkg/response"
	"go_wx/internal/service"

	"github.com/gin-gonic/gin"
)

// UserHandler 只处理 HTTP 层逻辑：
// 参数绑定、参数校验、调用 service、返回统一 JSON。
type UserHandler struct {
	userService service.UserService
}

// NewUserHandler 创建用户 handler，注入 userService。
func NewUserHandler(userService service.UserService) *UserHandler {
	return &UserHandler{userService: userService}
}

// RegisterRoutes 注册用户相关路由。
// 保持 go_book 的写法：每个 handler 自己管理自己的路由。
func (h *UserHandler) RegisterRoutes(group *gin.RouterGroup, auth gin.HandlerFunc) {
	authGroup := group.Group("/auth")
	authGroup.POST("/register", h.Register)
	authGroup.POST("/login", h.Login)

	users := group.Group("/users")
	users.GET("/info", auth, h.GetInfo)
	users.GET("/phone/:phone", h.GetByPhone)
	users.GET("/:id", h.GetByID)
}

// Register 处理 POST /api/v1/auth/register。
func (h *UserHandler) Register(c *gin.Context) {
	var r req.CreateUserRequest

	if err := c.ShouldBindJSON(&r); err != nil {
		response.Error(c, http.StatusBadRequest, response.CodeBadRequest, "参数错误: "+err.Error())
		return
	}

	user, err := h.userService.Register(c.Request.Context(), service.CreateUserInput{
		Phone:    r.Phone,
		Password: r.Password,
		Nickname: r.Nickname,
	})

	if errors.Is(err, service.ErrConflict) {
		response.Error(c, http.StatusBadRequest, response.CodeBadRequest, "手机号已注册")
		return
	}
	if err != nil {
		response.Error(c, http.StatusBadRequest, response.CodeBadRequest, "注册失败")
		return
	}

	response.Created(c, user)
}

// Login 处理 POST /api/v1/auth/login。
func (h *UserHandler) Login(c *gin.Context) {
	var r req.LoginRequest

	if err := c.ShouldBindJSON(&r); err != nil {
		response.Error(c, http.StatusBadRequest, response.CodeBadRequest, "参数错误: "+err.Error())
		return
	}

	token, err := h.userService.Login(c.Request.Context(), service.LoginInput{
		Phone:    r.Phone,
		Password: r.Password,
	})

	if errors.Is(err, service.ErrInvalidLogin) {
		response.Error(c, http.StatusBadRequest, response.CodeBadRequest, "手机号或密码错误")
		return
	}
	if errors.Is(err, service.ErrForbidden) {
		response.Error(c, http.StatusForbidden, response.CodeForbidden, "账号已被禁用")
		return
	}
	if err != nil {
		response.Error(c, http.StatusBadRequest, response.CodeBadRequest, "登录失败")
		return
	}

	response.Success(c, gin.H{
		"token": token,
	})
}

// GetInfo 处理 GET /api/v1/users/info。
// 根据 JWT token 里的 user_id 查询当前登录用户信息，不需要前端再传用户 ID。
func (h *UserHandler) GetInfo(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}

	user, err := h.userService.GetByID(c.Request.Context(), userID)
	if errors.Is(err, service.ErrNotFound) {
		response.Error(c, http.StatusBadRequest, response.CodeBadRequest, "用户不存在")
		return
	}
	if err != nil {
		response.Error(c, http.StatusBadRequest, response.CodeBadRequest, "查询用户失败")
		return
	}

	response.Success(c, user)
}

// GetByPhone 处理 GET /api/v1/users/phone/:phone。
// 根据手机号查询用户信息，常用于搜索用户后发起好友申请。
func (h *UserHandler) GetByPhone(c *gin.Context) {
	phone := c.Param("phone")
	if phone == "" {
		response.Error(c, http.StatusBadRequest, response.CodeBadRequest, "手机号不能为空")
		return
	}

	user, err := h.userService.GetByPhone(c.Request.Context(), phone)
	if errors.Is(err, service.ErrNotFound) {
		response.Error(c, http.StatusBadRequest, response.CodeBadRequest, "用户不存在")
		return
	}
	if err != nil {
		response.Error(c, http.StatusBadRequest, response.CodeBadRequest, "查询用户失败")
		return
	}

	response.Success(c, user)
}

// GetByID 处理 GET /api/v1/users/:id。
// 第一版可选，但后面好友/聊天一定会需要用户详情。
func (h *UserHandler) GetByID(c *gin.Context) {
	id, err := parseUintParam(c, "id")
	if err != nil {
		response.Error(c, http.StatusBadRequest, response.CodeBadRequest, "用户ID不正确")
		return
	}

	user, err := h.userService.GetByID(c.Request.Context(), id)
	if errors.Is(err, service.ErrNotFound) {
		response.Error(c, http.StatusBadRequest, response.CodeBadRequest, "用户不存在")
		return
	}
	if err != nil {
		response.Error(c, http.StatusBadRequest, response.CodeBadRequest, "查询用户失败")
		return
	}

	response.Success(c, user)
}

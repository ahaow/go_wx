package handler

import (
	"errors"
	"net/http"

	"go_wx/internal/pkg/req"
	"go_wx/internal/pkg/response"
	"go_wx/internal/service"

	"github.com/gin-gonic/gin"
)

// FriendHandler 处理好友相关 HTTP 请求。
type FriendHandler struct {
	friendService service.FriendService
}

// NewFriendHandler 创建好友 handler。
func NewFriendHandler(friendService service.FriendService) *FriendHandler {
	return &FriendHandler{friendService: friendService}
}

// RegisterRoutes 注册好友相关路由。
// 这些接口都需要登录，所以传入 auth 中间件。
func (h *FriendHandler) RegisterRoutes(group *gin.RouterGroup, auth gin.HandlerFunc) {
	// 好友申请相关接口：
	// POST 发申请，GET 看收到的申请，accept/reject 处理申请。
	friendRequests := group.Group("/friend-requests", auth)
	{
		friendRequests.POST("", h.CreateRequest)
		friendRequests.GET("", h.ListReceivedRequests)
		friendRequests.POST("/:id/accept", h.AcceptRequest)
		friendRequests.POST("/:id/reject", h.RejectRequest)
	}

	// 好友列表接口：查询当前登录用户的好友。
	friends := group.Group("/friends", auth)
	{
		friends.GET("", h.ListFriends)
	}
}

// CreateRequest 发起好友申请。
func (h *FriendHandler) CreateRequest(c *gin.Context) {
	// currentUserID 从 JWT 中间件写入的 gin.Context 里取当前登录用户 ID。
	userID, ok := currentUserID(c)
	if !ok {
		return
	}

	// 绑定 Flutter 传来的 JSON：to_user_id/message。
	var r req.CreateFriendRequest
	if err := c.ShouldBindJSON(&r); err != nil {
		response.Error(c, http.StatusBadRequest, response.CodeBadRequest, "参数错误: "+err.Error())
		return
	}

	// handler 不直接写业务逻辑，把参数转成 service input 后交给 service。
	result, err := h.friendService.CreateRequest(c.Request.Context(), service.CreateFriendRequestInput{
		FromUserID: userID,
		ToUserID:   r.ToUserID,
		Message:    r.Message,
	})

	if errors.Is(err, service.ErrNotFound) {
		response.Error(c, http.StatusBadRequest, response.CodeBadRequest, "用户不存在")
		return
	}
	if errors.Is(err, service.ErrConflict) {
		response.Error(c, http.StatusBadRequest, response.CodeBadRequest, "已是好友或已有待处理申请")
		return
	}
	if errors.Is(err, service.ErrForbidden) {
		response.Error(c, http.StatusBadRequest, response.CodeBadRequest, "不能添加自己为好友")
		return
	}
	if err != nil {
		response.Error(c, http.StatusBadRequest, response.CodeBadRequest, "发送好友申请失败")
		return
	}

	response.Created(c, result)
}

// ListReceivedRequests 查询我收到的好友申请。
func (h *FriendHandler) ListReceivedRequests(c *gin.Context) {
	// 只查询当前登录用户收到的申请，不能由前端传 user_id，避免越权。
	userID, ok := currentUserID(c)
	if !ok {
		return
	}

	result, err := h.friendService.ListReceivedRequests(c.Request.Context(), userID)
	if err != nil {
		response.Error(c, http.StatusBadRequest, response.CodeBadRequest, "查询好友申请失败")
		return
	}

	response.Success(c, result)
}

// AcceptRequest 同意好友申请。
func (h *FriendHandler) AcceptRequest(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}

	// 路径参数 :id 是 friend_requests 表里的申请 ID。
	requestID, err := parseUintParam(c, "id")
	if err != nil {
		response.Error(c, http.StatusBadRequest, response.CodeBadRequest, "申请ID不正确")
		return
	}

	err = h.friendService.AcceptRequest(c.Request.Context(), userID, requestID)
	if errors.Is(err, service.ErrNotFound) {
		response.Error(c, http.StatusBadRequest, response.CodeBadRequest, "好友申请不存在")
		return
	}
	if errors.Is(err, service.ErrForbidden) {
		response.Error(c, http.StatusForbidden, response.CodeForbidden, "无权处理该申请")
		return
	}
	if errors.Is(err, service.ErrConflict) {
		response.Error(c, http.StatusBadRequest, response.CodeBadRequest, "该申请已处理")
		return
	}
	if err != nil {
		response.Error(c, http.StatusBadRequest, response.CodeBadRequest, "同意好友申请失败")
		return
	}

	response.Success(c, gin.H{})
}

// RejectRequest 拒绝好友申请。
func (h *FriendHandler) RejectRequest(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}

	// 路径参数 :id 是 friend_requests 表里的申请 ID。
	requestID, err := parseUintParam(c, "id")
	if err != nil {
		response.Error(c, http.StatusBadRequest, response.CodeBadRequest, "申请ID不正确")
		return
	}

	err = h.friendService.RejectRequest(c.Request.Context(), userID, requestID)
	if errors.Is(err, service.ErrNotFound) {
		response.Error(c, http.StatusBadRequest, response.CodeBadRequest, "好友申请不存在")
		return
	}
	if errors.Is(err, service.ErrForbidden) {
		response.Error(c, http.StatusForbidden, response.CodeForbidden, "无权处理该申请")
		return
	}
	if errors.Is(err, service.ErrConflict) {
		response.Error(c, http.StatusBadRequest, response.CodeBadRequest, "该申请已处理")
		return
	}
	if err != nil {
		response.Error(c, http.StatusBadRequest, response.CodeBadRequest, "拒绝好友申请失败")
		return
	}

	response.Success(c, gin.H{})
}

// ListFriends 查询好友列表。
func (h *FriendHandler) ListFriends(c *gin.Context) {
	// 好友列表永远查当前登录用户的，不能让前端传任意 user_id。
	userID, ok := currentUserID(c)
	if !ok {
		return
	}

	result, err := h.friendService.ListFriends(c.Request.Context(), userID)
	if err != nil {
		response.Error(c, http.StatusBadRequest, response.CodeBadRequest, "查询好友列表失败")
		return
	}

	response.Success(c, result)
}

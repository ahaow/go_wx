package router

import (
	"go_wx/internal/handler"
	"go_wx/internal/middleware"
	"go_wx/internal/pkg/response"
	"go_wx/internal/svc"
	"net/http"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

// InitRouter 初始化 Gin 引擎和全局中间件。
func InitRouter(svcCtx *svc.ServiceContext) *gin.Engine {
	gin.SetMode("debug")

	r := gin.Default()

	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"}, // 你前端的地址，*表示全部允许
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	r.NoRoute(func(c *gin.Context) {
		response.Error(c, http.StatusNotFound, response.CodeNotFound, "路由不存在")
	})

	r.NoMethod(func(c *gin.Context) {
		response.Error(c, http.StatusNotFound, response.CodeNotFound, "路由不存在")
	})

	api := r.Group("api/v1")
	auth := middleware.JWTAuth(svcCtx.Config.Jwt)

	handler.NewUserHandler(svcCtx.UserService).RegisterRoutes(api, auth)
	handler.NewFriendHandler(svcCtx.FriendService).RegisterRoutes(api, auth)

	return r
}

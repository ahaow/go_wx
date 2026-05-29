package handler

import (
	"go_wx/internal/pkg/response"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func parseUintParam(c *gin.Context, key string) (uint64, error) {
	return strconv.ParseUint(c.Param(key), 10, 64)
}

func queryInt(c *gin.Context, key string, defaultValue int) int {
	value := c.Query(key)
	if value == "" {
		return defaultValue
	}

	n, err := strconv.Atoi(value)
	if err != nil {
		return defaultValue
	}
	return n
}

func currentUserID(c *gin.Context) (uint64, bool) {
	userIDValue, exisit := c.Get("user_id")
	if !exisit {
		response.Error(c, http.StatusUnauthorized, response.CodeUnauthorized, "未登录")
		return 0, false
	}

	userID, ok := userIDValue.(uint64)
	if !ok {
		response.Error(c, http.StatusUnauthorized, response.CodeUnauthorized, "用户信息错误")
		return 0, false
	}
	return userID, true
}

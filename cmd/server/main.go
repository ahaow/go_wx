package main

import (
	"go_wx/config"
	"go_wx/global"
	"go_wx/internal/database"
	"go_wx/internal/logger"
	"go_wx/internal/router"
	"go_wx/internal/svc"
)

func main() {

	// 1. 获取配置信息
	cfg, err := config.InitConfig()
	if err != nil {
		panic(err)
	}
	global.Config = cfg

	// 2. 初始化日志
	log, err := logger.NewLogger("development", "logs", "[myApp]")
	if err != nil {
		panic(err)
	}
	global.Log = log
	defer log.Close()

	// 3. 初始化sqlx
	global.DB = database.InitDB(cfg.Database)
	defer global.DB.Close()
	if err := database.AutoMigrate(global.DB); err != nil {
		panic(err)
	}

	// 4. 初始化依赖容器和路由
	svcCtx := svc.NewServiceContext(cfg, global.DB)
	r := router.InitRouter(svcCtx)

	port := cfg.App.Port
	if port == "" {
		port = ":3000"
	}
	if err := r.Run(port); err != nil {
		panic(err)
	}
}

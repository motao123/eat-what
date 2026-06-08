package main

import (
	"fmt"
	"ninimenu/internal/config"
	"ninimenu/internal/database"
	"ninimenu/internal/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	config.Load()
	if err := config.ValidateStartup(); err != nil {
		panic(fmt.Sprintf("配置校验失败: %v", err))
	}

	if err := database.Init(); err != nil {
		panic(fmt.Sprintf("数据库初始化失败: %v", err))
	}

	r := gin.Default()
	routes.Setup(r)

	fmt.Printf("Eat What 启动成功！访问 http://localhost:%s\n", config.C.Port)
	if err := r.Run(":" + config.C.Port); err != nil {
		panic(fmt.Sprintf("启动失败: %v", err))
	}
}

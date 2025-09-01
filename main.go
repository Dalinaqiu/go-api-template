package main

import (
	"log"
	"net/http"

	"gbin/database"
	"gbin/handlers"

	"github.com/gin-gonic/gin"
)

func main() {
	// 初始化数据库连接
	if err := database.InitDatabase(); err != nil {
		log.Fatal("Failed to initialize database:", err)
	}
	defer database.CloseDatabase()

	router := gin.Default()

	// 健康检查接口
	router.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "pong",
		})
	})

	// 原有的测试接口
	router.GET("/someJSON", func(c *gin.Context) {
		data := map[string]interface{}{
			"lang": "GO语言",
			"tag":  "<br>",
		}

		c.JSON(http.StatusOK, data)
	})

	// 数据库状态检查接口
	router.GET("/db/status", func(c *gin.Context) {
		db := database.GetDB()
		if db == nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"status":  "error",
				"message": "Database connection is nil",
			})
			return
		}

		if err := db.Ping(); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"status":  "error",
				"message": "Database ping failed",
				"error":   err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"message": "Database connection is healthy",
		})
	})

	// 用户相关API路由组
	userRoutes := router.Group("/api/users")
	{
		userRoutes.GET("", handlers.GetUsers)          // 获取所有用户
		userRoutes.GET("/:id", handlers.GetUser)       // 根据ID获取用户
		userRoutes.POST("", handlers.CreateUser)       // 创建用户
		userRoutes.PUT("/:id", handlers.UpdateUser)    // 更新用户
		userRoutes.DELETE("/:id", handlers.DeleteUser) // 删除用户
	}

	log.Println("Server starting on port 8081...")
	router.Run(":8081") // listen and serve on 0.0.0.0:8081
}

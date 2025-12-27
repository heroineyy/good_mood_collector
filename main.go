package main

import (
	"good_mood_collector/handlers"
	"good_mood_collector/models"

	"github.com/gin-gonic/gin"
)

func main() {
	// 初始化数据库
	db, err := models.InitDB()
	if err != nil {
		panic("数据库初始化失败: " + err.Error())
	}

	// 初始化handlers
	handlers.InitHandlers(db)

	// 创建Gin路由
	r := gin.Default()

	// 允许跨域
	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	// 静态文件服务
	r.Static("/static", "./static")
	r.Static("/uploads", "./uploads")
	r.StaticFile("/", "./static/index.html")

	// API路由
	api := r.Group("/api")
	{
		api.POST("/items", handlers.AddHappyItem)           // 添加美好事物
		api.GET("/items", handlers.GetHappyItems)          // 获取所有美好事物
		api.GET("/items/:id", handlers.GetHappyItem)       // 获取单个美好事物
		api.DELETE("/items/:id", handlers.DeleteHappyItem) // 删除美好事物
		api.POST("/items/:id/like", handlers.LikeItem)     // 点赞
		api.GET("/stats", handlers.GetStats)               // 获取统计
		api.GET("/rewards", handlers.GetRewards)            // 获取奖励记录
		api.GET("/categories", handlers.GetCategories)     // 获取分类
		api.POST("/upload", handlers.UploadImage)           // 上传图片
		api.GET("/badges", handlers.GetBadges)              // 获取勋章
		api.GET("/wishes", handlers.GetWishes)              // 获取愿望列表
		api.POST("/wishes", handlers.AddWish)               // 添加愿望
		api.DELETE("/wishes/:id", handlers.DeleteWish)      // 删除愿望
		api.POST("/wishes/:id/complete", handlers.CompleteWish) // 完成愿望
		api.GET("/checkins", handlers.GetCheckIns)          // 获取打卡数据
	}

	// 启动服务器
	r.Run(":8080")
}


package api

import (
	"lingshu-backend/internal/api/handlers"
	apimiddleware "lingshu-backend/internal/api/middleware"
	"lingshu-backend/internal/middleware"
	"lingshu-backend/internal/config"
	"lingshu-backend/internal/services"
	"lingshu-backend/internal/scheduler"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// SetupRoutes 设置所有路由
func SetupRoutes(db *gorm.DB, cfg *config.Config) *gin.Engine {
	r := gin.Default()

	// 添加CORS中间件
	r.Use(apimiddleware.CORS())

	// 初始化服务
	authService := services.NewAuthService(db, cfg.JWTSecret)
	taskService := services.NewTaskService(db)
	
	// 创建邮件配置（这里使用默认配置，实际使用时应该从环境变量或配置文件读取）
	emailConfig := services.EmailConfig{
		SMTPHost:    "smtp.gmail.com",
		SMTPPort:    "587",
		Username:    "your-email@gmail.com",
		Password:    "your-password",
		FromAddress: "your-email@gmail.com",
		FromName:    "LingShu",
	}
	
	// 创建任务执行器
	taskExecutor := services.NewTaskExecutor(db, emailConfig)
	
	// 创建调度器并设置到TaskService中
	taskScheduler := scheduler.New(db, emailConfig)
	taskService.SetScheduler(taskScheduler)

	// 初始化处理器
	authHandler := handlers.NewAuthHandler(authService)
	taskHandler := handlers.NewTaskHandler(taskService, taskExecutor)

	// 公开路由
	public := r.Group("/api")
	{
		public.POST("/auth/register", authHandler.Register)
		public.POST("/auth/login", authHandler.Login)
	}

	// 需要认证的路由
	protected := r.Group("/api")
	protected.Use(middleware.AuthMiddleware(authService))
	{
		// 认证相关路由
		auth := protected.Group("/auth")
		{
			auth.GET("/profile", authHandler.GetProfile)
			auth.PUT("/profile", authHandler.UpdateProfile)
			auth.PUT("/password", authHandler.ChangePassword)
			auth.POST("/refresh", authHandler.RefreshToken)
		}

		// 任务相关路由
		tasks := protected.Group("/tasks")
		{
			tasks.GET("", taskHandler.GetTasks)
			tasks.POST("", taskHandler.CreateTask)
			tasks.GET("/:id", taskHandler.GetTask)
			tasks.PUT("/:id", taskHandler.UpdateTask)
			tasks.DELETE("/:id", taskHandler.DeleteTask)
			tasks.POST("/:id/toggle", taskHandler.ToggleTask)
			tasks.GET("/:id/runs", taskHandler.GetTaskRuns)
			tasks.POST("/:id/run", taskHandler.RunTask)
		}
	}

	return r
}
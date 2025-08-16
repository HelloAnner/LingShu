package main

import (
	"log"
	"lingshu-backend/internal/api"
	"lingshu-backend/internal/config"
	"lingshu-backend/internal/database"
	"lingshu-backend/internal/scheduler"
	"lingshu-backend/internal/services"

	"github.com/gin-gonic/gin"
)

func main() {
	log.Println("Starting LingShu backend server...")
	
	// 加载配置
	log.Println("Loading configuration...")
	cfg := config.Load()
	log.Printf("Configuration loaded: Port=%s, Environment=%s", cfg.Port, cfg.Environment)

	// 初始化数据库
	log.Printf("Initializing database with URL: %s", cfg.DatabaseURL)
	db, err := database.Initialize(cfg.DatabaseURL)
	if err != nil {
		log.Fatal("Failed to initialize database:", err)
	}
	log.Println("Database initialized successfully")

	// 运行数据库迁移
	log.Println("Running database migrations...")
	if err := database.Migrate(db); err != nil {
		log.Fatal("Failed to migrate database:", err)
	}
	log.Println("Database migrations completed successfully")

	// 填充初始数据
	log.Println("Seeding initial data...")
	if err := database.SeedData(db); err != nil {
		log.Fatal("Failed to seed initial data:", err)
	}
	log.Println("Initial data seeding completed successfully")

	// 初始化并启动任务调度器
	log.Println("Initializing task scheduler...")
	emailConfig := services.EmailConfig{
		SMTPHost:    "smtp.gmail.com",
		SMTPPort:    "587",
		Username:    "your-email@gmail.com",
		Password:    "your-app-password",
		FromAddress: "your-email@gmail.com",
		FromName:    "LingShu",
	}
	scheduler := scheduler.New(db, emailConfig)
	log.Println("Starting task scheduler...")
	scheduler.Start()
	defer scheduler.Stop()
	log.Println("Task scheduler started successfully")

	// 设置Gin模式
	if cfg.Environment == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	// 初始化路由
	router := api.SetupRoutes(db, cfg)

	// 启动服务器
	log.Printf("Server starting on port %s", cfg.Port)
	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
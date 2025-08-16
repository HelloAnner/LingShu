package database

import (
	"fmt"
	"log"

	"lingshu-backend/internal/models"

	"gorm.io/gorm"
)

// AutoMigrate 自动迁移数据库表结构
func AutoMigrate(db *gorm.DB) error {
	log.Println("开始数据库迁移...")

	// 迁移所有模型
	err := db.AutoMigrate(
		&models.User{},
		&models.Task{},
		&models.TaskConfiguration{},
		&models.TaskRun{},
		&models.SystemConfig{},
	)

	if err != nil {
		return fmt.Errorf("数据库迁移失败: %w", err)
	}

	log.Println("数据库迁移完成")
	return nil
}

// SeedData 填充初始数据
func SeedData(db *gorm.DB) error {
	log.Println("开始填充初始数据...")

	// 检查是否已有系统配置数据
	var count int64
	db.Model(&models.SystemConfig{}).Count(&count)
	if count > 0 {
		log.Println("系统配置数据已存在，跳过填充")
		return nil
	}

	// 填充默认系统配置
	defaultConfigs := models.GetDefaultConfigs()
	for _, config := range defaultConfigs {
		if err := db.Create(&config).Error; err != nil {
			return fmt.Errorf("填充系统配置失败: %w", err)
		}
	}

	// 创建默认管理员用户（如果不存在）
	var userCount int64
	db.Model(&models.User{}).Where("username = ?", "admin").Count(&userCount)
	if userCount == 0 {
		// 注意：这里的密码哈希是 "admin123" 的bcrypt哈希值
		// 在生产环境中应该使用更安全的默认密码
		adminUser := models.User{
			Username:     "admin",
			PasswordHash: "$2a$10$92IXUNpkjO0rOQ5byMi.Ye4oKoEa3Ro9llC/.og/at2.uheWG/igi", // admin123
			Email:        "admin@lingshu.com",
		}
		if err := db.Create(&adminUser).Error; err != nil {
			return fmt.Errorf("创建默认管理员用户失败: %w", err)
		}
		log.Println("创建默认管理员用户成功 (用户名: admin, 密码: admin123)")
	}

	log.Println("初始数据填充完成")
	return nil
}

// DropAllTables 删除所有表（谨慎使用）
func DropAllTables(db *gorm.DB) error {
	log.Println("警告：正在删除所有数据库表...")

	// 按照外键依赖顺序删除表
	tables := []interface{}{
		&models.TaskRun{},
		&models.TaskConfiguration{},
		&models.Task{},
		&models.User{},
		&models.SystemConfig{},
	}

	for _, table := range tables {
		if err := db.Migrator().DropTable(table); err != nil {
			return fmt.Errorf("删除表失败: %w", err)
		}
	}

	log.Println("所有表删除完成")
	return nil
}

// ResetDatabase 重置数据库（删除所有表并重新创建）
func ResetDatabase(db *gorm.DB) error {
	log.Println("开始重置数据库...")

	// 删除所有表
	if err := DropAllTables(db); err != nil {
		return err
	}

	// 重新迁移
	if err := AutoMigrate(db); err != nil {
		return err
	}

	// 填充初始数据
	if err := SeedData(db); err != nil {
		return err
	}

	log.Println("数据库重置完成")
	return nil
}

// CheckDatabaseConnection 检查数据库连接
func CheckDatabaseConnection(db *gorm.DB) error {
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("获取数据库连接失败: %w", err)
	}

	if err := sqlDB.Ping(); err != nil {
		return fmt.Errorf("数据库连接测试失败: %w", err)
	}

	log.Println("数据库连接正常")
	return nil
}
package database

import (
	"lingshu-backend/internal/models"
	"strings"

	"gorm.io/driver/mysql"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Initialize 初始化数据库连接
func Initialize(databaseURL string) (*gorm.DB, error) {
	var dialector gorm.Dialector
	
	if strings.HasPrefix(databaseURL, "sqlite:") {
		// SQLite数据库
		dbPath := strings.TrimPrefix(databaseURL, "sqlite:")
		dialector = sqlite.Open(dbPath)
	} else {
		// MySQL数据库
		dialector = mysql.Open(databaseURL)
	}
	
	db, err := gorm.Open(dialector, &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return nil, err
	}

	return db, nil
}

// Migrate 运行数据库迁移
func Migrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&models.User{},
		&models.Task{},
		&models.TaskConfiguration{},
		&models.TaskRun{},
		&models.SystemConfig{},
	)
}
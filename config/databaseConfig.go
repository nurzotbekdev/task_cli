package config

import (
	"task_cli/models"

	"github.com/fatih/color"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func DatabaseConfig() {
	var err error

	DB, err = gorm.Open(sqlite.Open("database/task.db"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})

	if err != nil {
		color.Red("Database connection failed: %v", err)
		return
	}

	if err := DB.AutoMigrate(&models.Task{}); err != nil {
		color.Red("Migration failed: %v", err)
		return
	}
}

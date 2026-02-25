package migrations

import (
	"go-echo-timesheet-api/internal/models"

	"gorm.io/gorm"
)

// Run performs auto-migration for all models
func Run(db *gorm.DB) error {
	return db.AutoMigrate(
		&models.User{},
		&models.Employee{},
		&models.Timesheet{},
		&models.LeaveRequest{},
	)
}

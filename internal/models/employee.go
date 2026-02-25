package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Employee represents the employees table
// @Description Employee profile information
type Employee struct {
	ID         uuid.UUID      `gorm:"type:uuid;primaryKey" json:"id"`
	UserID     uuid.UUID      `gorm:"type:uuid;not null;uniqueIndex" json:"user_id"`
	Department string         `gorm:"not null" json:"department"`
	Position   string         `gorm:"not null" json:"position"`
	HireDate   time.Time      `json:"hire_date"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index" json:"-"`

	User       *User        `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Timesheets []Timesheet  `gorm:"foreignKey:EmployeeID" json:"timesheets,omitempty"`
	Leaves     []LeaveRequest `gorm:"foreignKey:EmployeeID" json:"leaves,omitempty"`
}

func (e *Employee) BeforeCreate(tx *gorm.DB) error {
	if e.ID == uuid.Nil {
		e.ID = uuid.New()
	}
	return nil
}

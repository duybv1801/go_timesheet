package repositories

import (
	"go-echo-timesheet-api/internal/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// LeaveRepository defines operations on the leave_requests table
type LeaveRepository interface {
	Create(leave *models.LeaveRequest) error
	FindAll() ([]models.LeaveRequest, error)
	FindByEmployee(employeeID uuid.UUID) ([]models.LeaveRequest, error)
	FindByID(id uuid.UUID) (*models.LeaveRequest, error)
	Update(leave *models.LeaveRequest) error
}

type leaveRepository struct {
	db *gorm.DB
}

// NewLeaveRepository returns a new LeaveRepository
func NewLeaveRepository(db *gorm.DB) LeaveRepository {
	return &leaveRepository{db: db}
}

func (r *leaveRepository) Create(leave *models.LeaveRequest) error {
	return r.db.Create(leave).Error
}

func (r *leaveRepository) FindAll() ([]models.LeaveRequest, error) {
	var leaves []models.LeaveRequest
	err := r.db.Preload("Employee.User").Order("created_at DESC").Find(&leaves).Error
	return leaves, err
}

func (r *leaveRepository) FindByEmployee(employeeID uuid.UUID) ([]models.LeaveRequest, error) {
	var leaves []models.LeaveRequest
	err := r.db.Where("employee_id = ?", employeeID).Order("created_at DESC").Find(&leaves).Error
	return leaves, err
}

func (r *leaveRepository) FindByID(id uuid.UUID) (*models.LeaveRequest, error) {
	var leave models.LeaveRequest
	err := r.db.Where("id = ?", id).First(&leave).Error
	if err != nil {
		return nil, err
	}
	return &leave, nil
}

func (r *leaveRepository) Update(leave *models.LeaveRequest) error {
	return r.db.Save(leave).Error
}

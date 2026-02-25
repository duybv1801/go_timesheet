package repositories

import (
	"go-echo-timesheet-api/internal/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// EmployeeRepository defines operations on the employees table
type EmployeeRepository interface {
	Create(employee *models.Employee) error
	FindAll() ([]models.Employee, error)
	FindByID(id uuid.UUID) (*models.Employee, error)
	FindByUserID(userID uuid.UUID) (*models.Employee, error)
	Update(employee *models.Employee) error
	Delete(id uuid.UUID) error
}

type employeeRepository struct {
	db *gorm.DB
}

// NewEmployeeRepository returns a new EmployeeRepository
func NewEmployeeRepository(db *gorm.DB) EmployeeRepository {
	return &employeeRepository{db: db}
}

func (r *employeeRepository) Create(employee *models.Employee) error {
	return r.db.Create(employee).Error
}

func (r *employeeRepository) FindAll() ([]models.Employee, error) {
	var employees []models.Employee
	err := r.db.Preload("User").Find(&employees).Error
	return employees, err
}

func (r *employeeRepository) FindByID(id uuid.UUID) (*models.Employee, error) {
	var employee models.Employee
	err := r.db.Preload("User").Where("id = ?", id).First(&employee).Error
	if err != nil {
		return nil, err
	}
	return &employee, nil
}

func (r *employeeRepository) FindByUserID(userID uuid.UUID) (*models.Employee, error) {
	var employee models.Employee
	err := r.db.Where("user_id = ?", userID).First(&employee).Error
	if err != nil {
		return nil, err
	}
	return &employee, nil
}

func (r *employeeRepository) Update(employee *models.Employee) error {
	return r.db.Save(employee).Error
}

func (r *employeeRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&models.Employee{}, "id = ?", id).Error
}

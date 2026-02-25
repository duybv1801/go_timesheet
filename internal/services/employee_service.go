package services

import (
	"errors"
	"time"

	"go-echo-timesheet-api/internal/models"
	"go-echo-timesheet-api/internal/repositories"
	"go-echo-timesheet-api/pkg/utils"

	"github.com/google/uuid"
)

// CreateEmployeeRequest holds input for creating an employee
type CreateEmployeeRequest struct {
	Name       string `json:"name" validate:"required"`
	Email      string `json:"email" validate:"required,email"`
	Department string `json:"department" validate:"required"`
	Position   string `json:"position" validate:"required"`
	HireDate   string `json:"hire_date"`
}

// UpdateEmployeeRequest holds input for updating an employee
type UpdateEmployeeRequest struct {
	Name       string `json:"name"`
	Department string `json:"department"`
	Position   string `json:"position"`
}

// EmployeeService handles employee business logic
type EmployeeService interface {
	CreateEmployee(req *CreateEmployeeRequest) (*models.Employee, error)
	GetAll() ([]models.Employee, error)
	GetByID(id uuid.UUID) (*models.Employee, error)
	Update(id uuid.UUID, req *UpdateEmployeeRequest) (*models.Employee, error)
}

type employeeService struct {
	empRepo  repositories.EmployeeRepository
	userRepo repositories.UserRepository
}

// NewEmployeeService returns a new EmployeeService
func NewEmployeeService(empRepo repositories.EmployeeRepository, userRepo repositories.UserRepository) EmployeeService {
	return &employeeService{empRepo: empRepo, userRepo: userRepo}
}

func (s *employeeService) CreateEmployee(req *CreateEmployeeRequest) (*models.Employee, error) {
	// Check email uniqueness
	existing, _ := s.userRepo.FindByEmail(req.Email)
	if existing != nil {
		return nil, errors.New("email already in use")
	}

	defaultPassword := "password123"
	hashed, err := utils.HashPassword(defaultPassword)
	if err != nil {
		return nil, err
	}

	user := &models.User{
		Name:     req.Name,
		Email:    req.Email,
		Password: hashed,
		Role:     models.RoleEmployee,
	}
	if err := s.userRepo.Create(user); err != nil {
		return nil, err
	}

	hireDate := time.Now()
	if req.HireDate != "" {
		parsed, err := time.Parse("2006-01-02", req.HireDate)
		if err == nil {
			hireDate = parsed
		}
	}

	employee := &models.Employee{
		UserID:     user.ID,
		Department: req.Department,
		Position:   req.Position,
		HireDate:   hireDate,
	}
	if err := s.empRepo.Create(employee); err != nil {
		return nil, err
	}
	employee.User = user
	return employee, nil
}

func (s *employeeService) GetAll() ([]models.Employee, error) {
	return s.empRepo.FindAll()
}

func (s *employeeService) GetByID(id uuid.UUID) (*models.Employee, error) {
	emp, err := s.empRepo.FindByID(id)
	if err != nil {
		return nil, errors.New("employee not found")
	}
	return emp, nil
}

func (s *employeeService) Update(id uuid.UUID, req *UpdateEmployeeRequest) (*models.Employee, error) {
	emp, err := s.empRepo.FindByID(id)
	if err != nil {
		return nil, errors.New("employee not found")
	}

	if req.Department != "" {
		emp.Department = req.Department
	}
	if req.Position != "" {
		emp.Position = req.Position
	}
	if req.Name != "" && emp.User != nil {
		emp.User.Name = req.Name
		if err := s.userRepo.Create(emp.User); err != nil {
			// best-effort name update
		}
	}

	if err := s.empRepo.Update(emp); err != nil {
		return nil, err
	}
	return emp, nil
}

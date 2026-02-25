package services

import (
	"errors"
	"time"

	"go-echo-timesheet-api/internal/models"
	"go-echo-timesheet-api/internal/repositories"

	"github.com/google/uuid"
)

// CreateLeaveRequest holds input for creating a leave
type CreateLeaveRequest struct {
	StartDate string `json:"start_date" validate:"required"`
	EndDate   string `json:"end_date" validate:"required"`
	Reason    string `json:"reason" validate:"required"`
}

// LeaveService handles leave business logic
type LeaveService interface {
	Create(employeeID uuid.UUID, req *CreateLeaveRequest) (*models.LeaveRequest, error)
	Approve(id uuid.UUID) (*models.LeaveRequest, error)
	Reject(id uuid.UUID) (*models.LeaveRequest, error)
	GetAll() ([]models.LeaveRequest, error)
	GetByEmployee(employeeID uuid.UUID) ([]models.LeaveRequest, error)
}

type leaveService struct {
	leaveRepo repositories.LeaveRepository
}

// NewLeaveService returns a new LeaveService
func NewLeaveService(leaveRepo repositories.LeaveRepository) LeaveService {
	return &leaveService{leaveRepo: leaveRepo}
}

func (s *leaveService) Create(employeeID uuid.UUID, req *CreateLeaveRequest) (*models.LeaveRequest, error) {
	start, err := time.Parse("2006-01-02", req.StartDate)
	if err != nil {
		return nil, errors.New("invalid start_date format, use YYYY-MM-DD")
	}
	end, err := time.Parse("2006-01-02", req.EndDate)
	if err != nil {
		return nil, errors.New("invalid end_date format, use YYYY-MM-DD")
	}
	if !end.After(start) {
		return nil, errors.New("end_date must be after start_date")
	}

	leave := &models.LeaveRequest{
		EmployeeID: employeeID,
		StartDate:  start,
		EndDate:    end,
		Reason:     req.Reason,
		Status:     models.LeaveStatusPending,
	}
	if err := s.leaveRepo.Create(leave); err != nil {
		return nil, err
	}
	return leave, nil
}

func (s *leaveService) Approve(id uuid.UUID) (*models.LeaveRequest, error) {
	leave, err := s.leaveRepo.FindByID(id)
	if err != nil {
		return nil, errors.New("leave request not found")
	}
	leave.Status = models.LeaveStatusApproved
	if err := s.leaveRepo.Update(leave); err != nil {
		return nil, err
	}
	return leave, nil
}

func (s *leaveService) Reject(id uuid.UUID) (*models.LeaveRequest, error) {
	leave, err := s.leaveRepo.FindByID(id)
	if err != nil {
		return nil, errors.New("leave request not found")
	}
	leave.Status = models.LeaveStatusRejected
	if err := s.leaveRepo.Update(leave); err != nil {
		return nil, err
	}
	return leave, nil
}

func (s *leaveService) GetAll() ([]models.LeaveRequest, error) {
	return s.leaveRepo.FindAll()
}

func (s *leaveService) GetByEmployee(employeeID uuid.UUID) ([]models.LeaveRequest, error) {
	return s.leaveRepo.FindByEmployee(employeeID)
}

package services

import (
	"errors"
	"time"

	"go-echo-timesheet-api/internal/models"
	"go-echo-timesheet-api/internal/repositories"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// CheckInRequest holds check-in input
type CheckInRequest struct {
	EmployeeID uuid.UUID
}

// CheckOutRequest holds check-out input
type CheckOutRequest struct {
	EmployeeID uuid.UUID
}

// TimesheetQueryRequest holds date range query
type TimesheetQueryRequest struct {
	EmployeeID uuid.UUID
	StartDate  string `query:"start_date"`
	EndDate    string `query:"end_date"`
}

// TimesheetService handles timesheet business logic
type TimesheetService interface {
	CheckIn(employeeID uuid.UUID) (*models.Timesheet, error)
	CheckOut(employeeID uuid.UUID) (*models.Timesheet, error)
	GetHistory(employeeID uuid.UUID, startDate, endDate string) ([]models.Timesheet, error)
}

type timesheetService struct {
	tsRepo repositories.TimesheetRepository
}

// NewTimesheetService returns a new TimesheetService
func NewTimesheetService(tsRepo repositories.TimesheetRepository) TimesheetService {
	return &timesheetService{tsRepo: tsRepo}
}

func (s *timesheetService) CheckIn(employeeID uuid.UUID) (*models.Timesheet, error) {
	// Only one check-in per day
	existing, err := s.tsRepo.FindTodayByEmployee(employeeID)
	if err == nil && existing != nil {
		return nil, errors.New("already checked in today")
	}

	ts := &models.Timesheet{
		EmployeeID: employeeID,
		CheckIn:    time.Now(),
	}
	if err := s.tsRepo.Create(ts); err != nil {
		return nil, err
	}
	return ts, nil
}

func (s *timesheetService) CheckOut(employeeID uuid.UUID) (*models.Timesheet, error) {
	ts, err := s.tsRepo.FindTodayByEmployee(employeeID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("no check-in record found for today")
		}
		return nil, err
	}

	if ts.CheckOut != nil {
		return nil, errors.New("already checked out today")
	}

	now := time.Now()
	if now.Before(ts.CheckIn) {
		return nil, errors.New("check-out time cannot be before check-in time")
	}

	ts.CheckOut = &now
	ts.WorkHours = now.Sub(ts.CheckIn).Hours()

	if err := s.tsRepo.Update(ts); err != nil {
		return nil, err
	}
	return ts, nil
}

func (s *timesheetService) GetHistory(employeeID uuid.UUID, startDate, endDate string) ([]models.Timesheet, error) {
	var start, end time.Time
	var err error

	if startDate != "" {
		start, err = time.Parse("2006-01-02", startDate)
		if err != nil {
			return nil, errors.New("invalid start_date format, use YYYY-MM-DD")
		}
	} else {
		start = time.Now().AddDate(0, -1, 0)
	}

	if endDate != "" {
		end, err = time.Parse("2006-01-02", endDate)
		if err != nil {
			return nil, errors.New("invalid end_date format, use YYYY-MM-DD")
		}
		end = end.Add(24*time.Hour - time.Second)
	} else {
		end = time.Now()
	}

	return s.tsRepo.FindByEmployeeAndDateRange(employeeID, start, end)
}

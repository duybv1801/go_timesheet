package services

import (
	"errors"
	"math"

	"go-echo-timesheet-api/internal/repositories"

	"github.com/google/uuid"
)

// MonthlyReportResponse holds the monthly report data
type MonthlyReportResponse struct {
	EmployeeID    string  `json:"employee_id"`
	Month         int     `json:"month"`
	Year          int     `json:"year"`
	TotalWorkHours float64 `json:"total_work_hours"`
	TotalWorkDays  int     `json:"total_work_days"`
}

// ReportService handles report logic
type ReportService interface {
	GetMonthlyReport(employeeID uuid.UUID, year, month int) (*MonthlyReportResponse, error)
}

type reportService struct {
	tsRepo repositories.TimesheetRepository
}

// NewReportService returns a new ReportService
func NewReportService(tsRepo repositories.TimesheetRepository) ReportService {
	return &reportService{tsRepo: tsRepo}
}

func (s *reportService) GetMonthlyReport(employeeID uuid.UUID, year, month int) (*MonthlyReportResponse, error) {
	if month < 1 || month > 12 {
		return nil, errors.New("invalid month, must be between 1 and 12")
	}
	if year < 2000 {
		return nil, errors.New("invalid year")
	}

	records, err := s.tsRepo.FindByEmployeeAndMonth(employeeID, year, month)
	if err != nil {
		return nil, err
	}

	var totalHours float64
	for _, r := range records {
		totalHours += r.WorkHours
	}

	return &MonthlyReportResponse{
		EmployeeID:     employeeID.String(),
		Month:          month,
		Year:           year,
		TotalWorkHours: math.Round(totalHours*100) / 100,
		TotalWorkDays:  len(records),
	}, nil
}

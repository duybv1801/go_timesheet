package repositories

import (
	"time"

	"go-echo-timesheet-api/internal/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// TimesheetRepository defines operations on the timesheets table
type TimesheetRepository interface {
	Create(ts *models.Timesheet) error
	FindTodayByEmployee(employeeID uuid.UUID) (*models.Timesheet, error)
	FindByEmployeeAndDateRange(employeeID uuid.UUID, start, end time.Time) ([]models.Timesheet, error)
	Update(ts *models.Timesheet) error
	FindByEmployeeAndMonth(employeeID uuid.UUID, year, month int) ([]models.Timesheet, error)
}

type timesheetRepository struct {
	db *gorm.DB
}

// NewTimesheetRepository returns a new TimesheetRepository
func NewTimesheetRepository(db *gorm.DB) TimesheetRepository {
	return &timesheetRepository{db: db}
}

func (r *timesheetRepository) Create(ts *models.Timesheet) error {
	return r.db.Create(ts).Error
}

func (r *timesheetRepository) FindTodayByEmployee(employeeID uuid.UUID) (*models.Timesheet, error) {
	var ts models.Timesheet
	today := time.Now().Truncate(24 * time.Hour)
	tomorrow := today.Add(24 * time.Hour)
	err := r.db.Where("employee_id = ? AND check_in >= ? AND check_in < ?", employeeID, today, tomorrow).
		First(&ts).Error
	if err != nil {
		return nil, err
	}
	return &ts, nil
}

func (r *timesheetRepository) FindByEmployeeAndDateRange(employeeID uuid.UUID, start, end time.Time) ([]models.Timesheet, error) {
	var records []models.Timesheet
	err := r.db.Where("employee_id = ? AND check_in >= ? AND check_in <= ?", employeeID, start, end).
		Order("check_in DESC").Find(&records).Error
	return records, err
}

func (r *timesheetRepository) Update(ts *models.Timesheet) error {
	return r.db.Save(ts).Error
}

func (r *timesheetRepository) FindByEmployeeAndMonth(employeeID uuid.UUID, year, month int) ([]models.Timesheet, error) {
	start := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.UTC)
	end := start.AddDate(0, 1, 0)
	return r.FindByEmployeeAndDateRange(employeeID, start, end)
}

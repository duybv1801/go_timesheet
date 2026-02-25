package tests

import (
	"errors"
	"testing"
	"time"

	"go-echo-timesheet-api/internal/models"
	"go-echo-timesheet-api/internal/services"

	"github.com/google/uuid"
)

// --- Mock TimesheetRepository ---

type mockTimesheetRepo struct {
	records []*models.Timesheet
}

func newMockTimesheetRepo() *mockTimesheetRepo {
	return &mockTimesheetRepo{}
}

func (m *mockTimesheetRepo) Create(ts *models.Timesheet) error {
	if ts.ID == uuid.Nil {
		ts.ID = uuid.New()
	}
	m.records = append(m.records, ts)
	return nil
}

func (m *mockTimesheetRepo) FindTodayByEmployee(employeeID uuid.UUID) (*models.Timesheet, error) {
	today := time.Now().Truncate(24 * time.Hour)
	tomorrow := today.Add(24 * time.Hour)
	for _, r := range m.records {
		if r.EmployeeID == employeeID && r.CheckIn.After(today) && r.CheckIn.Before(tomorrow) {
			return r, nil
		}
	}
	return nil, errors.New("not found")
}

func (m *mockTimesheetRepo) FindByEmployeeAndDateRange(employeeID uuid.UUID, start, end time.Time) ([]models.Timesheet, error) {
	var result []models.Timesheet
	for _, r := range m.records {
		if r.EmployeeID == employeeID && !r.CheckIn.Before(start) && !r.CheckIn.After(end) {
			result = append(result, *r)
		}
	}
	return result, nil
}

func (m *mockTimesheetRepo) Update(ts *models.Timesheet) error {
	for i, r := range m.records {
		if r.ID == ts.ID {
			m.records[i] = ts
			return nil
		}
	}
	return errors.New("not found")
}

func (m *mockTimesheetRepo) FindByEmployeeAndMonth(employeeID uuid.UUID, year, month int) ([]models.Timesheet, error) {
	start := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.UTC)
	end := start.AddDate(0, 1, 0)
	return m.FindByEmployeeAndDateRange(employeeID, start, end)
}

// --- Tests ---

func TestCheckIn_Success(t *testing.T) {
	repo := newMockTimesheetRepo()
	svc := services.NewTimesheetService(repo)

	empID := uuid.New()
	ts, err := svc.CheckIn(empID)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if ts == nil {
		t.Fatal("expected timesheet, got nil")
	}
}

func TestCheckIn_DuplicateToday(t *testing.T) {
	repo := newMockTimesheetRepo()
	svc := services.NewTimesheetService(repo)

	empID := uuid.New()
	_, _ = svc.CheckIn(empID)
	_, err := svc.CheckIn(empID)
	if err == nil {
		t.Fatal("expected error for duplicate check-in, got nil")
	}
}

func TestCheckOut_Success(t *testing.T) {
	repo := newMockTimesheetRepo()
	svc := services.NewTimesheetService(repo)

	empID := uuid.New()
	_, _ = svc.CheckIn(empID)

	// small delay to ensure work_hours > 0
	time.Sleep(10 * time.Millisecond)

	ts, err := svc.CheckOut(empID)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if ts.CheckOut == nil {
		t.Error("expected check_out to be set")
	}
	if ts.WorkHours <= 0 {
		t.Error("expected work_hours > 0")
	}
}

func TestCheckOut_WithoutCheckIn(t *testing.T) {
	repo := newMockTimesheetRepo()
	svc := services.NewTimesheetService(repo)

	_, err := svc.CheckOut(uuid.New())
	if err == nil {
		t.Fatal("expected error when checking out without check-in")
	}
}

func TestGetHistory_InvalidDate(t *testing.T) {
	repo := newMockTimesheetRepo()
	svc := services.NewTimesheetService(repo)

	_, err := svc.GetHistory(uuid.New(), "not-a-date", "")
	if err == nil {
		t.Fatal("expected error for invalid date, got nil")
	}
}

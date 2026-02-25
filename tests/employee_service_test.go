package tests

import (
	"errors"
	"testing"

	"go-echo-timesheet-api/internal/models"
	"go-echo-timesheet-api/internal/services"

	"github.com/google/uuid"
)

// --- Mock EmployeeRepository ---

type mockEmployeeRepo struct {
	employees map[uuid.UUID]*models.Employee
}

func newMockEmployeeRepo() *mockEmployeeRepo {
	return &mockEmployeeRepo{employees: make(map[uuid.UUID]*models.Employee)}
}

func (m *mockEmployeeRepo) Create(e *models.Employee) error {
	if e.ID == uuid.Nil {
		e.ID = uuid.New()
	}
	m.employees[e.ID] = e
	return nil
}

func (m *mockEmployeeRepo) FindAll() ([]models.Employee, error) {
	var list []models.Employee
	for _, e := range m.employees {
		list = append(list, *e)
	}
	return list, nil
}

func (m *mockEmployeeRepo) FindByID(id uuid.UUID) (*models.Employee, error) {
	e, ok := m.employees[id]
	if !ok {
		return nil, errors.New("not found")
	}
	return e, nil
}

func (m *mockEmployeeRepo) FindByUserID(userID uuid.UUID) (*models.Employee, error) {
	for _, e := range m.employees {
		if e.UserID == userID {
			return e, nil
		}
	}
	return nil, errors.New("not found")
}

func (m *mockEmployeeRepo) Update(e *models.Employee) error {
	m.employees[e.ID] = e
	return nil
}

func (m *mockEmployeeRepo) Delete(id uuid.UUID) error {
	delete(m.employees, id)
	return nil
}

// --- Tests ---

func TestCreateEmployee_Success(t *testing.T) {
	empRepo := newMockEmployeeRepo()
	userRepo := newMockUserRepo()
	svc := services.NewEmployeeService(empRepo, userRepo)

	emp, err := svc.CreateEmployee(&services.CreateEmployeeRequest{
		Name:       "Jane Doe",
		Email:      "jane@company.com",
		Department: "Engineering",
		Position:   "Developer",
	})
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if emp == nil {
		t.Fatal("expected employee, got nil")
	}
	if emp.Department != "Engineering" {
		t.Errorf("expected department Engineering, got %s", emp.Department)
	}
}

func TestCreateEmployee_DuplicateEmail(t *testing.T) {
	empRepo := newMockEmployeeRepo()
	userRepo := newMockUserRepo()
	svc := services.NewEmployeeService(empRepo, userRepo)

	req := &services.CreateEmployeeRequest{
		Name:       "Duplicate",
		Email:      "dup@company.com",
		Department: "HR",
		Position:   "Manager",
	}
	_, _ = svc.CreateEmployee(req)
	_, err := svc.CreateEmployee(req)
	if err == nil {
		t.Fatal("expected duplicate email error, got nil")
	}
}

func TestGetAll_ReturnsEmployees(t *testing.T) {
	empRepo := newMockEmployeeRepo()
	userRepo := newMockUserRepo()
	svc := services.NewEmployeeService(empRepo, userRepo)

	_, _ = svc.CreateEmployee(&services.CreateEmployeeRequest{
		Name: "A", Email: "a@c.com", Department: "D1", Position: "P1",
	})
	_, _ = svc.CreateEmployee(&services.CreateEmployeeRequest{
		Name: "B", Email: "b@c.com", Department: "D2", Position: "P2",
	})

	list, err := svc.GetAll()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(list) != 2 {
		t.Errorf("expected 2 employees, got %d", len(list))
	}
}

func TestGetByID_NotFound(t *testing.T) {
	empRepo := newMockEmployeeRepo()
	userRepo := newMockUserRepo()
	svc := services.NewEmployeeService(empRepo, userRepo)

	_, err := svc.GetByID(uuid.New())
	if err == nil {
		t.Fatal("expected not found error, got nil")
	}
}

func TestUpdateEmployee(t *testing.T) {
	empRepo := newMockEmployeeRepo()
	userRepo := newMockUserRepo()
	svc := services.NewEmployeeService(empRepo, userRepo)

	emp, _ := svc.CreateEmployee(&services.CreateEmployeeRequest{
		Name: "Update Me", Email: "update@c.com", Department: "Old", Position: "Old",
	})

	updated, err := svc.Update(emp.ID, &services.UpdateEmployeeRequest{
		Department: "New Dept",
		Position:   "New Pos",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if updated.Department != "New Dept" {
		t.Errorf("expected New Dept, got %s", updated.Department)
	}
}

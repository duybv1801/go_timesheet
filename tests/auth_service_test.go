package tests

import (
	"errors"
	"testing"

	"go-echo-timesheet-api/internal/models"
	"go-echo-timesheet-api/internal/services"

	"github.com/google/uuid"
)

// --- Mock UserRepository for auth tests ---

type mockUserRepo struct {
	users map[string]*models.User
}

func newMockUserRepo() *mockUserRepo {
	return &mockUserRepo{users: make(map[string]*models.User)}
}

func (m *mockUserRepo) Create(user *models.User) error {
	if user.ID == uuid.Nil {
		user.ID = uuid.New()
	}
	m.users[user.Email] = user
	return nil
}

func (m *mockUserRepo) FindByEmail(email string) (*models.User, error) {
	u, ok := m.users[email]
	if !ok {
		return nil, errors.New("not found")
	}
	return u, nil
}

func (m *mockUserRepo) FindByID(id uuid.UUID) (*models.User, error) {
	for _, u := range m.users {
		if u.ID == id {
			return u, nil
		}
	}
	return nil, errors.New("not found")
}

// --- Tests ---

func TestRegister_Success(t *testing.T) {
	repo := newMockUserRepo()
	svc := services.NewAuthService(repo, "test-secret")

	resp, err := svc.Register(&services.RegisterRequest{
		Name:     "Test User",
		Email:    "test@example.com",
		Password: "secret123",
	})

	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if resp.Token == "" {
		t.Error("expected a token, got empty string")
	}
	if resp.Email != "test@example.com" {
		t.Errorf("expected email test@example.com, got %s", resp.Email)
	}
}

func TestRegister_DuplicateEmail(t *testing.T) {
	repo := newMockUserRepo()
	svc := services.NewAuthService(repo, "test-secret")

	req := &services.RegisterRequest{
		Name:     "Test User",
		Email:    "dup@example.com",
		Password: "secret123",
	}
	_, _ = svc.Register(req)
	_, err := svc.Register(req)

	if err == nil {
		t.Fatal("expected error for duplicate email, got nil")
	}
}

func TestLogin_Success(t *testing.T) {
	repo := newMockUserRepo()
	svc := services.NewAuthService(repo, "test-secret")

	_, _ = svc.Register(&services.RegisterRequest{
		Name:     "Login User",
		Email:    "login@example.com",
		Password: "mypassword",
	})

	resp, err := svc.Login(&services.LoginRequest{
		Email:    "login@example.com",
		Password: "mypassword",
	})
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if resp.Token == "" {
		t.Error("expected a token, got empty string")
	}
}

func TestLogin_WrongPassword(t *testing.T) {
	repo := newMockUserRepo()
	svc := services.NewAuthService(repo, "test-secret")

	_, _ = svc.Register(&services.RegisterRequest{
		Name:     "User",
		Email:    "wrong@example.com",
		Password: "correct",
	})

	_, err := svc.Login(&services.LoginRequest{
		Email:    "wrong@example.com",
		Password: "incorrect",
	})
	if err == nil {
		t.Fatal("expected error for wrong password, got nil")
	}
}

func TestLogin_NonExistentUser(t *testing.T) {
	repo := newMockUserRepo()
	svc := services.NewAuthService(repo, "test-secret")

	_, err := svc.Login(&services.LoginRequest{
		Email:    "nobody@example.com",
		Password: "password",
	})
	if err == nil {
		t.Fatal("expected error for non-existent user, got nil")
	}
}

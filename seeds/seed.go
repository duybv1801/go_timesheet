package seeds

import (
	"fmt"
	"log"
	"time"

	"go-echo-timesheet-api/internal/models"
	"go-echo-timesheet-api/pkg/utils"

	"gorm.io/gorm"
)

// Run seeds the database with initial data
func Run(db *gorm.DB) {
	seedAdmin(db)
	seedEmployees(db)
	seedTimesheets(db)
	log.Println("Seeding completed")
}

func seedAdmin(db *gorm.DB) {
	var count int64
	db.Model(&models.User{}).Where("role = ?", models.RoleAdmin).Count(&count)
	if count > 0 {
		return
	}

	hashed, _ := utils.HashPassword("admin123")
	admin := &models.User{
		Name:     "Admin",
		Email:    "admin@company.com",
		Password: hashed,
		Role:     models.RoleAdmin,
	}
	if err := db.Create(admin).Error; err != nil {
		log.Println("seed admin error:", err)
	}
	log.Println("Admin seeded: admin@company.com / admin123")
}

func seedEmployees(db *gorm.DB) {
	employees := []struct {
		Name       string
		Email      string
		Department string
		Position   string
	}{
		{"Alice Johnson", "alice@company.com", "Engineering", "Software Engineer"},
		{"Bob Smith", "bob@company.com", "Engineering", "DevOps Engineer"},
		{"Carol White", "carol@company.com", "HR", "HR Manager"},
		{"David Brown", "david@company.com", "Finance", "Accountant"},
		{"Eve Davis", "eve@company.com", "Marketing", "Marketing Specialist"},
	}

	for i, e := range employees {
		var count int64
		db.Model(&models.User{}).Where("email = ?", e.Email).Count(&count)
		if count > 0 {
			continue
		}

		hashed, _ := utils.HashPassword("password123")
		user := &models.User{
			Name:     e.Name,
			Email:    e.Email,
			Password: hashed,
			Role:     models.RoleEmployee,
		}
		if err := db.Create(user).Error; err != nil {
			log.Println("seed user error:", err)
			continue
		}

		emp := &models.Employee{
			UserID:     user.ID,
			Department: e.Department,
			Position:   e.Position,
			HireDate:   time.Now().AddDate(-(i + 1), 0, 0),
		}
		if err := db.Create(emp).Error; err != nil {
			log.Println("seed employee error:", err)
			continue
		}
		log.Printf("Employee seeded: %s / password123\n", e.Email)
	}
}

func seedTimesheets(db *gorm.DB) {
	var employees []models.Employee
	db.Find(&employees)

	for _, emp := range employees {
		for i := 0; i < 5; i++ {
			day := time.Now().AddDate(0, 0, -(i + 1))
			checkIn := time.Date(day.Year(), day.Month(), day.Day(), 8, 0, 0, 0, time.UTC)
			checkOut := time.Date(day.Year(), day.Month(), day.Day(), 17, 0, 0, 0, time.UTC)
			workHours := checkOut.Sub(checkIn).Hours()

			var count int64
			db.Model(&models.Timesheet{}).
				Where("employee_id = ? AND check_in >= ? AND check_in < ?",
					emp.ID,
					checkIn,
					checkIn.Add(24*time.Hour)).
				Count(&count)

			if count > 0 {
				continue
			}

			ts := &models.Timesheet{
				EmployeeID: emp.ID,
				CheckIn:    checkIn,
				CheckOut:   &checkOut,
				WorkHours:  workHours,
			}
			if err := db.Create(ts).Error; err != nil {
				log.Printf("seed timesheet error for employee %s day-%d: %v\n", emp.ID, i, err)
			}
		}
		fmt.Printf("Timesheets seeded for employee: %s\n", emp.ID)
	}
}

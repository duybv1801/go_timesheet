package handlers

import (
	"strconv"
	"time"

	"go-echo-timesheet-api/internal/repositories"
	"go-echo-timesheet-api/internal/services"
	"go-echo-timesheet-api/pkg/utils"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

// ReportHandler handles report routes
type ReportHandler struct {
	reportSvc services.ReportService
	empRepo   repositories.EmployeeRepository
}

// NewReportHandler creates a new ReportHandler
func NewReportHandler(reportSvc services.ReportService, empRepo repositories.EmployeeRepository) *ReportHandler {
	return &ReportHandler{reportSvc: reportSvc, empRepo: empRepo}
}

// Monthly godoc
// @Summary      Monthly work report
// @Description  Get total work hours and days for an employee in a given month
// @Tags         reports
// @Produce      json
// @Security     BearerAuth
// @Param        employee_id  query     string  false  "Employee UUID (admin only)"
// @Param        month        query     int     false  "Month (1-12)"
// @Param        year         query     int     false  "Year (e.g. 2025)"
// @Success      200          {object}  utils.Response
// @Failure      400          {object}  utils.ErrorResponse
// @Router       /reports/monthly [get]
func (h *ReportHandler) Monthly(c echo.Context) error {
	now := time.Now()
	year := now.Year()
	month := int(now.Month())

	if y := c.QueryParam("year"); y != "" {
		if parsed, err := strconv.Atoi(y); err == nil {
			year = parsed
		}
	}
	if m := c.QueryParam("month"); m != "" {
		if parsed, err := strconv.Atoi(m); err == nil {
			month = parsed
		}
	}

	// Determine employee id
	var empID uuid.UUID
	role, _ := c.Get("role").(string)

	if role == "admin" && c.QueryParam("employee_id") != "" {
		id, err := uuid.Parse(c.QueryParam("employee_id"))
		if err != nil {
			return utils.BadRequest(c, "invalid employee_id")
		}
		empID = id
	} else {
		userIDStr, _ := c.Get("user_id").(string)
		userID, err := uuid.Parse(userIDStr)
		if err != nil {
			return utils.BadRequest(c, "invalid user context")
		}
		emp, err := h.empRepo.FindByUserID(userID)
		if err != nil {
			return utils.BadRequest(c, "employee profile not found")
		}
		empID = emp.ID
	}

	report, err := h.reportSvc.GetMonthlyReport(empID, year, month)
	if err != nil {
		return utils.BadRequest(c, err.Error())
	}
	return utils.OK(c, report)
}

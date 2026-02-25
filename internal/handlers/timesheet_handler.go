package handlers

import (
	"go-echo-timesheet-api/internal/repositories"
	"go-echo-timesheet-api/internal/services"
	"go-echo-timesheet-api/pkg/utils"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

// TimesheetHandler handles timesheet routes
type TimesheetHandler struct {
	tsSvc   services.TimesheetService
	empRepo repositories.EmployeeRepository
}

// NewTimesheetHandler creates a new TimesheetHandler
func NewTimesheetHandler(tsSvc services.TimesheetService, empRepo repositories.EmployeeRepository) *TimesheetHandler {
	return &TimesheetHandler{tsSvc: tsSvc, empRepo: empRepo}
}

// getEmployeeID resolves the employee UUID from the JWT user_id claim
func (h *TimesheetHandler) getEmployeeID(c echo.Context) (uuid.UUID, error) {
	userIDStr, _ := c.Get("user_id").(string)
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return uuid.Nil, err
	}
	emp, err := h.empRepo.FindByUserID(userID)
	if err != nil {
		return uuid.Nil, err
	}
	return emp.ID, nil
}

// CheckIn godoc
// @Summary      Check in
// @Description  Record check-in timestamp for today
// @Tags         timesheet
// @Produce      json
// @Security     BearerAuth
// @Success      201  {object}  utils.Response
// @Failure      400  {object}  utils.ErrorResponse
// @Router       /timesheet/checkin [post]
func (h *TimesheetHandler) CheckIn(c echo.Context) error {
	empID, err := h.getEmployeeID(c)
	if err != nil {
		return utils.BadRequest(c, "employee profile not found for current user")
	}

	ts, err := h.tsSvc.CheckIn(empID)
	if err != nil {
		return utils.BadRequest(c, err.Error())
	}
	return utils.Created(c, ts)
}

// CheckOut godoc
// @Summary      Check out
// @Description  Record check-out timestamp and calculate work hours
// @Tags         timesheet
// @Produce      json
// @Security     BearerAuth
// @Success      200  {object}  utils.Response
// @Failure      400  {object}  utils.ErrorResponse
// @Router       /timesheet/checkout [post]
func (h *TimesheetHandler) CheckOut(c echo.Context) error {
	empID, err := h.getEmployeeID(c)
	if err != nil {
		return utils.BadRequest(c, "employee profile not found for current user")
	}

	ts, err := h.tsSvc.CheckOut(empID)
	if err != nil {
		return utils.BadRequest(c, err.Error())
	}
	return utils.OK(c, ts)
}

// GetHistory godoc
// @Summary      Get timesheet history
// @Description  Get timesheet records filtered by date range
// @Tags         timesheet
// @Produce      json
// @Security     BearerAuth
// @Param        start_date  query     string  false  "Start date (YYYY-MM-DD)"
// @Param        end_date    query     string  false  "End date (YYYY-MM-DD)"
// @Success      200         {object}  utils.Response
// @Failure      400         {object}  utils.ErrorResponse
// @Router       /timesheet [get]
func (h *TimesheetHandler) GetHistory(c echo.Context) error {
	empID, err := h.getEmployeeID(c)
	if err != nil {
		return utils.BadRequest(c, "employee profile not found for current user")
	}

	startDate := c.QueryParam("start_date")
	endDate := c.QueryParam("end_date")

	records, err := h.tsSvc.GetHistory(empID, startDate, endDate)
	if err != nil {
		return utils.BadRequest(c, err.Error())
	}
	return utils.OK(c, records)
}

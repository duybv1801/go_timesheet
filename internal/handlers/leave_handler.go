package handlers

import (
	"go-echo-timesheet-api/internal/repositories"
	"go-echo-timesheet-api/internal/services"
	"go-echo-timesheet-api/pkg/utils"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

// LeaveHandler handles leave routes
type LeaveHandler struct {
	leaveSvc services.LeaveService
	empRepo  repositories.EmployeeRepository
}

// NewLeaveHandler creates a new LeaveHandler
func NewLeaveHandler(leaveSvc services.LeaveService, empRepo repositories.EmployeeRepository) *LeaveHandler {
	return &LeaveHandler{leaveSvc: leaveSvc, empRepo: empRepo}
}

func (h *LeaveHandler) getEmployeeID(c echo.Context) (uuid.UUID, error) {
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

// Create godoc
// @Summary      Create leave request
// @Description  Submit a new leave request (employee)
// @Tags         leave
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body  body      services.CreateLeaveRequest  true  "Leave payload"
// @Success      201   {object}  utils.Response
// @Failure      400   {object}  utils.ErrorResponse
// @Router       /leave [post]
func (h *LeaveHandler) Create(c echo.Context) error {
	empID, err := h.getEmployeeID(c)
	if err != nil {
		return utils.BadRequest(c, "employee profile not found for current user")
	}

	var req services.CreateLeaveRequest
	if err := c.Bind(&req); err != nil {
		return utils.BadRequest(c, "invalid request body")
	}
	if err := c.Validate(&req); err != nil {
		return utils.BadRequest(c, err.Error())
	}

	leave, err := h.leaveSvc.Create(empID, &req)
	if err != nil {
		return utils.BadRequest(c, err.Error())
	}
	return utils.Created(c, leave)
}

// Approve godoc
// @Summary      Approve leave request
// @Description  Approve a leave request (admin only)
// @Tags         leave
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      string  true  "Leave Request UUID"
// @Success      200  {object}  utils.Response
// @Failure      404  {object}  utils.ErrorResponse
// @Router       /leave/{id}/approve [post]
func (h *LeaveHandler) Approve(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return utils.BadRequest(c, "invalid leave id")
	}

	leave, err := h.leaveSvc.Approve(id)
	if err != nil {
		return utils.NotFound(c, err.Error())
	}
	return utils.OK(c, leave)
}

// Reject godoc
// @Summary      Reject leave request
// @Description  Reject a leave request (admin only)
// @Tags         leave
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      string  true  "Leave Request UUID"
// @Success      200  {object}  utils.Response
// @Failure      404  {object}  utils.ErrorResponse
// @Router       /leave/{id}/reject [post]
func (h *LeaveHandler) Reject(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return utils.BadRequest(c, "invalid leave id")
	}

	leave, err := h.leaveSvc.Reject(id)
	if err != nil {
		return utils.NotFound(c, err.Error())
	}
	return utils.OK(c, leave)
}

// GetAll godoc
// @Summary      List all leave requests
// @Description  Get all leave requests (admin sees all; employee sees own)
// @Tags         leave
// @Produce      json
// @Security     BearerAuth
// @Success      200  {object}  utils.Response
// @Router       /leave [get]
func (h *LeaveHandler) GetAll(c echo.Context) error {
	role, _ := c.Get("role").(string)

	if role == "admin" {
		leaves, err := h.leaveSvc.GetAll()
		if err != nil {
			return utils.InternalError(c, err.Error())
		}
		return utils.OK(c, leaves)
	}

	empID, err := h.getEmployeeID(c)
	if err != nil {
		return utils.BadRequest(c, "employee profile not found")
	}
	leaves, err := h.leaveSvc.GetByEmployee(empID)
	if err != nil {
		return utils.InternalError(c, err.Error())
	}
	return utils.OK(c, leaves)
}

package handlers

import (
	"go-echo-timesheet-api/internal/services"
	"go-echo-timesheet-api/pkg/utils"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

// EmployeeHandler handles employee routes
type EmployeeHandler struct {
	empSvc services.EmployeeService
}

// NewEmployeeHandler creates a new EmployeeHandler
func NewEmployeeHandler(empSvc services.EmployeeService) *EmployeeHandler {
	return &EmployeeHandler{empSvc: empSvc}
}

// GetAll godoc
// @Summary      List all employees
// @Description  Get all employees (admin only)
// @Tags         employees
// @Produce      json
// @Security     BearerAuth
// @Success      200  {object}  utils.Response
// @Failure      403  {object}  utils.ErrorResponse
// @Router       /employees [get]
func (h *EmployeeHandler) GetAll(c echo.Context) error {
	employees, err := h.empSvc.GetAll()
	if err != nil {
		return utils.InternalError(c, err.Error())
	}
	return utils.OK(c, employees)
}

// Create godoc
// @Summary      Create an employee
// @Description  Create a new employee account
// @Tags         employees
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body  body      services.CreateEmployeeRequest  true  "Employee payload"
// @Success      201   {object}  utils.Response
// @Failure      400   {object}  utils.ErrorResponse
// @Router       /employees [post]
func (h *EmployeeHandler) Create(c echo.Context) error {
	var req services.CreateEmployeeRequest
	if err := c.Bind(&req); err != nil {
		return utils.BadRequest(c, "invalid request body")
	}
	if err := c.Validate(&req); err != nil {
		return utils.BadRequest(c, err.Error())
	}

	emp, err := h.empSvc.CreateEmployee(&req)
	if err != nil {
		return utils.BadRequest(c, err.Error())
	}
	return utils.Created(c, emp)
}

// GetByID godoc
// @Summary      Get employee by ID
// @Description  Retrieve a single employee by UUID
// @Tags         employees
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      string  true  "Employee UUID"
// @Success      200  {object}  utils.Response
// @Failure      404  {object}  utils.ErrorResponse
// @Router       /employees/{id} [get]
func (h *EmployeeHandler) GetByID(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return utils.BadRequest(c, "invalid employee id")
	}

	emp, err := h.empSvc.GetByID(id)
	if err != nil {
		return utils.NotFound(c, err.Error())
	}
	return utils.OK(c, emp)
}

// Update godoc
// @Summary      Update employee
// @Description  Update an employee's details
// @Tags         employees
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id    path      string                          true  "Employee UUID"
// @Param        body  body      services.UpdateEmployeeRequest  true  "Update payload"
// @Success      200   {object}  utils.Response
// @Failure      400   {object}  utils.ErrorResponse
// @Failure      404   {object}  utils.ErrorResponse
// @Router       /employees/{id} [put]
func (h *EmployeeHandler) Update(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return utils.BadRequest(c, "invalid employee id")
	}

	var req services.UpdateEmployeeRequest
	if err := c.Bind(&req); err != nil {
		return utils.BadRequest(c, "invalid request body")
	}

	emp, err := h.empSvc.Update(id, &req)
	if err != nil {
		return utils.BadRequest(c, err.Error())
	}
	return utils.OK(c, emp)
}

package handlers

import (
	"go-echo-timesheet-api/internal/services"
	"go-echo-timesheet-api/pkg/utils"

	"github.com/labstack/echo/v4"
)

// AuthHandler handles authentication routes
type AuthHandler struct {
	authSvc services.AuthService
}

// NewAuthHandler creates a new AuthHandler
func NewAuthHandler(authSvc services.AuthService) *AuthHandler {
	return &AuthHandler{authSvc: authSvc}
}

// Register godoc
// @Summary      Register a new user
// @Description  Register a new employee account
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body  body      services.RegisterRequest  true  "Register payload"
// @Success      201   {object}  utils.Response
// @Failure      400   {object}  utils.ErrorResponse
// @Router       /auth/register [post]
func (h *AuthHandler) Register(c echo.Context) error {
	var req services.RegisterRequest
	if err := c.Bind(&req); err != nil {
		return utils.BadRequest(c, "invalid request body")
	}
	if err := c.Validate(&req); err != nil {
		return utils.BadRequest(c, err.Error())
	}

	resp, err := h.authSvc.Register(&req)
	if err != nil {
		return utils.BadRequest(c, err.Error())
	}
	return utils.Created(c, resp)
}

// Login godoc
// @Summary      Login
// @Description  Authenticate user and return JWT token
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body  body      services.LoginRequest  true  "Login payload"
// @Success      200   {object}  utils.Response
// @Failure      400   {object}  utils.ErrorResponse
// @Failure      401   {object}  utils.ErrorResponse
// @Router       /auth/login [post]
func (h *AuthHandler) Login(c echo.Context) error {
	var req services.LoginRequest
	if err := c.Bind(&req); err != nil {
		return utils.BadRequest(c, "invalid request body")
	}
	if err := c.Validate(&req); err != nil {
		return utils.BadRequest(c, err.Error())
	}

	resp, err := h.authSvc.Login(&req)
	if err != nil {
		return utils.Unauthorized(c, err.Error())
	}
	return utils.OK(c, resp)
}

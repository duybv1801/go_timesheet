package utils

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

// Response is a generic API response wrapper
type Response struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
}

// ErrorResponse represents an error payload
type ErrorResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

// OK sends a 200 JSON response
func OK(c echo.Context, data interface{}) error {
	return c.JSON(http.StatusOK, Response{Success: true, Data: data})
}

// Created sends a 201 JSON response
func Created(c echo.Context, data interface{}) error {
	return c.JSON(http.StatusCreated, Response{Success: true, Data: data})
}

// BadRequest sends a 400 JSON error response
func BadRequest(c echo.Context, msg string) error {
	return c.JSON(http.StatusBadRequest, ErrorResponse{Success: false, Message: msg})
}

// Unauthorized sends a 401 JSON error response
func Unauthorized(c echo.Context, msg string) error {
	return c.JSON(http.StatusUnauthorized, ErrorResponse{Success: false, Message: msg})
}

// Forbidden sends a 403 JSON error response
func Forbidden(c echo.Context, msg string) error {
	return c.JSON(http.StatusForbidden, ErrorResponse{Success: false, Message: msg})
}

// NotFound sends a 404 JSON error response
func NotFound(c echo.Context, msg string) error {
	return c.JSON(http.StatusNotFound, ErrorResponse{Success: false, Message: msg})
}

// InternalError sends a 500 JSON error response
func InternalError(c echo.Context, msg string) error {
	return c.JSON(http.StatusInternalServerError, ErrorResponse{Success: false, Message: msg})
}

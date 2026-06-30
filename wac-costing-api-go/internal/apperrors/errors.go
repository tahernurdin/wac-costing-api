package apperrors

import (
	"fmt"
	"net/http"
)

// AppError is a domain error that carries an HTTP status code and an optional
// field name for rendering as a validation error envelope.
type AppError struct {
	HTTPStatus int
	Field      string
	Message    string
}

func (e *AppError) Error() string {
	return e.Message
}

func DuplicateSKU(sku string) *AppError {
	return &AppError{
		HTTPStatus: http.StatusUnprocessableEntity,
		Field:      "sku",
		Message:    fmt.Sprintf("The sku %q is already taken.", sku),
	}
}

func DuplicateTransactionDate(productID uint, date string) *AppError {
	return &AppError{
		HTTPStatus: http.StatusUnprocessableEntity,
		Field:      "date",
		Message:    fmt.Sprintf("Product %d already has a transaction on %s.", productID, date),
	}
}

func InsufficientStock() *AppError {
	return &AppError{
		HTTPStatus: http.StatusUnprocessableEntity,
		Field:      "quantity",
		Message:    "Insufficient stock to record this sale.",
	}
}

func ProductHasTransactions(id uint) *AppError {
	return &AppError{
		HTTPStatus: http.StatusConflict,
		Message:    fmt.Sprintf("Product %d cannot be deleted because it has recorded transactions.", id),
	}
}

func NotFound(resource string) *AppError {
	return &AppError{
		HTTPStatus: http.StatusNotFound,
		Message:    fmt.Sprintf("%s not found.", resource),
	}
}

func Unauthorized() *AppError {
	return &AppError{
		HTTPStatus: http.StatusUnauthorized,
		Message:    "Unauthorized.",
	}
}

func Forbidden() *AppError {
	return &AppError{
		HTTPStatus: http.StatusForbidden,
		Message:    "Forbidden. You do not have the required role.",
	}
}

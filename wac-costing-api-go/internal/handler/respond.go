package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/tahernurdin/wac-costing-api-go/internal/apperrors"
)

// fail renders an AppError as JSON or falls back to 500.
func fail(c *gin.Context, err error) {
	var ae *apperrors.AppError
	if errors.As(err, &ae) {
		if ae.Field != "" {
			c.JSON(ae.HTTPStatus, gin.H{
				"message": ae.Message,
				"errors":  gin.H{ae.Field: []string{ae.Message}},
			})
		} else {
			c.JSON(ae.HTTPStatus, gin.H{"message": ae.Message})
		}
		return
	}
	c.JSON(http.StatusInternalServerError, gin.H{"message": "Internal server error."})
}

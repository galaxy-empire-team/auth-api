package authhandlers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/galaxy-empire-team/auth-api/internal/httpserver/middleware"
	"github.com/galaxy-empire-team/auth-api/internal/models"
)

func Delete(authService AuthService) func(c *gin.Context) {
	return func(c *gin.Context) {
		userID, err := middleware.RetrieveUserID(c)
		if err != nil {
			c.JSON(http.StatusUnauthorized, ErrorResponse{
				Err: err.Error(),
			})

			return
		}

		err = authService.Delete(c.Request.Context(), userID)
		if err != nil {
			handleDeleteError(c, err)
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"message": "success",
		})
	}
}

func handleDeleteError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, models.ErrUserNotFound):
		c.JSON(http.StatusNotFound, ErrorResponse{
			Err: "user not found",
		})
	case errors.Is(err, models.ErrUserDeleted):
		c.JSON(http.StatusForbidden, ErrorResponse{
			Err: "user is deleted",
		})
	default:
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Err: err.Error(),
		})

		return
	}
}

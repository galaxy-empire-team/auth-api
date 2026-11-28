package authhandlers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/galaxy-empire-team/auth-api/internal/models"
)

func Register(authService AuthService) func(c *gin.Context) {
	return func(c *gin.Context) {
		var req RegisterRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, ErrorResponse{
				Err: "invalid request body",
			})

			return
		}

		err := authService.Register(c.Request.Context(), req.Login, req.Password)
		if err != nil {
			handleRegisterError(c, err)
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"message": "success",
		})
	}
}

func handleRegisterError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, models.ErrLoginAlreadyTaken):
		c.JSON(http.StatusConflict, ErrorResponse{
			Err: "user with this login already exists",
		})
	case errors.Is(err, models.ErrLoginTooShort):
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Err: "login must be at least 3 characters long",
		})
	case errors.Is(err, models.ErrLoginTooLong):
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Err: "login must be less than 32 characters long",
		})
	case errors.Is(err, models.ErrLoginInvalid):
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Err: "login must contain only English letters, digits, '_' or '-' characters",
		})
	case errors.Is(err, models.ErrPasswordTooShort):
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Err: "password must be at least 6 characters long",
		})
	case errors.Is(err, models.ErrPasswordTooLong):
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Err: "password must be less than 64 characters long",
		})
	default:
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Err: err.Error(),
		})

		return
	}
}

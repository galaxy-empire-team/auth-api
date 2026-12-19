package authhandlers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/galaxy-empire-team/auth-api/internal/models"
)

func Login(authService AuthService) func(c *gin.Context) {
	return func(c *gin.Context) {
		var req LoginRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, ErrorResponse{
				Err: "invalid request body",
			})

			return
		}

		audit := models.Audit{
			IPAddress: c.ClientIP(),
			UserAgent: c.Request.UserAgent(),
		}

		tokens, err := authService.Login(c.Request.Context(), req.Login, req.Password, audit)
		if err != nil {
			handleLoginError(c, err)
			return
		}

		c.JSON(http.StatusOK, LoginResponse{
			AccessToken:  tokens.AccessToken,
			RefreshToken: tokens.RefreshToken,
			ExpiredAt:    tokens.ExpiredAt,
		})
	}
}

func handleLoginError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, models.ErrInvalidPassword):
		c.JSON(http.StatusUnauthorized, ErrorResponse{
			Err: "invalid password",
		})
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

package authhandlers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/galaxy-empire-team/auth-api/internal/models"
)

func Refresh(authService AuthService) func(c *gin.Context) {
	return func(c *gin.Context) {
		var req RefreshRequest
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

		newTokens, err := authService.Refresh(c.Request.Context(), req.RefreshToken, audit)
		if err != nil {
			handleRefreshError(c, err)
			return
		}

		c.JSON(http.StatusOK, RefreshResponse{
			AccessToken:  newTokens.AccessToken,
			RefreshToken: newTokens.RefreshToken,
			ExpiredAt:    newTokens.ExpiredAt,
		})
	}
}

func handleRefreshError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, models.ErrRefreshTokenRevoked):
		c.JSON(http.StatusUnauthorized, ErrorResponse{
			Err: "refresh token revoked",
		})
	case errors.Is(err, models.ErrRefreshTokenUsed):
		c.JSON(http.StatusUnauthorized, ErrorResponse{
			Err: "refresh token used",
		})
	case errors.Is(err, models.ErrRefreshTokenExpired):
		c.JSON(http.StatusUnauthorized, ErrorResponse{
			Err: "refresh token expired",
		})
	case errors.Is(err, models.ErrRefreshTokenNotFound):
		c.JSON(http.StatusNotFound, ErrorResponse{
			Err: "refresh token not found",
		})
	default:
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Err: err.Error(),
		})

		return
	}
}

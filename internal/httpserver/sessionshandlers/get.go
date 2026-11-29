package sessionshandlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func Get(sessionsService SessionsService) func(c *gin.Context) {
	return func(c *gin.Context) {
		sessions, err := sessionsService.Get(c.Request.Context())
		if err != nil {
			c.JSON(http.StatusInternalServerError, ErrorResponse{
				Err: err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, toSessionResponse(sessions))
	}
}

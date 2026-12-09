package responses

import (
	"github.com/gin-gonic/gin"
	"github.com/trust-ngo/backend/internal/utils"
)

// Error converts any error into the JSON error envelope and stops the handler chain.
// The original error is attached to the Gin context so the logger can record it;
// the client only ever receives the safe message from the AppError.
func Error(c *gin.Context, err error) {
	appErr := utils.AsAppError(err)
	_ = c.Error(appErr) // visible to the logging middleware via c.Errors
	c.AbortWithStatusJSON(appErr.Status, Envelope{
		Success: false,
		Error: &ErrorBody{
			Code:    appErr.Code,
			Message: appErr.Message,
			Details: appErr.Details,
		},
	})
}

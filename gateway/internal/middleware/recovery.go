package middleware

import (
	"net/http"
	"runtime/debug"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

func Recovery(logger *logrus.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				logger.WithFields(logrus.Fields{
					"error":    err,
					"stack":    string(debug.Stack()),
					"trace_id": c.GetString("trace_id"),
					"path":     c.Request.URL.Path,
				}).Error("Panic recovered")

				c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
					"code":     500,
					"message":  "Internal server error",
					"trace_id": c.GetString("trace_id"),
				})
			}
		}()
		c.Next()
	}
}

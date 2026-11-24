package controllers

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
)

// respondError writes {"error": message} with the status. Server errors are
// logged with the underlying error and any extra key/value attributes, while
// the client only ever sees the message.
func respondError(c *gin.Context, status int, message string, err error, attrs ...any) {
	if status >= http.StatusInternalServerError {
		args := append([]any{"method", c.Request.Method, "path", c.FullPath(), "error", err}, attrs...)
		slog.Error(message, args...)
	}
	c.JSON(status, gin.H{"error": message})
}

// respondInvalidBody rejects a request whose body could not be bound.
func respondInvalidBody(c *gin.Context, err error) {
	c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body: " + err.Error()})
}

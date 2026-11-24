package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"
)

// bearerToken returns the token from an "Authorization: Bearer <token>"
// header, or "" when there is none.
func bearerToken(ctx *gin.Context) string {
	header := ctx.GetHeader("Authorization")
	token, found := strings.CutPrefix(header, "Bearer ")
	if !found {
		return ""
	}
	return strings.TrimSpace(token)
}

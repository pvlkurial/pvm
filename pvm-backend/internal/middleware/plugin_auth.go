package middleware

import (
	"example/pvm-backend/internal/models"
	"example/pvm-backend/internal/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

func PluginAuthMiddleware(authService *services.AuthService) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		tokenString := bearerToken(ctx)
		if tokenString == "" {
			ctx.JSON(http.StatusUnauthorized, gin.H{"error": "No authorization header"})
			ctx.Abort()
			return
		}

		user, err := authService.ValidateJWT(tokenString)
		if err != nil {
			ctx.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
			ctx.Abort()
			return
		}

		if user.Role != models.RolePlugin {
			ctx.JSON(http.StatusForbidden, gin.H{"error": "Plugin token required"})
			ctx.Abort()
			return
		}

		ctx.Set("user", user)
		ctx.Next()
	}
}

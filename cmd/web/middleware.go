package main

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/TheBraveByte/goapp-tutorial/modules/auth"
)

func Authorization(tokens *auth.Tokens) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		token, ok := strings.CutPrefix(ctx.GetHeader("Authorization"), "Bearer ")
		if !ok {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": "Sign in first"})
			return
		}
		claims, err := tokens.Parse(token)
		if err != nil {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": "The token is invalid or has expired"})
			return
		}
		ctx.Set("id", claims.Subject)
		ctx.Set("email", claims.Email)
		ctx.Next()
	}
}

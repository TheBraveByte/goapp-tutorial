package main

import (
	"github.com/gin-gonic/gin"

	"github.com/TheBraveByte/goapp-tutorial/handlers"
)

func Routes(r *gin.Engine, g *handlers.GoApp) {
	r.Use(gin.Logger(), gin.Recovery())

	r.GET("/", g.Home)
	r.POST("/sign-up", g.SignUp)
	r.POST("/sign-in", g.SignIn)

	r.Group("/auth", Authorization(g.Tokens)).GET("/dashboard", g.DashBoard)
}

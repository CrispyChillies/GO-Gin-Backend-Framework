package main

import (
	"github.com/CrispyChillies/GO-Gin-Backend-Framework/internals/handlers"
	"github.com/CrispyChillies/GO-Gin-Backend-Framework/internals/middleware"
	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	// PUBLIC route
	r.GET("/public/submissions", handlers.GetPulicSubmissions)

	// PRIVATE route (cần token)
	private := r.Group("/private")
	private.Use(middleware.AuthMiddlewware())
	{
		private.GET("/submissions", handlers.GetPrivateSubmissions)
		private.POST("/submissions", handlers.CreateSubmission)
	}

	r.Run(":8080") // chạy server tại localhost:8080
}

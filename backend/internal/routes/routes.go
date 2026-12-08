package routes

import (
	"infracontrol/backend/internal/handlers"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(router *gin.Engine) {

	api := router.Group("/api/v1")

	api.GET("/health", handlers.HealthCheck)

}

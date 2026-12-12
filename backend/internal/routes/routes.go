package routes

import (
	"infracontrol/backend/internal/handlers"
	"infracontrol/backend/internal/middleware"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func SetupRoutes(router *gin.Engine, db *pgxpool.Pool, jwtSecret string) {
	router.Use(middleware.CORS())

	api := router.Group("/api/v1")

	// Route publique
	api.GET("/health", handlers.HealthCheck)

	// Authentification
	api.POST("/auth/login", handlers.LoginHandler(db, jwtSecret))

	protected := api.Group("")
	protected.Use(middleware.JWTAuth(jwtSecret))
	protected.Use(func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		c.Next()
	})

	protected.GET("/machines", handlers.ListMachines(db))
	protected.POST("/machines", handlers.CreateMachine(db))
	protected.GET("/machines/:id", handlers.GetMachine(db))
	protected.PUT("/machines/:id", handlers.UpdateMachine(db))
	protected.DELETE("/machines/:id", handlers.DeleteMachine(db))
	protected.GET("/metrics/battery", handlers.ListBatteryMeasurements(db))
	protected.POST("/machines/:id/agents", handlers.CreateAgent(db))
	protected.PUT("/agents/:id/approve", handlers.ApproveAgent(db))
	protected.PUT("/agents/:id/revoke", handlers.RevokeAgent(db))
}

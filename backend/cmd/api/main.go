package main

import (
	"log"

	"github.com/gin-gonic/gin"

	"infracontrol/backend/internal/config"
	"infracontrol/backend/internal/database"
	"infracontrol/backend/internal/routes"
)

func main() {

	// Chargement de la configuration
	cfg := config.LoadConfig()

	// Configuration de Gin
	gin.SetMode(cfg.GinMode)

	// Connexion à PostgreSQL
	db, err := database.ConnectDB(cfg)

	if err != nil {
		log.Fatal(err)
	}

	defer db.Close()

	log.Println("Connexion PostgreSQL réussie !")

	// Initialisation du routeur
	router := gin.Default()

	// Configuration des routes
	routes.SetupRoutes(router)

	// Démarrage du serveur
	log.Println("Infracontrol démarre sur le port :", cfg.ServerPort)

	err = router.Run(":" + cfg.ServerPort)

	if err != nil {
		log.Fatal(err)
	}
}

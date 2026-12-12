package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"infracontrol/backend/internal/agenttcp"
	"infracontrol/backend/internal/config"
	"infracontrol/backend/internal/database"
	"infracontrol/backend/internal/routes"
)

func main() {

	// Chargement de la configuration
	cfg := config.LoadConfig()

	if len(cfg.JWTSecret) < 32 {
		log.Fatal("JWT_SECRET absent ou trop court : configure une clé d'au moins 32 caractères.")
	}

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
	routes.SetupRoutes(router, db, cfg.JWTSecret)

	agentTLSConfigured := cfg.AgentTLSCert != "" || cfg.AgentTLSKey != ""
	if cfg.AgentTCPAddr != "" {
		if cfg.AgentTLSCert == "" || cfg.AgentTLSKey == "" {
			log.Fatal("AGENT_TLS_CERT_FILE et AGENT_TLS_KEY_FILE sont requis pour activer le serveur TCP des agents.")
		}
		go func() {
			log.Println("Serveur TCP/TLS des agents sur :", cfg.AgentTCPAddr)
			if err := agenttcp.ListenAndServe(
				context.Background(),
				cfg.AgentTCPAddr,
				cfg.AgentTLSCert,
				cfg.AgentTLSKey,
				agenttcp.PostgresRecorder{DB: db},
			); err != nil {
				log.Fatalf("Serveur TCP/TLS des agents arrêté : %v", err)
			}
		}()
	} else if agentTLSConfigured {
		log.Fatal("AGENT_TCP_ADDR doit être défini avec les chemins du certificat TLS.")
	} else {
		log.Println("Serveur TCP/TLS des agents désactivé : configurez AGENT_TCP_ADDR et les fichiers TLS pour l'activer.")
	}

	server := &http.Server{
		Addr:              ":" + cfg.ServerPort,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Println("Infracontrol démarre sur le port HTTP :", cfg.ServerPort)

	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}

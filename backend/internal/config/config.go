package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	AppEnv     string
	ServerPort string
	GinMode    string

	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	DBSSLMode  string

	JWTSecret    string
	AgentTCPAddr string
	AgentTLSCert string
	AgentTLSKey  string
}

func LoadConfig() *Config {

	// Chargement du fichier .env
	err := godotenv.Load()

	if err != nil {
		log.Println("Fichier .env non trouvé, utilisation des variables système")
	}

	config := &Config{
		AppEnv:     getEnv("APP_ENV", "development"),
		ServerPort: getEnv("SERVER_PORT", "8080"),
		GinMode:    getEnv("GIN_MODE", "debug"),

		DBHost:       getEnv("DB_HOST", "localhost"),
		DBPort:       getEnv("DB_PORT", "5432"),
		DBUser:       getEnv("DB_USER", "postgres"),
		DBPassword:   getEnv("DB_PASSWORD", ""),
		DBName:       getEnv("DB_NAME", "infracontrol"),
		DBSSLMode:    getEnv("DB_SSLMODE", "disable"),
		JWTSecret:    getEnv("JWT_SECRET", ""),
		AgentTCPAddr: getEnv("AGENT_TCP_ADDR", ""),
		AgentTLSCert: getEnv("AGENT_TLS_CERT_FILE", ""),
		AgentTLSKey:  getEnv("AGENT_TLS_KEY_FILE", ""),
	}

	return config
}

// Fonction de récupération des variables
func getEnv(key, fallback string) string {

	value := os.Getenv(key)

	if value == "" {
		return fallback
	}

	return value
}

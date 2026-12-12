package handlers

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

func CreateAgent(db *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		machineID, ok := parseMachineID(c)
		if !ok {
			return
		}

		tokenBytes := make([]byte, 32)
		if _, err := rand.Read(tokenBytes); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Impossible de générer les identifiants de l'agent"})
			return
		}
		token := base64.RawURLEncoding.EncodeToString(tokenBytes)
		tokenHash := sha256.Sum256([]byte(token))

		var agentID string
		err := db.QueryRow(
			c.Request.Context(),
			`INSERT INTO agents (id, machine_id, status, token_hash)
			 SELECT gen_random_uuid(), id, 'pending', $2
			 FROM machines
			 WHERE id = $1
			 RETURNING id::text`,
			machineID,
			hex.EncodeToString(tokenHash[:]),
		).Scan(&agentID)
		if errors.Is(err, pgx.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Machine introuvable"})
			return
		}
		if err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23505" {
				c.JSON(http.StatusConflict, gin.H{"status": "error", "message": "Cette machine possède déjà un agent actif"})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Impossible d'enregistrer l'agent"})
			return
		}

		c.Header("Cache-Control", "no-store")
		c.JSON(http.StatusCreated, gin.H{
			"status":       "success",
			"agent_id":     agentID,
			"status_agent": "pending",
			"token":        token,
			"message":      "Conservez ce token : il ne sera plus affiché.",
		})
	}
}

func ApproveAgent(db *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		agentID := c.Param("id")
		if !validUUID(agentID) {
			c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Identifiant d'agent invalide"})
			return
		}

		userID, err := strconv.ParseInt(c.GetString("user_id"), 10, 64)
		if err != nil || userID < 1 {
			c.JSON(http.StatusUnauthorized, gin.H{"status": "error", "message": "Identifiant utilisateur invalide"})
			return
		}

		result, err := db.Exec(
			c.Request.Context(),
			`UPDATE agents
			 SET status = 'approved', approved_at = NOW(), approved_by = $2
			 WHERE id = $1 AND status = 'pending' AND token_hash IS NOT NULL`,
			agentID,
			userID,
		)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Impossible d'approuver l'agent"})
			return
		}
		if result.RowsAffected() == 0 {
			c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Agent en attente introuvable"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"status": "success", "message": "Agent approuvé"})
	}
}

func RevokeAgent(db *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		agentID := c.Param("id")
		if !validUUID(agentID) {
			c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Identifiant d'agent invalide"})
			return
		}

		result, err := db.Exec(
			c.Request.Context(),
			`UPDATE agents SET status = 'revoked'
			 WHERE id = $1 AND status IN ('pending', 'approved')`,
			agentID,
		)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Impossible de révoquer l'agent"})
			return
		}
		if result.RowsAffected() == 0 {
			c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Agent actif introuvable"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"status": "success", "message": "Agent révoqué"})
	}
}

func validUUID(value string) bool {
	if len(value) != 36 || value[8] != '-' || value[13] != '-' || value[18] != '-' || value[23] != '-' {
		return false
	}
	_, err := hex.DecodeString(strings.ReplaceAll(value, "-", ""))
	return err == nil
}

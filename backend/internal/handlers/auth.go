package handlers

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type JWTClaims struct {
	Username string `json:"username"`
	jwt.RegisteredClaims
}

func LoginHandler(db *pgxpool.Pool, jwtSecret string) gin.HandlerFunc {
	return func(c *gin.Context) {

		var request LoginRequest

		// Vérifier les données reçues
		if err := c.ShouldBindJSON(&request); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"status":  "error",
				"message": "Identifiants manquants ou invalides",
			})
			return
		}

		// Rechercher l'administrateur dans PostgreSQL
		var (
			userID       int64
			username     string
			passwordHash string
			isActive     bool
		)

		err := db.QueryRow(
			c.Request.Context(),
			`SELECT id, username, password_hash, is_active
			 FROM users
			 WHERE username = $1`,
			request.Username,
		).Scan(&userID, &username, &passwordHash, &isActive)

		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				c.JSON(http.StatusUnauthorized, gin.H{
					"status":  "error",
					"message": "Identifiants incorrects",
				})
				return
			}

			c.JSON(http.StatusInternalServerError, gin.H{
				"status":  "error",
				"message": "Erreur lors de la vérification du compte",
			})
			return
		}

		// Vérifier si le compte est actif
		if !isActive {
			c.JSON(http.StatusForbidden, gin.H{
				"status":  "error",
				"message": "Compte désactivé",
			})
			return
		}

		// Comparer le mot de passe avec le hash bcrypt
		err = bcrypt.CompareHashAndPassword(
			[]byte(passwordHash),
			[]byte(request.Password),
		)

		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"status":  "error",
				"message": "Identifiants incorrects",
			})
			return
		}

		// Préparer les informations du JWT
		claims := JWTClaims{
			Username: username,
			RegisteredClaims: jwt.RegisteredClaims{
				Subject:   strconv.FormatInt(userID, 10),
				IssuedAt:  jwt.NewNumericDate(time.Now()),
				ExpiresAt: jwt.NewNumericDate(time.Now().Add(8 * time.Hour)),
			},
		}

		// Générer le token
		token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

		tokenString, err := token.SignedString([]byte(jwtSecret))
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"status":  "error",
				"message": "Impossible de générer le token",
			})
			return
		}

		// Retourner le token au frontend
		c.Header("Cache-Control", "no-store")
		c.JSON(http.StatusOK, gin.H{
			"status":  "success",
			"message": "Connexion réussie",
			"token":   tokenString,
			"user": gin.H{
				"id":       userID,
				"username": username,
			},
		})
	}
}

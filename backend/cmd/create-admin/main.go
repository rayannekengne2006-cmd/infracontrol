package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"
	"golang.org/x/term"

	"infracontrol/backend/internal/config"
	"infracontrol/backend/internal/database"
)

func main() {
	// Charger la configuration
	cfg := config.LoadConfig()

	// Connexion à PostgreSQL
	db, err := database.ConnectDB(cfg)
	if err != nil {
		fmt.Println("Erreur de connexion :", err)
		return
	}
	defer db.Close()

	reader := bufio.NewReader(os.Stdin)

	fmt.Println("================================")
	fmt.Println(" INITIALISATION ADMIN INFRACONTROL")
	fmt.Println("================================")

	// Demander le nom d'utilisateur
	fmt.Print("Nom d'utilisateur : ")

	username, err := reader.ReadString('\n')
	if err != nil {
		fmt.Println("Erreur de lecture :", err)
		return
	}

	username = strings.TrimSpace(username)

	if username == "" {
		fmt.Println("Le nom d'utilisateur est obligatoire.")
		return
	}

	// Demander le mot de passe
	fmt.Print("Mot de passe : ")

	password, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Println()

	if err != nil {
		fmt.Println("Erreur de lecture du mot de passe :", err)
		return
	}

	if len(password) < 12 {
		fmt.Println("Le mot de passe doit contenir au moins 12 caractères.")
		return
	}

	if len(password) > 72 {
		fmt.Println("Le mot de passe ne doit pas dépasser 72 octets.")
		return
	}

	// Confirmation du mot de passe
	fmt.Print("Confirmer le mot de passe : ")

	confirmation, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Println()

	if err != nil {
		fmt.Println("Erreur de confirmation :", err)
		return
	}

	if string(password) != string(confirmation) {
		fmt.Println("Les mots de passe ne correspondent pas.")
		return
	}

	// Générer le hash bcrypt
	passwordHash, err := bcrypt.GenerateFromPassword(password, bcrypt.DefaultCost)
	if err != nil {
		fmt.Println("Erreur de génération du hash :", err)
		return
	}
	// Créer un contexte après la saisie des informations
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Démarrer une transaction
	tx, err := db.Begin(ctx)
	if err != nil {
		fmt.Println("Impossible de démarrer la transaction :", err)
		return
	}
	defer tx.Rollback(ctx)

	// Empêcher deux initialisations simultanées
	_, err = tx.Exec(ctx, "LOCK TABLE users IN EXCLUSIVE MODE")
	if err != nil {
		fmt.Println("Erreur de verrouillage :", err)
		return
	}

	// Vérifier si un compte existe déjà
	var count int

	err = tx.QueryRow(ctx, "SELECT COUNT(*) FROM users").Scan(&count)
	if err != nil {
		fmt.Println("Erreur de vérification :", err)
		return
	}

	if count > 0 {
		fmt.Println("Un compte existe déjà. Initialisation refusée.")
		return
	}

	// Insérer le compte administrateur
	var adminID int64

	err = tx.QueryRow(
		ctx,
		`INSERT INTO users (username, password_hash, is_active)
		 VALUES ($1, $2, TRUE)
		 RETURNING id`,
		username,
		string(passwordHash),
	).Scan(&adminID)

	if err != nil {
		if err == pgx.ErrNoRows {
			fmt.Println("Aucun administrateur créé.")
		} else {
			fmt.Println("Erreur lors de la création :", err)
		}
		return
	}

	// Valider la transaction
	err = tx.Commit(ctx)
	if err != nil {
		fmt.Println("Erreur de validation :", err)
		return
	}

	fmt.Println()
	fmt.Println("================================")
	fmt.Println("Administrateur créé avec succès !")
	fmt.Println("Identifiant :", username)
	fmt.Println("ID :", adminID)
	fmt.Println("================================")
}

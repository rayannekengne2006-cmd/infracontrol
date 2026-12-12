package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
	"golang.org/x/term"

	"infracontrol/backend/internal/config"
	"infracontrol/backend/internal/database"
)

type account struct {
	id       int64
	username string
	isActive bool
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "Réinitialisation impossible :", err)
		os.Exit(1)
	}
}

func run() error {
	db, err := database.ConnectDB(config.LoadConfig())
	if err != nil {
		return fmt.Errorf("connexion à PostgreSQL : %w", err)
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	accounts, err := listAccounts(ctx, db)
	if err != nil {
		return err
	}
	if len(accounts) == 0 {
		return errors.New("aucun compte utilisateur n'existe dans la base")
	}

	fmt.Println("Comptes existants :")
	for _, user := range accounts {
		status := "actif"
		if !user.isActive {
			status = "désactivé"
		}
		fmt.Printf("- %s (%s)\n", user.username, status)
	}

	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Nom d'utilisateur à réinitialiser : ")
	username, err := reader.ReadString('\n')
	if err != nil {
		return fmt.Errorf("lecture du nom d'utilisateur : %w", err)
	}
	username = strings.TrimSpace(username)

	var selected *account
	for i := range accounts {
		if accounts[i].username == username {
			selected = &accounts[i]
			break
		}
	}
	if selected == nil {
		return errors.New("nom d'utilisateur introuvable")
	}
	if !selected.isActive {
		return errors.New("ce compte est désactivé ; le mot de passe n'a pas été modifié")
	}

	fmt.Print("Nouveau mot de passe (12 caractères minimum) : ")
	password, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Println()
	if err != nil {
		return fmt.Errorf("lecture du nouveau mot de passe : %w", err)
	}
	if len(password) < 12 {
		return errors.New("le mot de passe doit contenir au moins 12 caractères")
	}
	if len(password) > 72 {
		return errors.New("le mot de passe ne doit pas dépasser 72 octets")
	}

	fmt.Print("Confirmer le nouveau mot de passe : ")
	confirmation, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Println()
	if err != nil {
		return fmt.Errorf("lecture de la confirmation : %w", err)
	}
	if string(password) != string(confirmation) {
		return errors.New("les mots de passe ne correspondent pas")
	}

	passwordHash, err := bcrypt.GenerateFromPassword(password, bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("hachage du nouveau mot de passe : %w", err)
	}

	result, err := db.Exec(
		ctx,
		`UPDATE users SET password_hash = $1 WHERE id = $2 AND is_active = TRUE`,
		string(passwordHash),
		selected.id,
	)
	if err != nil {
		return fmt.Errorf("mise à jour du mot de passe : %w", err)
	}
	if result.RowsAffected() != 1 {
		return errors.New("le compte n'a pas été modifié ; vérifie qu'il est toujours actif")
	}

	fmt.Printf("Mot de passe réinitialisé pour %s.\n", selected.username)
	return nil
}

func listAccounts(ctx context.Context, db *pgxpool.Pool) ([]account, error) {
	rows, err := db.Query(ctx, `SELECT id, username, is_active FROM users ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("lecture des comptes : %w", err)
	}
	defer rows.Close()

	accounts := make([]account, 0)
	for rows.Next() {
		var user account
		if err := rows.Scan(&user.id, &user.username, &user.isActive); err != nil {
			return nil, fmt.Errorf("lecture d'un compte : %w", err)
		}
		accounts = append(accounts, user)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("lecture des comptes : %w", err)
	}
	return accounts, nil
}

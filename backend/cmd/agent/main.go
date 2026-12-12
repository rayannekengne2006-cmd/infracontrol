package main

import (
	"context"
	"errors"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"infracontrol/backend/internal/agentstate"
	"infracontrol/backend/internal/agenttcp"
	"infracontrol/backend/internal/battery"
)

func main() {
	state, err := agentstate.LoadOrCreate()
	if err != nil {
		log.Fatal(err)
	}
	hostname, err := os.Hostname()
	if err != nil {
		log.Fatalf("Impossible de lire le nom de la machine : %v", err)
	}
	if _, err := battery.ReadPercent(); err != nil {
		if errors.Is(err, battery.ErrUnavailable) {
			log.Println("Aucune batterie détectée ; l'agent ne s'enrôle pas.")
			return
		}
		log.Fatalf("Impossible de lire la batterie : %v", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	log.Printf("Agent batterie démarré ; serveur %s, envoi toutes les 60s.", serverAddress)
	for {
		enrollCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
		err := agenttcp.Enroll(enrollCtx, serverAddress, serverCA, state.AgentID, state.Token, hostname)
		cancel()
		if err == nil {
			log.Println("Agent enrôlé.")
			break
		}
		log.Printf("Enrôlement impossible, nouvel essai dans 15s : %v", err)
		select {
		case <-ctx.Done():
			log.Println("Arrêt de l'agent batterie.")
			return
		case <-time.After(15 * time.Second):
		}
	}

	ticker := time.NewTicker(60 * time.Second)
	defer ticker.Stop()

	for {
		reportBattery(ctx, state.AgentID, state.Token)

		select {
		case <-ctx.Done():
			log.Println("Arrêt de l'agent batterie.")
			return
		case <-ticker.C:
		}
	}
}

func reportBattery(ctx context.Context, agentID, token string) {
	percent, err := battery.ReadPercent()
	if err != nil {
		if errors.Is(err, battery.ErrUnavailable) {
			log.Println("Aucune batterie détectée ; mesure ignorée.")
			return
		}
		log.Printf("Lecture de la batterie impossible : %v", err)
		return
	}

	sendCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if err := agenttcp.SendBattery(sendCtx, serverAddress, serverCA, agentID, token, percent); err != nil {
		log.Printf("Envoi du niveau de batterie impossible : %v", err)
		return
	}
	log.Printf("Niveau de batterie transmis : %d%%.", percent)
}

func init() {
	log.SetFlags(log.Ldate | log.Ltime | log.LUTC)
}

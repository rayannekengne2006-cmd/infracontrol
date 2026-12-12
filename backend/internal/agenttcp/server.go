package agenttcp

import (
	"context"
	"crypto/sha256"
	"crypto/tls"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"sync"
	"time"
)

var ErrUnauthorized = errors.New("agent is not approved or token is invalid")

type BatteryRecorder interface {
	Enroll(context.Context, string, string, string) error
	RecordBattery(context.Context, string, string, int) error
}

func ListenAndServe(ctx context.Context, address, certFile, keyFile string, recorder BatteryRecorder) error {
	certificate, err := tls.LoadX509KeyPair(certFile, keyFile)
	if err != nil {
		return fmt.Errorf("load agent TCP TLS certificate: %w", err)
	}

	listener, err := tls.Listen("tcp", address, &tls.Config{
		MinVersion:   tls.VersionTLS12,
		Certificates: []tls.Certificate{certificate},
	})
	if err != nil {
		return fmt.Errorf("listen for agent TCP connections: %w", err)
	}
	defer listener.Close()

	go func() {
		<-ctx.Done()
		_ = listener.Close()
	}()

	const maxConcurrentConnections = 64
	semaphore := make(chan struct{}, maxConcurrentConnections)
	var workers sync.WaitGroup

	for {
		conn, err := listener.Accept()
		if err != nil {
			if ctx.Err() != nil {
				workers.Wait()
				return nil
			}
			return fmt.Errorf("accept agent TCP connection: %w", err)
		}

		select {
		case semaphore <- struct{}{}:
			workers.Add(1)
			go func() {
				defer workers.Done()
				defer func() { <-semaphore }()
				handleConnection(conn, recorder)
			}()
		default:
			_ = conn.Close()
		}
	}
}

func handleConnection(conn net.Conn, recorder BatteryRecorder) {
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(10 * time.Second))

	message, err := readMessage(conn)
	if err != nil {
		_ = writeMessage(conn, Response{Error: "invalid report"})
		return
	}

	tokenHash := sha256.Sum256([]byte(message.Token))
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	tokenHashString := hex.EncodeToString(tokenHash[:])
	switch message.Type {
	case MessageEnroll:
		err = recorder.Enroll(ctx, message.AgentID, tokenHashString, message.Hostname)
	case MessageBattery:
		err = recorder.RecordBattery(ctx, message.AgentID, tokenHashString, *message.BatteryPercent)
	}
	if err != nil {
		if errors.Is(err, ErrUnauthorized) {
			_ = writeMessage(conn, Response{Error: "agent identity is not authorized"})
			return
		}
		log.Printf("agent battery report failed: %v", err)
		_ = writeMessage(conn, Response{Error: "could not process agent message"})
		return
	}

	if err := writeMessage(conn, Response{OK: true}); err != nil && !errors.Is(err, io.EOF) {
		log.Printf("write agent TCP response failed: %v", err)
	}
}

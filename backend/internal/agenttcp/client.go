package agenttcp

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"time"
)

func Enroll(ctx context.Context, address string, caPEM []byte, agentID, token, hostname string) error {
	return sendMessage(ctx, address, caPEM, Message{
		Version:  protocolVersion,
		Type:     MessageEnroll,
		AgentID:  agentID,
		Token:    token,
		Hostname: hostname,
	})
}

func SendBattery(ctx context.Context, address string, caPEM []byte, agentID, token string, percent int) error {
	if percent < 0 || percent > 100 {
		return fmt.Errorf("battery percentage must be between 0 and 100")
	}
	return sendMessage(ctx, address, caPEM, Message{
		Version:        protocolVersion,
		Type:           MessageBattery,
		AgentID:        agentID,
		Token:          token,
		BatteryPercent: &percent,
	})
}

func sendMessage(ctx context.Context, address string, caPEM []byte, message Message) error {
	tlsConfig := &tls.Config{MinVersion: tls.VersionTLS12}
	if bytes.Contains(caPEM, []byte("-----BEGIN CERTIFICATE-----")) {
		roots := x509.NewCertPool()
		if !roots.AppendCertsFromPEM(caPEM) {
			return fmt.Errorf("embedded agent server CA is invalid")
		}
		tlsConfig.RootCAs = roots
	}

	dialer := &tls.Dialer{
		NetDialer: &net.Dialer{Timeout: 10 * time.Second},
		Config:    tlsConfig,
	}
	conn, err := dialer.DialContext(ctx, "tcp", address)
	if err != nil {
		return fmt.Errorf("connect to agent TCP server: %w", err)
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(10 * time.Second))

	if err := writeMessage(conn, message); err != nil {
		return fmt.Errorf("send agent message: %w", err)
	}

	var header [4]byte
	if _, err := io.ReadFull(conn, header[:]); err != nil {
		return fmt.Errorf("read agent response: %w", err)
	}
	size := binary.BigEndian.Uint32(header[:])
	if size == 0 || size > maxMessageSize {
		return fmt.Errorf("invalid agent response size")
	}

	payload := make([]byte, size)
	if _, err := io.ReadFull(conn, payload); err != nil {
		return fmt.Errorf("read agent response: %w", err)
	}

	var response Response
	if err := json.Unmarshal(payload, &response); err != nil {
		return fmt.Errorf("decode agent response: %w", err)
	}
	if !response.OK {
		if response.Error == "" {
			response.Error = "agent server rejected the report"
		}
		return fmt.Errorf("%s", response.Error)
	}
	return nil
}

package agenttcp

import (
	"net"
	"testing"
)

func TestBatteryReportProtocol(t *testing.T) {
	server, client := net.Pipe()
	defer server.Close()
	defer client.Close()

	writeErr := make(chan error, 1)
	go func() {
		percent := 73
		writeErr <- writeMessage(client, Message{
			Version:        protocolVersion,
			Type:           MessageBattery,
			AgentID:        "123e4567-e89b-42d3-a456-426614174000",
			Token:          "agent-token-that-is-at-least-32-bytes-long",
			BatteryPercent: &percent,
		})
	}()

	report, err := readMessage(server)
	if err != nil {
		t.Fatal(err)
	}
	if err := <-writeErr; err != nil {
		t.Fatal(err)
	}
	if report.BatteryPercent == nil || *report.BatteryPercent != 73 || report.Type != MessageBattery {
		t.Fatalf("unexpected report: %+v", report)
	}
}

func TestEnrollmentProtocol(t *testing.T) {
	server, client := net.Pipe()
	defer server.Close()
	defer client.Close()

	writeErr := make(chan error, 1)
	go func() {
		writeErr <- writeMessage(client, Message{
			Version:  protocolVersion,
			Type:     MessageEnroll,
			AgentID:  "123e4567-e89b-42d3-a456-426614174000",
			Token:    "agent-token-that-is-at-least-32-bytes-long",
			Hostname: "CLIENT-01",
		})
	}()

	message, err := readMessage(server)
	if err != nil {
		t.Fatal(err)
	}
	if err := <-writeErr; err != nil {
		t.Fatal(err)
	}
	if message.Type != MessageEnroll || message.Hostname != "CLIENT-01" {
		t.Fatalf("unexpected enrollment: %+v", message)
	}
}

func TestReadMessageRejectsOutOfRangeBattery(t *testing.T) {
	server, client := net.Pipe()
	defer server.Close()
	defer client.Close()

	writeErr := make(chan error, 1)
	go func() {
		percent := 101
		writeErr <- writeMessage(client, Message{
			Version:        protocolVersion,
			Type:           MessageBattery,
			AgentID:        "123e4567-e89b-42d3-a456-426614174000",
			Token:          "agent-token-that-is-at-least-32-bytes-long",
			BatteryPercent: &percent,
		})
	}()

	if _, err := readMessage(server); err == nil {
		t.Fatal("expected out-of-range battery percentage to be rejected")
	}
	if err := <-writeErr; err != nil {
		t.Fatal(err)
	}
}

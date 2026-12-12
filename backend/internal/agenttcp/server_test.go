package agenttcp

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net"
	"testing"
)

type fakeRecorder struct {
	enrolledAgentID string
	enrolledHash    string
	hostname        string
	batteryAgentID  string
	batteryHash     string
	batteryPercent  int
}

func (recorder *fakeRecorder) Enroll(_ context.Context, agentID, tokenHash, hostname string) error {
	recorder.enrolledAgentID = agentID
	recorder.enrolledHash = tokenHash
	recorder.hostname = hostname
	return nil
}

func (recorder *fakeRecorder) RecordBattery(_ context.Context, agentID, tokenHash string, percent int) error {
	recorder.batteryAgentID = agentID
	recorder.batteryHash = tokenHash
	recorder.batteryPercent = percent
	return nil
}

func TestHandleConnectionEnrollsAgent(t *testing.T) {
	recorder := &fakeRecorder{}
	server, client := net.Pipe()
	defer client.Close()
	go handleConnection(server, recorder)

	message := Message{
		Version:  protocolVersion,
		Type:     MessageEnroll,
		AgentID:  "123e4567-e89b-42d3-a456-426614174000",
		Token:    "agent-token-that-is-at-least-32-bytes-long",
		Hostname: "CLIENT-01",
	}
	if err := writeMessage(client, message); err != nil {
		t.Fatal(err)
	}
	response := readTestResponse(t, client)
	if !response.OK {
		t.Fatalf("expected enrollment to be accepted, got %q", response.Error)
	}

	tokenHash := sha256.Sum256([]byte(message.Token))
	if recorder.enrolledAgentID != message.AgentID ||
		recorder.enrolledHash != hex.EncodeToString(tokenHash[:]) ||
		recorder.hostname != message.Hostname {
		t.Fatalf("unexpected enrollment data: %+v", recorder)
	}
}

func TestHandleConnectionRecordsBattery(t *testing.T) {
	percent := 81
	message := Message{
		Version:        protocolVersion,
		Type:           MessageBattery,
		AgentID:        "123e4567-e89b-42d3-a456-426614174000",
		Token:          "agent-token-that-is-at-least-32-bytes-long",
		BatteryPercent: &percent,
	}
	recorder := &fakeRecorder{}
	server, client := net.Pipe()
	defer client.Close()
	go handleConnection(server, recorder)

	if err := writeMessage(client, message); err != nil {
		t.Fatal(err)
	}
	response := readTestResponse(t, client)
	if !response.OK {
		t.Fatalf("expected battery report to be accepted, got %q", response.Error)
	}

	tokenHash := sha256.Sum256([]byte(message.Token))
	if recorder.batteryAgentID != message.AgentID ||
		recorder.batteryHash != hex.EncodeToString(tokenHash[:]) ||
		recorder.batteryPercent != percent {
		t.Fatalf("unexpected battery data: %+v", recorder)
	}
}

func readTestResponse(t *testing.T, reader io.Reader) Response {
	t.Helper()
	var header [4]byte
	if _, err := io.ReadFull(reader, header[:]); err != nil {
		t.Fatal(err)
	}
	size := int(header[0])<<24 | int(header[1])<<16 | int(header[2])<<8 | int(header[3])
	payload := make([]byte, size)
	if _, err := io.ReadFull(reader, payload); err != nil {
		t.Fatal(err)
	}
	var response Response
	if err := json.Unmarshal(payload, &response); err != nil {
		t.Fatal(err)
	}
	return response
}

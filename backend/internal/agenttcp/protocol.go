package agenttcp

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

const (
	protocolVersion = 1
	maxMessageSize  = 4096
)

const (
	MessageEnroll  = "enroll"
	MessageBattery = "battery"
)

type Message struct {
	Version        int    `json:"version"`
	Type           string `json:"type"`
	AgentID        string `json:"agent_id"`
	Token          string `json:"token"`
	Hostname       string `json:"hostname,omitempty"`
	BatteryPercent *int   `json:"battery_percent,omitempty"`
}

type Response struct {
	OK    bool   `json:"ok"`
	Error string `json:"error,omitempty"`
}

func readMessage(reader io.Reader) (Message, error) {
	var message Message

	var header [4]byte
	if _, err := io.ReadFull(reader, header[:]); err != nil {
		return message, err
	}

	size := binary.BigEndian.Uint32(header[:])
	if size == 0 || size > maxMessageSize {
		return message, fmt.Errorf("invalid message size")
	}

	payload := make([]byte, size)
	if _, err := io.ReadFull(reader, payload); err != nil {
		return message, err
	}

	decoder := json.NewDecoder(bytes.NewReader(payload))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&message); err != nil {
		return message, fmt.Errorf("invalid JSON message: %w", err)
	}
	if err := decoder.Decode(new(interface{})); err != io.EOF {
		return message, fmt.Errorf("invalid trailing data")
	}
	if message.Version != protocolVersion {
		return message, fmt.Errorf("unsupported protocol version")
	}
	if !validAgentID(message.AgentID) || len(message.Token) < 32 || len(message.Token) > 128 {
		return message, fmt.Errorf("invalid agent identity")
	}
	switch message.Type {
	case MessageEnroll:
		message.Hostname = strings.TrimSpace(message.Hostname)
		if message.Hostname == "" || len(message.Hostname) > 253 || message.BatteryPercent != nil {
			return message, fmt.Errorf("invalid enrollment message")
		}
	case MessageBattery:
		if message.Hostname != "" || message.BatteryPercent == nil ||
			*message.BatteryPercent < 0 || *message.BatteryPercent > 100 {
			return message, fmt.Errorf("invalid battery message")
		}
	default:
		return message, fmt.Errorf("unsupported message type")
	}

	return message, nil
}

func validAgentID(value string) bool {
	if len(value) != 36 || value[8] != '-' || value[13] != '-' || value[18] != '-' || value[23] != '-' {
		return false
	}
	_, err := hex.DecodeString(strings.ReplaceAll(value, "-", ""))
	return err == nil
}

func writeMessage(writer io.Writer, value interface{}) error {
	payload, err := json.Marshal(value)
	if err != nil {
		return err
	}
	if len(payload) == 0 || len(payload) > maxMessageSize {
		return fmt.Errorf("invalid message size")
	}

	var header [4]byte
	binary.BigEndian.PutUint32(header[:], uint32(len(payload)))
	if err := writeAll(writer, header[:]); err != nil {
		return err
	}
	return writeAll(writer, payload)
}

func writeAll(writer io.Writer, data []byte) error {
	for len(data) > 0 {
		written, err := writer.Write(data)
		if err != nil {
			return err
		}
		if written == 0 {
			return io.ErrShortWrite
		}
		data = data[written:]
	}
	return nil
}

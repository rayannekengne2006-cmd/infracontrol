package agentstate

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type State struct {
	AgentID string `json:"agent_id"`
	Token   string `json:"token"`
}

func LoadOrCreate() (State, error) {
	directory, err := os.UserCacheDir()
	if err != nil {
		return State{}, fmt.Errorf("resolve local agent state directory: %w", err)
	}
	directory = filepath.Join(directory, "Infracontrol")
	if err := os.MkdirAll(directory, 0700); err != nil {
		return State{}, fmt.Errorf("create local agent state directory: %w", err)
	}
	path := filepath.Join(directory, "agent.json")

	data, err := os.ReadFile(path)
	if err == nil {
		var state State
		if err := json.Unmarshal(data, &state); err != nil {
			return State{}, fmt.Errorf("decode local agent state: %w", err)
		}
		if !validState(state) {
			return State{}, fmt.Errorf("local agent state is incomplete or invalid")
		}
		return state, nil
	}
	if !os.IsNotExist(err) {
		return State{}, fmt.Errorf("read local agent state: %w", err)
	}

	state, err := newState()
	if err != nil {
		return State{}, err
	}
	data, err = json.Marshal(state)
	if err != nil {
		return State{}, fmt.Errorf("encode local agent state: %w", err)
	}

	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if os.IsExist(err) {
		return LoadOrCreate()
	}
	if err != nil {
		return State{}, fmt.Errorf("create local agent state: %w", err)
	}
	if _, err := file.Write(data); err != nil {
		_ = file.Close()
		_ = os.Remove(path)
		return State{}, fmt.Errorf("write local agent state: %w", err)
	}
	if err := file.Close(); err != nil {
		return State{}, fmt.Errorf("close local agent state: %w", err)
	}

	return state, nil
}

func newState() (State, error) {
	var id [16]byte
	if _, err := rand.Read(id[:]); err != nil {
		return State{}, fmt.Errorf("generate agent identity: %w", err)
	}
	id[6] = (id[6] & 0x0f) | 0x40
	id[8] = (id[8] & 0x3f) | 0x80

	tokenBytes := make([]byte, 32)
	if _, err := rand.Read(tokenBytes); err != nil {
		return State{}, fmt.Errorf("generate agent token: %w", err)
	}

	encodedID := hex.EncodeToString(id[:])
	return State{
		AgentID: fmt.Sprintf("%s-%s-%s-%s-%s",
			encodedID[0:8],
			encodedID[8:12],
			encodedID[12:16],
			encodedID[16:20],
			encodedID[20:32],
		),
		Token: base64.RawURLEncoding.EncodeToString(tokenBytes),
	}, nil
}

func validState(state State) bool {
	if len(state.AgentID) != 36 || len(state.Token) < 32 {
		return false
	}
	for _, index := range []int{8, 13, 18, 23} {
		if state.AgentID[index] != '-' {
			return false
		}
	}
	_, err := hex.DecodeString(state.AgentID[:8] + state.AgentID[9:13] + state.AgentID[14:18] + state.AgentID[19:23] + state.AgentID[24:])
	return err == nil
}

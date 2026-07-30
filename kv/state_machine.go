package kv

import (
	"errors"
	"fmt"
	"sync"
)

type Operation string

const (
	Put    Operation = "put"
	Delete Operation = "delete"
)

var (
	ErrEmptyKey         = errors.New("key must not be empty")
	ErrUnknownOperation = errors.New("unknown operation")
)

// Command is the deterministic unit replicated through the Raft log.
type Command struct {
	Operation Operation `json:"operation"`
	Key       string    `json:"key"`
	Value     string    `json:"value,omitempty"`
}

// StateMachine is an in-memory KV store. Persistence is outside the MVP scope.
type StateMachine struct {
	mu   sync.RWMutex
	data map[string]string
}

func NewStateMachine() *StateMachine {
	return &StateMachine{data: make(map[string]string)}
}

func (s *StateMachine) Apply(command Command) error {
	if command.Key == "" {
		return ErrEmptyKey
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	switch command.Operation {
	case Put:
		s.data[command.Key] = command.Value
	case Delete:
		delete(s.data, command.Key)
	default:
		return fmt.Errorf("%w: %q", ErrUnknownOperation, command.Operation)
	}
	return nil
}

func (s *StateMachine) Get(key string) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	value, ok := s.data[key]
	return value, ok
}

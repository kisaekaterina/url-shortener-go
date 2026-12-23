package storage

import (
	"crypto/rand"
	"encoding/hex"
	"sync"
)

// Link holds the original address and its short identifier.
type Link struct {
	ID       string
	Original string
}

type Memory struct {
	mu      sync.RWMutex
	links   map[string]string
	byUser  map[string][]Link
}

func New() *Memory {
	return &Memory{
		links: make(map[string]string),
		byUser: make(map[string][]Link),
	}
}

// Add generates a random ID and checks it for collisions under a lock.
func (m *Memory) Add(user, original string) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for {
		var bytes [6]byte
		if _, err := rand.Read(bytes[:]); err != nil {
			return "", err
		}
		id := hex.EncodeToString(bytes[:])
		if _, exists := m.links[id]; exists {
			continue
		}
		m.links[id] = original
		m.byUser[user] = append(m.byUser[user], Link{ID: id, Original: original})
		return id, nil
	}
}

func (m *Memory) Get(id string) (string, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	original, ok := m.links[id]
	return original, ok
}

func (m *Memory) List(user string) []Link {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return append([]Link(nil), m.byUser[user]...)
}

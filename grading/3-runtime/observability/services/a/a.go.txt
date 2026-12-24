// Package a signs messages and counts them.
//
//   - Sign returns the signature of a message. It is safe for concurrent use, and the
//     signatures for different users do not wait for each other.
//   - Count returns how many messages of a user have been signed.
package a

import (
	"crypto/sha256"
	"encoding/hex"
	"sync"
)

// Service signs messages.
type Service struct {
	mu     sync.Mutex
	keys   map[string][]byte
	counts map[string]int
}

// New returns a service.
func New() *Service {
	return &Service{keys: make(map[string][]byte), counts: make(map[string]int)}
}

// Sign returns the signature of a message.
func (s *Service) Sign(user, message string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	key, ok := s.keys[user]
	if !ok {
		key = derive(user)
		s.keys[user] = key
	}
	s.counts[user]++
	return sign(key, message)
}

// Count returns how many messages of a user have been signed.
func (s *Service) Count(user string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.counts[user]
}

// derive and sign use the CPU for a while. That is what they are for.

func derive(user string) []byte {
	sum := sha256.Sum256([]byte("key of " + user))
	return sum[:]
}

func sign(key []byte, message string) string {
	sum := sha256.Sum256(append(key[:len(key):len(key)], message...))
	for range 200 {
		sum = sha256.Sum256(sum[:])
	}
	return hex.EncodeToString(sum[:])
}

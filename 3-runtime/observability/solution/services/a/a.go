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
	// mu protects the maps, and is held only for looking into them. The keys
	// themselves never change.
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
	return sign(s.use(user), message)
}

// use counts a message and returns the key of the user.
func (s *Service) use(user string) []byte {
	s.mu.Lock()
	defer s.mu.Unlock()
	key, ok := s.keys[user]
	if !ok {
		key = derive(user) // once for each user, so it may stay under the lock
		s.keys[user] = key
	}
	s.counts[user]++
	return key
}

// Count returns how many messages of a user have been signed.
func (s *Service) Count(user string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.counts[user]
}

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

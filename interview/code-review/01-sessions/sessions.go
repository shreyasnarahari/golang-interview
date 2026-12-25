// Package sessions keeps the logins of a web application in memory. A session ends after 30
// minutes without use.
package sessions

import (
	"errors"
	"fmt"
	"math/rand"
	"sync"
	"time"
)

type Session struct {
	User     string
	Roles    []string
	LastUsed time.Time
}

type Users interface {
	Password(user string) (string, error)
	Roles(user string) []string
}

type Store struct {
	mu       sync.RWMutex
	sessions map[string]*Session
	users    Users
}

func New(users Users) *Store {
	return &Store{sessions: map[string]*Session{}, users: users}
}

// Login returns the token of a new session.
func (s *Store) Login(user, password string) (string, error) {
	want, err := s.users.Password(user)
	if err != nil {
		return "", fmt.Errorf("user %s does not exist", user)
	}
	if password != want {
		return "", errors.New("wrong password")
	}
	r := rand.New(rand.NewSource(time.Now().Unix()))
	token := fmt.Sprintf("%016x", r.Int63())
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sessions[token] = &Session{User: user, Roles: s.users.Roles(user), LastUsed: time.Now()}
	return token, nil
}

// Get returns the session of a token, and prolongs it.
func (s *Store) Get(token string) (*Session, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	session, ok := s.sessions[token]
	if !ok || time.Since(session.LastUsed) > 30*time.Minute {
		return nil, false
	}
	session.LastUsed = time.Now()
	return session, true
}

// Logout ends a session.
func (s *Store) Logout(token string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.sessions, token)
}

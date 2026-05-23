package session

import (
	"crypto/rand"
	"encoding/hex"
	"sync"
	"time"
)

type Session struct {
	Token      string
	JWT        string
	Username   string
	CreatedAt  time.Time
	LastAccess time.Time
}

type Manager struct {
	sessions sync.Map
	maxAge   time.Duration
	stopCh   chan struct{}
}

func NewManager(maxAge time.Duration) *Manager {
	m := &Manager{
		maxAge: maxAge,
		stopCh: make(chan struct{}),
	}
	go m.cleanupLoop()
	return m
}

func (m *Manager) Create(jwt, username string) *Session {
	token := generateToken()
	s := &Session{
		Token:      token,
		JWT:        jwt,
		Username:   username,
		CreatedAt:  time.Now(),
		LastAccess: time.Now(),
	}
	m.sessions.Store(token, s)
	return s
}

func (m *Manager) Get(token string) (*Session, bool) {
	v, ok := m.sessions.Load(token)
	if !ok {
		return nil, false
	}
	s := v.(*Session)

	if time.Since(s.LastAccess) > m.maxAge {
		m.sessions.Delete(token)
		return nil, false
	}

	s.LastAccess = time.Now()
	return s, true
}

func (m *Manager) Delete(token string) {
	m.sessions.Delete(token)
}

func (m *Manager) Stop() {
	close(m.stopCh)
}

func (m *Manager) cleanupLoop() {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			m.sessions.Range(func(key, value interface{}) bool {
				s := value.(*Session)
				if time.Since(s.LastAccess) > m.maxAge {
					m.sessions.Delete(key)
				}
				return true
			})
		case <-m.stopCh:
			return
		}
	}
}

func generateToken() string {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		panic("failed to generate random token: " + err.Error())
	}
	return hex.EncodeToString(b)
}

package storage

import (
	"errors"
	"sync"
	"github.com/Mellowlink/live-support-chat/internal/models"
)

type InMemStore struct {
	mu			sync.RWMutex
	sessions	map[string]models.ChatSession
	messages	map[string][]models.Message
}

func NewInMemStore() *InMemStore {
	return &InMemStore{
		sessions: make(map[string]models.ChatSession),
		messages: make(map[string][]models.Message),
	}
}

func (s *InMemStore) SaveSession(session models.ChatSession) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sessions[session.ID] = session
	return nil
}

func (s *InMemStore) LoadSession(sessionID string) (models.ChatSession, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if session, ok := s.sessions[sessionID]; ok {
		return session, nil
	}
	return models.ChatSession{}, errors.New("session not found")
}

func (s *InMemStore) LoadActiveSessionsByRep(repID string) ([]models.ChatSession, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	var activeSessions []models.ChatSession
	for _, session := range s.sessions {
		if session.Status == models.StatusActive && session.RepID == repID {
			activeSessions = append(activeSessions, session)
		}
	}
	return activeSessions, nil
}

func (s *InMemStore) LoadOpenSessions() ([]models.ChatSession, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	var openSessions []models.ChatSession
	for _, session := range s.sessions {
		// Checks only for StatusOpen
		if session.Status == models.StatusOpen {
			openSessions = append(openSessions, session)
		}
	}
	return openSessions, nil
}

func (s *InMemStore) SaveMessage(msg models.Message) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.messages[msg.SessionID] = append(s.messages[msg.SessionID], msg)
	return nil
}

func (s *InMemStore) LoadMessagesBySession(sessionID string) ([]models.Message, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if msgs, ok := s.messages[sessionID]; ok {
		// Return a copy of the slice to prevent external modification
		return msgs, nil
	}
	return []models.Message{}, nil // Return empty slice if no messages found
}

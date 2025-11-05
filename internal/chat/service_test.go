package chat_test

import (
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/Mellowlink/live-support-chat/internal/chat"
	"github.com/Mellowlink/live-support-chat/internal/models"
)

type MockStorage struct {
	mu       sync.RWMutex
	sessions map[string]models.ChatSession
}

var _ models.Storage = (*MockStorage)(nil)

func (m *MockStorage) SaveSession(session models.ChatSession) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.sessions[session.ID] = session
	return nil
}

func (m *MockStorage) LoadSession(sessionID string) (models.ChatSession, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if session, ok := m.sessions[sessionID]; ok {
		return session, nil
	}
	return models.ChatSession{}, errors.New("session not found")
}

func (m *MockStorage) LoadActiveSessionsByRep(string) ([]models.ChatSession, error) { return nil, nil }
func (m *MockStorage) LoadOpenSessions() ([]models.ChatSession, error)              { return nil, nil }
func (m *MockStorage) SaveMessage(models.Message) error                             { return nil }
func (m *MockStorage) LoadMessagesBySession(string) ([]models.Message, error)       { return nil, nil }

func NewMockStorage() *MockStorage {
	return &MockStorage{
		sessions: make(map[string]models.ChatSession),
	}
}

func TestCloseSession_StateTransitions(t *testing.T) {
	repID := "rep_1"

	tests := []struct {
		name           string
		initialStatus  models.SessionStatus
		expectedStatus models.SessionStatus
		expectError    bool
	}{
		{"Active to Resolved Success", models.StatusActive, models.StatusResolved, false},
		{"Open to Resolved Failure", models.StatusOpen, models.StatusOpen, true},
		{"Resolved to Resolved Failure", models.StatusResolved, models.StatusResolved, true},
		{"Closed to Resolved Failure", models.StatusClosed, models.StatusClosed, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockStore := NewMockStorage()
			svc := chat.NewService(mockStore)
			sessionID := "sess-123"

			initialSession := models.ChatSession{
				ID:        sessionID,
				Status:    tt.initialStatus,
				RepID:     repID, // Must be assigned to be closed
				CreatedAt: time.Now(),
			}
			mockStore.SaveSession(initialSession)

			_, err := svc.CloseSession(sessionID)

			if tt.expectError && err == nil {
				t.Fatalf("Expected error but got nil")
			}
			if !tt.expectError && err != nil {
				t.Fatalf("Did not expect error but got: %v", err)
			}

			if !tt.expectError {
				finalSession, _ := mockStore.LoadSession(sessionID)
				if finalSession.Status != tt.expectedStatus {
					t.Errorf("Expected status %v, got %v", tt.expectedStatus, finalSession.Status)
				}
			}
		})
	}
}

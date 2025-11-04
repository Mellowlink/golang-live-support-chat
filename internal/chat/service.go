package chat

import (
	"errors"
	"time"
	
	"github.com/Mellowlink/live-support-chat/internal/models"
)

type Service struct {
	Storage models.Storage
}

func NewService(s models.Storage) *Service {
	return &Service{
		Storage: s,
	}
}


func (s *Service) StartOrResumeSession(customerID, sessionID string) (models.ChatSession, error) {
	if sessionID != "" {
		session, err := s.Storage.LoadSession(sessionID)
		if err != nil {
			return models.ChatSession{}, errors.New("invalid session ID provided")
		}
		session.LastActivityAt = time.Now().UTC()
		s.Storage.SaveSession(session)
		return session, nil
	}

	newSessionID := "chat-" + time.Now().Format("20060102150405") 

	session := models.ChatSession{
		ID: newSessionID,
		Status: models.StatusOpen,
		CustomerID: customerID,
		CreatedAt: time.Now().UTC(),
		LastActivityAt: time.Now().UTC(),
	}

	err := s.Storage.SaveSession(session)
	if err != nil {
		return models.ChatSession{}, errors.New("failed to save new session")
	}

	return session, nil
}

func (s *Service) AssignRep(sessionID, repID string) (models.ChatSession, error) {
	session, err := s.Storage.LoadSession(sessionID)
	if err != nil {
		return models.ChatSession{}, err
	}
    
	if session.Status != models.StatusOpen {
		return models.ChatSession{}, errors.New("session is not open for assignment")
	}

	session.Status = models.StatusActive
	session.RepID = repID
	session.LastActivityAt = time.Now().UTC()

	s.Storage.SaveSession(session)
	return session, nil
}


func (s *Service) CloseSession(sessionID string) (models.ChatSession, error) {
	session, err := s.Storage.LoadSession(sessionID)
	if err != nil {
		return models.ChatSession{}, err
	}

	if session.Status != models.StatusActive {
		return models.ChatSession{}, errors.New("session is not active")
	}

	session.Status = models.StatusResolved
	session.LastActivityAt = time.Now().UTC()

	s.Storage.SaveSession(session)
	return session, nil
}

func (s *Service) AddCustomerFeedback(sessionID, comment string) (models.ChatSession, error) {
	session, err := s.Storage.LoadSession(sessionID)
	if err != nil {
		return models.ChatSession{}, err
	}

	if session.Status != models.StatusResolved {
		return models.ChatSession{}, errors.New("cannot add feedback to non-resolved session")
	}

	session.FeedbackComment = comment
	session.Status = models.StatusClosed
	session.LastActivityAt = time.Now().UTC()
	
	s.Storage.SaveSession(session)
	return session, nil
}

func (s *Service) LoadOpenSessions() ([]models.ChatSession, error) {
	return s.Storage.LoadOpenSessions()
}
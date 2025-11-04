package models

import "time"

// enums -----------------------
type SessionStatus int
const (
	StatusOpen SessionStatus = iota // new chat, waiting for service rep
	StatusActive // customer is connected to a rep and chat is live
	StatusResolved // chat resolved, waiting customer feedback
	StatusClosed // chat closed, after some TBD time of inactivity (both Active and Resolved follow this rule)
)

type MessageType int
const (
	TypeCustomer MessageType = iota // customer message
	TypeRep // service rep message
	TypeSystem // system message
)

// interfaces ------------------

// methods required for managing sessions and messages
type Storage interface {
	// Session Management
	SaveSession(session ChatSession) error
	LoadSession(sessionID string) (ChatSession, error)
	LoadActiveSessionsByRep(repID string) ([]ChatSession, error)
	LoadOpenSessions() ([]ChatSession, error)
	// Message Management
	SaveMessage(msg Message) error
	LoadMessagesBySession(sessionID string) ([]Message, error)
}

// structs ---------------------
type User struct {
	ID	  string	`json:"id"`
	Name  string	`json:"name"`
	Role  string	`json:"role"` // Use for simulated auth: customer or rep
}

type Message struct {
	ID 			string		`json:"id"`
	SessionID  	string		`json:"session_id"`
	UserID  	string		`json:"user_id"` // Sender ID (Customer or Rep)
	Type  		string		`json:"type"`
	Content  	string		`json:"content"`
	Timestamp 	time.Time	`json:"timestamp"`
}

type ChatSession struct {
	ID				string			`json:"id"`
	Status			SessionStatus	`json:"status"`
	CustomerID		string			`json:"customer_id"`
	RepID			string			`json:"rep_id,omitempty"` // empty if unassigned
	CreatedAt		time.Time		`json:"created_at"`
	LastActivityAt	time.Time		`json:"last_activity_at"`
	FeedbackComment	string			`json:"feedback_comment,omitempty"` // customer feedback empty if no follow up
}
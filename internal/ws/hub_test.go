package ws

import (
	"testing"
	"time"

	"github.com/Mellowlink/live-support-chat/internal/models"
)

func TestNewHub(t *testing.T) {
	hub := NewHub()

	if hub == nil {
		t.Fatal("NewHub returned nil")
	}

	if hub.clients == nil {
		t.Error("Hub clients map not initialized")
	}

	if hub.Register == nil {
		t.Error("Hub Register channel not initialized")
	}

	if hub.Unregister == nil {
		t.Error("Hub Unregister channel not initialized")
	}

	if hub.InboundMessage == nil {
		t.Error("Hub InboundMessage channel not initialized")
	}

	if hub.Broadcast == nil {
		t.Error("Hub Broadcast channel not initialized")
	}
}

func TestHubRegisterClient(t *testing.T) {
	hub := NewHub()
	go hub.Run()
	defer func() {
		// In production, you'd want a proper shutdown mechanism
	}()

	client := &Client{
		Hub:    hub,
		UserID: "user-1",
		Conn:   nil,
		Send:   make(chan []byte, 256),
	}

	hub.Register <- client

	// Give it time to process
	time.Sleep(50 * time.Millisecond)

	hub.mu.RLock()
	connections := hub.clients["user-1"]
	hub.mu.RUnlock()

	if len(connections) != 1 {
		t.Errorf("Expected 1 connection for user-1, got %d", len(connections))
	}

	if connections[0] != client {
		t.Error("Registered client doesn't match original client")
	}
}

func TestHubRegisterMultipleClientsForSameUser(t *testing.T) {
	hub := NewHub()
	go hub.Run()

	clients := make([]*Client, 3)

	// Register 3 clients for same user
	for i := 0; i < 3; i++ {
		clients[i] = &Client{
			Hub:    hub,
			UserID: "user-1",
			Conn:   nil,
			Send:   make(chan []byte, 256),
		}
		hub.Register <- clients[i]
	}

	time.Sleep(50 * time.Millisecond)

	hub.mu.RLock()
	connections := hub.clients["user-1"]
	hub.mu.RUnlock()

	if len(connections) != 3 {
		t.Errorf("Expected 3 connections for user-1, got %d", len(connections))
	}
}

func TestHubRegisterMultipleUsers(t *testing.T) {
	hub := NewHub()
	go hub.Run()

	// Register clients for different users
	users := []string{"user-1", "user-2", "user-3"}
	for _, userID := range users {
		client := &Client{
			Hub:    hub,
			UserID: userID,
			Conn:   nil,
			Send:   make(chan []byte, 256),
		}
		hub.Register <- client
	}

	time.Sleep(50 * time.Millisecond)

	hub.mu.RLock()
	clientCount := len(hub.clients)
	hub.mu.RUnlock()

	if clientCount != 3 {
		t.Errorf("Expected 3 users, got %d", clientCount)
	}

	hub.mu.RLock()
	for _, userID := range users {
		if _, exists := hub.clients[userID]; !exists {
			t.Errorf("User %s not registered", userID)
		}
	}
	hub.mu.RUnlock()
}

func TestHubHandleRegisterDirect(t *testing.T) {
	hub := NewHub()

	client := &Client{
		Hub:    hub,
		UserID: "test-user",
		Conn:   nil,
		Send:   make(chan []byte, 256),
	}

	hub.handleRegister(client)

	hub.mu.RLock()
	connections := hub.clients["test-user"]
	hub.mu.RUnlock()

	if len(connections) != 1 {
		t.Errorf("Expected 1 connection, got %d", len(connections))
	}

	if connections[0] != client {
		t.Error("Registered client doesn't match original client")
	}
}

func TestHubHandleRegisterMultipleTimes(t *testing.T) {
	hub := NewHub()

	// Register same user multiple times
	for i := 0; i < 3; i++ {
		client := &Client{
			Hub:    hub,
			UserID: "multi-user",
			Conn:   nil,
			Send:   make(chan []byte, 256),
		}
		hub.handleRegister(client)
	}

	hub.mu.RLock()
	connections := hub.clients["multi-user"]
	hub.mu.RUnlock()

	if len(connections) != 3 {
		t.Errorf("Expected 3 connections for multi-user, got %d", len(connections))
	}
}

func TestHubGetClientCount(t *testing.T) {
	hub := NewHub()

	hub.mu.RLock()
	count := len(hub.clients)
	hub.mu.RUnlock()

	if count != 0 {
		t.Errorf("Expected 0 clients initially, got %d", count)
	}

	users := []string{"user-1", "user-2", "user-3"}
	for _, userID := range users {
		client := &Client{
			Hub:    hub,
			UserID: userID,
			Conn:   nil,
			Send:   make(chan []byte, 256),
		}
		hub.handleRegister(client)
	}

	hub.mu.RLock()
	count = len(hub.clients)
	hub.mu.RUnlock()

	if count != 3 {
		t.Errorf("Expected 3 users, got %d", count)
	}
}

func TestHubInboundMessage(t *testing.T) {
	hub := NewHub()
	go hub.Run()

	msg := models.Message{
		ID:        "msg-1",
		SessionID: "session-1",
		UserID:    "user-1",
		Content:   "Test message",
		Type:      "customer",
		Timestamp: time.Now(),
	}

	hub.InboundMessage <- msg

	time.Sleep(50 * time.Millisecond)

	// Test passes if no panic occurred
	// In a real implementation, you'd verify the message was processed
}

func TestHubBroadcast(t *testing.T) {
	hub := NewHub()
	go hub.Run()

	msg := models.Message{
		ID:        "msg-1",
		SessionID: "session-1",
		UserID:    "user-1",
		Content:   "Broadcast message",
		Type:      "rep",
		Timestamp: time.Now(),
	}

	hub.Broadcast <- msg

	time.Sleep(50 * time.Millisecond)

	// Test passes if no panic occurred
	// In a real implementation, you'd verify the broadcast was sent
}

func TestHubConcurrentRegistrations(t *testing.T) {
	hub := NewHub()
	go hub.Run()

	done := make(chan bool)
	numClients := 10

	for i := 0; i < numClients; i++ {
		go func(id int) {
			client := &Client{
				Hub:    hub,
				UserID: "concurrent-user",
				Conn:   nil,
				Send:   make(chan []byte, 256),
			}
			hub.Register <- client
			done <- true
		}(i)
	}

	// Wait for all registrations
	for i := 0; i < numClients; i++ {
		<-done
	}

	time.Sleep(100 * time.Millisecond)

	hub.mu.RLock()
	connections := hub.clients["concurrent-user"]
	hub.mu.RUnlock()

	if len(connections) != numClients {
		t.Errorf("Expected %d connections, got %d", numClients, len(connections))
	}
}

func TestHubConcurrentRegistrationsDifferentUsers(t *testing.T) {
	hub := NewHub()
	go hub.Run()

	numUsers := 10
	done := make(chan bool)

	// Concurrent registrations for different users
	for i := 0; i < numUsers; i++ {
		go func(id int) {
			client := &Client{
				Hub:    hub,
				UserID: string(rune('A' + id)),
				Conn:   nil,
				Send:   make(chan []byte, 256),
			}
			hub.Register <- client
			done <- true
		}(i)
	}

	// Wait for all registrations
	for i := 0; i < numUsers; i++ {
		<-done
	}

	time.Sleep(100 * time.Millisecond)

	hub.mu.RLock()
	userCount := len(hub.clients)
	hub.mu.RUnlock()

	if userCount != numUsers {
		t.Errorf("Expected %d users, got %d", numUsers, userCount)
	}
}

func TestHubChannelsBuffered(t *testing.T) {
	hub := NewHub()

	// Test that channels are unbuffered (blocking)
	// Send should work without a receiver for buffered channels
	select {
	case hub.Register <- &Client{
		Hub:    hub,
		UserID: "test",
		Conn:   nil,
		Send:   make(chan []byte, 256),
	}:
		t.Error("Register channel should block without receiver")
	case <-time.After(10 * time.Millisecond):
		// Expected: channel blocks
	}
}

func TestHubMessageChannels(t *testing.T) {
	hub := NewHub()
	go hub.Run()

	// Test that message channels work without blocking
	msg := models.Message{
		ID:        "test-msg",
		SessionID: "test-session",
		UserID:    "test-user",
		Content:   "Hello",
		Type:      "customer",
		Timestamp: time.Now(),
	}

	// Should not block or panic
	done := make(chan bool)
	go func() {
		hub.InboundMessage <- msg
		hub.Broadcast <- msg
		done <- true
	}()

	select {
	case <-done:
	case <-time.After(500 * time.Millisecond):
		t.Error("Message channels blocked unexpectedly")
	}
}

package ws

import (
	"fmt"
	"log"
	"sync"

	"github.com/Mellowlink/live-support-chat/internal/models"
)

type Hub struct {
	clients map[string][]*Client
	mu      sync.RWMutex
	
	register       chan *Client
	unregister     chan *Client
	inboundMessage chan models.Message
	broadcast      chan models.Message // (used internally to route messages)
}

func NewHub() *Hub {
	return &Hub{
		clients:        make(map[string][]*Client),
		register:       make(chan *Client),
		unregister:     make(chan *Client),
		inboundMessage: make(chan models.Message),
		broadcast:      make(chan models.Message),
	}
}

func (h *Hub) Run() {
	log.Println("WebSocket Hub started.")
	for {
		select {
		case client := <-h.register:
			h.handleRegister(client)
		
		case client := <-h.unregister:
			h.handleUnregister(client)
		
		case msg := <-h.inboundMessage:
			fmt.Printf("Hub received message from %s: %s\n", msg.UserID, msg.Content)
		
		case msg := <-h.broadcast:
			h.handleBroadcast(msg)
		}
	}
}

func (h *Hub) handleRegister(client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.clients[client.UserID] = append(h.clients[client.UserID], client)
	log.Printf("Client registered: %s. Total connections for user: %d", client.UserID, len(h.clients[client.UserID]))
}

func (h *Hub) handleUnregister(client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	
	if connections, ok := h.clients[client.UserID]; ok {
		for i, conn := range connections {
			if conn == client {
				h.clients[client.UserID][i] = h.clients[client.UserID][len(connections)-1]
				h.clients[client.UserID] = h.clients[client.UserID][:len(connections)-1]
				break
			}
		}
		
		if len(h.clients[client.UserID]) == 0 {
			delete(h.clients, client.UserID)
		}
	}
	client.Conn.Close()
	log.Printf("Client unregistered: %s.", client.UserID)
}

func (h *Hub) handleBroadcast(msg models.Message) {
	fmt.Printf("Attempting to broadcast message on SessionID %s...\n", msg.SessionID)
}
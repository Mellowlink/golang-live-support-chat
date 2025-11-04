package ws

import (
	"encoding/json"
	"log"
	"time"

	"github.com/Mellowlink/live-support-chat/internal/models"
	"github.com/gorilla/websocket"
)

type Client struct {
	Hub *Hub
	UserID string 
	Conn *websocket.Conn
	
	// for outgoing messages. 
	Send chan []byte 
}

// ReadPump reads messages from the ws connection and sends them to the Hub.
func (c *Client) ReadPump() {
	defer func() {
		c.Hub.Unregister <- c // Signal the Hub to close the connection
		c.Conn.Close()
	}()
    
	c.Conn.SetReadLimit(512)
	c.Conn.SetReadDeadline(time.Now().Add(60 * time.Second))

	for {
		_, message, err := c.Conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("error reading message: %v", err)
			}
			break
		}
		
		var msg models.Message
		if err := json.Unmarshal(message, &msg); err == nil {
			msg.UserID = c.UserID // IMPORTANT: actual sender ID
			c.Hub.InboundMessage <- msg
		}
	}
}

// WritePump takes messages from the send channel and writes them to the ws connection.
func (c *Client) WritePump() {
	ticker := time.NewTicker(50 * time.Second)
	defer func() {
		ticker.Stop()
		c.Conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.Send:
			
			if !ok {
				c.Conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			
			w, err := c.Conn.NextWriter(websocket.TextMessage)
			if err != nil {
				return
			}
			w.Write(message)
			
			n := len(c.Send)
			for i := 0; i < n; i++ {
				w.Write(<-c.Send)
			}
			
			if err := w.Close(); err != nil {
				return
			}

		case <-ticker.C:
			c.Conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := c.Conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}
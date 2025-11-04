package api

import (
	"encoding/json"
	"log"
	"net/http"
	
	"github.com/Mellowlink/live-support-chat/internal/chat"
	"github.com/Mellowlink/live-support-chat/internal/ws"
	
	"github.com/gorilla/mux"
	"github.com/gorilla/websocket"
)

type Router struct {
	ChatService *chat.Service
	Hub *ws.Hub
}

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool { return true }, 
}

func (r *Router) ServeWS(w http.ResponseWriter, req *http.Request) {
	userID := req.URL.Query().Get("user_id")
	if userID == "" {
		http.Error(w, "Missing user_id", http.StatusBadRequest)
		return
	}

	conn, err := upgrader.Upgrade(w, req, nil)
	if err != nil {
		log.Println(err)
		return
	}

	client := &ws.Client{
		Hub:    r.Hub,
		UserID: userID,
		Conn:   conn,
		Send:   make(chan []byte, 256),
	}
	
	client.Hub.Register <- client
	
	go client.WritePump() 
	go client.ReadPump() 
}

func (r *Router) SetupRoutes(router *mux.Router) {
	router.HandleFunc("/ws", r.ServeWS)
	router.HandleFunc("/api/v1/sessions/open", r.handleOpenSessions).Methods("GET")
	router.HandleFunc("/api/v1/sessions/close/{id}", r.handleCloseSession).Methods("POST")
}

func (r *Router) handleOpenSessions(w http.ResponseWriter, req *http.Request) {

	sessions, err := r.ChatService.LoadOpenSessions()
	if err != nil {
		http.Error(w, "Error loading sessions", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(sessions)
}

func (r *Router) handleCloseSession(w http.ResponseWriter, req *http.Request) {
    // TODO: Implement logic to call r.ChatService.CloseSession(...)
}
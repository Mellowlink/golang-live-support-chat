package main

import (
	"log"
	"net/http"
	"fmt"

	"github.com/Mellowlink/live-support-chat/api"
	"github.com/Mellowlink/live-support-chat/internal/chat"
	"github.com/Mellowlink/live-support-chat/internal/storage"
	"github.com/Mellowlink/live-support-chat/internal/ws"
	
	"github.com/gorilla/mux"
)

func main() {
	store := storage.NewInMemStore() 
	
	chatService := chat.NewService(store)
	
	hub := ws.NewHub()
	
	go hub.Run() 

	router := &api.Router{
		ChatService: chatService,
		Hub:         hub,
	}

	r := mux.NewRouter()
	router.SetupRoutes(r)

	port := "8080"
	fmt.Printf("Live Chat Server starting on :%s...\n", port)
	
	log.Fatal(http.ListenAndServe(":"+port, r))
}
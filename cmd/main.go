package main

import (
	"fmt"
	"log"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
	"github.com/shegai01/simpleWebSocket/internal/handler"
	"github.com/shegai01/simpleWebSocket/internal/models"
	"github.com/shegai01/simpleWebSocket/internal/service"
)

var (
	taskChan    = make(chan models.Task, 10)
	updateChan  = make(chan models.Message, 10)
	clientMutex = sync.Mutex{}
	clients     = make(map[*websocket.Conn]bool)
	upgrader    = websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool {
			return true
		},
	}
)

func main() {
	fs := http.FileServer(http.Dir("static"))
	http.Handle("/", fs)

	for i := 1; i <= 3; i++ {
		go service.Worker(3, taskChan, updateChan)
	}

	go func() {
		for msg := range updateChan {
			service.BroadCast(&msg, &clientMutex, &clients)
		}
	}()
	service.BroadCast(&models.Message{}, &clientMutex, &clients)
	fmt.Println("websocket starting")

	http.HandleFunc("/task", func(w http.ResponseWriter, r *http.Request) { handler.AddTask(w, r, taskChan, updateChan) })
	http.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		handler.HandleWebSocket(w, r, &clientMutex, upgrader, clients)
	})
	log.Fatal(http.ListenAndServe(":8080", nil))
}

package handler

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
	"github.com/shegai01/simpleWebSocket/internal/models"
)

func AddTask(w http.ResponseWriter, r *http.Request, taskChan chan models.Task, updateChan chan models.Message) {
	fmt.Fprintln(w, "hellow world")
	fmt.Println(r.Header)

	if r.Method != http.MethodPost {
		http.Error(w, "only post", http.StatusMethodNotAllowed)
		return
	}

	var t models.Task
	if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
	}

	taskChan <- t
	updateChan <- models.Message{
		Type: "info",
		Data: fmt.Sprintf("task %d queued\n", t.ID),
	}

	// w.WriteHeader(http.StatusAccepted)
	fmt.Fprintf(w, "task %d queued\n", t.ID)
}
func HandleWebSocket(w http.ResponseWriter, r *http.Request, clientMutex *sync.Mutex, upgrader websocket.Upgrader, clients map[*websocket.Conn]bool) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("upgrader", err)
		return
	}

	defer conn.Close()
	clientMutex.Lock()
	clients[conn] = true
	clientMutex.Unlock()
	conn.WriteJSON(models.Message{
		Type: "start",
		Data: "connected",
	})

}

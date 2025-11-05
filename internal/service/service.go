package service

import (
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"github.com/shegai01/simpleWebSocket/internal/models"
)

func Worker(id int, task <-chan models.Task, updateChan chan<- models.Message) {
	res := make(chan models.Message)
	for task := range task {
		res <- models.Message{
			Type: "start",
			Data: fmt.Sprintf("worker %d started task %d", id, task.ID),
		}
		time.Sleep(time.Millisecond * 50)
		updateChan <- models.Message{
			Type: "done",
			Data: fmt.Sprintf("worker %d finished task %d", id, task.ID),
		}
	}

}

func BroadCast(msg *models.Message, mutexClient *sync.Mutex, clients *map[*websocket.Conn]bool) {
	mutexClient.Lock()
	defer mutexClient.Unlock()
	for c := range *clients {
		if err := c.WriteJSON(msg); err != nil {
			log.Println("write", err)
			c.Close()
			delete(*clients, c)
		}
	}
}

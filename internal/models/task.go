package models

type Task struct {
	ID      int    `json:"id"`
	Payload string `json:"payload"`
}
type Message struct {
	Type string `json:"type"`
	Data any    `json:"data"`
}

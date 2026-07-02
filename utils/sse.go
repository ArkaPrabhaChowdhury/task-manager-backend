package utils

import (
	"encoding/json"
	"fmt"
	"sync"

	"github.com/gin-gonic/gin"
)

type Event struct {
	Type    string      `json:"type"`
	Payload interface{} `json:"payload"`
}

type SSEBroker struct {
	Clients       map[chan string]bool
	NewClients    chan chan string
	ClosedClients chan chan string
	Events        chan *Event
	mu            sync.Mutex
}

var Broker *SSEBroker

func NewSSEBroker() *SSEBroker {
	broker := &SSEBroker{
		Clients:       make(map[chan string]bool),
		NewClients:    make(chan chan string),
		ClosedClients: make(chan chan string),
		Events:        make(chan *Event),
	}
	go broker.listen()
	return broker
}

func (b *SSEBroker) listen() {
	for {
		select {
		case s := <-b.NewClients:
			b.mu.Lock()
			b.Clients[s] = true
			b.mu.Unlock()
		case s := <-b.ClosedClients:
			b.mu.Lock()
			delete(b.Clients, s)
			close(s)
			b.mu.Unlock()
		case event := <-b.Events:
			data, _ := json.Marshal(event)
			msg := fmt.Sprintf("data: %s\n\n", string(data))
			b.mu.Lock()
			for clientMessageChan := range b.Clients {
				select {
				case clientMessageChan <- msg:
				default:
					// If sending blocks, we assume client is dead
					delete(b.Clients, clientMessageChan)
					close(clientMessageChan)
				}
			}
			b.mu.Unlock()
		}
	}
}

func (b *SSEBroker) ServeHTTP() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Content-Type", "text/event-stream")
		c.Writer.Header().Set("Cache-Control", "no-cache")
		c.Writer.Header().Set("Connection", "keep-alive")
		c.Writer.Header().Set("Transfer-Encoding", "chunked")

		messageChan := make(chan string)
		b.NewClients <- messageChan
		
		defer func() {
			b.ClosedClients <- messageChan
		}()

		notify := c.Writer.CloseNotify()
		
		for {
			select {
			case <-notify:
				return
			case msg := <-messageChan:
				c.Writer.Write([]byte(msg))
				c.Writer.Flush()
			}
		}
	}
}

func InitSSE() {
	Broker = NewSSEBroker()
}

func BroadcastEvent(eventType string, payload interface{}) {
	if Broker != nil {
		Broker.Events <- &Event{
			Type:    eventType,
			Payload: payload,
		}
	}
}

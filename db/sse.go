package db

import (
	"log"
	"sync"
)

// ClientManager handles SSE client connections
type ClientManager struct {
	clients    map[chan string]bool
	register   chan chan string
	unregister chan chan string
	broadcast  chan string
	mutex      sync.Mutex
}

// NewClientManager creates a new SSE client manager
func NewClientManager() *ClientManager {
	return &ClientManager{
		clients:    make(map[chan string]bool),
		register:   make(chan chan string),
		unregister: make(chan chan string),
		broadcast:  make(chan string),
		mutex:      sync.Mutex{},
	}
}


// Global manager instance
var Manager = NewClientManager()

// Run starts the client manager's main loop
func (m *ClientManager) Run() {
	for {
		select {
		case client := <-m.register:
			m.mutex.Lock()
			m.clients[client] = true
			m.mutex.Unlock()
			log.Println("Registered SSE client")
		case client := <-m.unregister:
			m.mutex.Lock()
			if _, ok := m.clients[client]; ok {
				delete(m.clients, client)
				close(client)
			}
			m.mutex.Unlock()
			log.Println("Unregistered SSE client")
		case msg := <-m.broadcast:
			m.mutex.Lock()
			for client := range m.clients {
				select {
				case client <- msg:
				default:
					close(client)
					delete(m.clients, client)
				}
			}
			m.mutex.Unlock()
		}
	}
}

func (m *ClientManager) RegisterChannel(ch chan string) {
	m.register <- ch
}

func (m *ClientManager) UnregisterChannel(ch chan string) {
	m.unregister <- ch
}
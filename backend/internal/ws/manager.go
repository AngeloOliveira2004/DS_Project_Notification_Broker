package ws

import (
	"log"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
)

// Client represents a connected WebSocket user.
type Client struct {
	UserID string
	Conn   *websocket.Conn
	Send   chan []byte
}

// Manager handles all connected WebSocket clients.
type Manager struct {
	clients  map[string]*Client // user_id -> client
	lock     sync.RWMutex
	upgrader websocket.Upgrader
}

func NewManager() *Manager {
	return &Manager{
		clients: make(map[string]*Client),
		upgrader: websocket.Upgrader{
			ReadBufferSize:  1024,
			WriteBufferSize: 1024,
			// Allow requests from anywhere (for local testing)
			CheckOrigin: func(r *http.Request) bool { return true },
		},
	}
}

// HandleConnection upgrades an HTTP request to a WebSocket and registers the user.
func (m *Manager) HandleConnection(w http.ResponseWriter, r *http.Request, userID string) {
	conn, err := m.upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("[WS] Failed to upgrade connection: %v", err)
		return
	}

	client := &Client{
		UserID: userID,
		Conn:   conn,
		Send:   make(chan []byte, 256),
	}

	m.lock.Lock()
	m.clients[userID] = client
	m.lock.Unlock()

	log.Printf("[WS] User %s connected", userID)

	go m.listenWrite(client)
	go m.listenRead(client)
}

// listenRead listens for messages from the client (not really used in this project)
func (m *Manager) listenRead(c *Client) {
	defer func() {
		m.removeClient(c.UserID)
		c.Conn.Close()
		log.Printf("[WS] User %s disconnected", c.UserID)
	}()

	for {
		if _, _, err := c.Conn.ReadMessage(); err != nil {
			break // client disconnected
		}
	}
}

// listenWrite sends messages from the Send channel to the client
func (m *Manager) listenWrite(c *Client) {
	for msg := range c.Send {
		if err := c.Conn.WriteMessage(websocket.TextMessage, msg); err != nil {
			log.Printf("[WS] Write error for %s: %v", c.UserID, err)
			break
		}
	}
}

// SendMessage sends a message to a specific user.
func (m *Manager) SendMessage(userID string, message []byte) {
	m.lock.RLock()
	client, ok := m.clients[userID]

	// Print userID and all connected clients
	clientList := make([]string, 0, len(m.clients))
	for id := range m.clients {
		clientList = append(clientList, id)
	}
	log.Printf("[WS] Attempting to send to user %s. Connected clients: %v", userID, clientList)

	m.lock.RUnlock()

	if !ok {
		log.Printf("[WS] No active connection for user %s", userID)
		return
	}

	select {
	case client.Send <- message:
	default:
		log.Printf("[WS] Dropping message for %s (buffer full)", userID)
	}
}

// Broadcast sends a message to all connected users.
func (m *Manager) Broadcast(message []byte) {
	m.lock.RLock()
	defer m.lock.RUnlock()

	for _, client := range m.clients {
		select {
		case client.Send <- message:
		default:
			log.Printf("[WS] Dropping broadcast message for %s", client.UserID)
		}
	}
}

func (m *Manager) removeClient(userID string) {
	m.lock.Lock()
	defer m.lock.Unlock()
	delete(m.clients, userID)
}
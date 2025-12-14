package ws

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewManager(t *testing.T) {
	m := NewManager()

	assert.NotNil(t, m)
	assert.NotNil(t, m.clients)
	assert.Len(t, m.clients, 0)
}

func TestSendMessage_UserConnected(t *testing.T) {
	m := NewManager()

	client := &Client{
		UserID: "user1",
		Send:   make(chan []byte, 1),
	}

	m.clients["user1"] = client

	msg := []byte("hello")

	m.SendMessage("user1", msg)

	select {
	case received := <-client.Send:
		assert.Equal(t, msg, received)
	default:
		t.Fatal("expected message to be sent to client")
	}
}

func TestSendMessage_UserNotConnected(t *testing.T) {
	m := NewManager()

	assert.NotPanics(t, func() {
		m.SendMessage("missing-user", []byte("hello"))
	})
}

func TestSendMessage_BufferFull(t *testing.T) {
	m := NewManager()

	client := &Client{
		UserID: "user1",
		Send:   make(chan []byte, 1), // buffer size 1
	}

	// Fill buffer
	client.Send <- []byte("already full")

	m.clients["user1"] = client

	assert.NotPanics(t, func() {
		m.SendMessage("user1", []byte("new message"))
	})
}

func TestBroadcast(t *testing.T) {
	m := NewManager()

	client1 := &Client{
		UserID: "u1",
		Send:   make(chan []byte, 1),
	}
	client2 := &Client{
		UserID: "u2",
		Send:   make(chan []byte, 1),
	}

	m.clients["u1"] = client1
	m.clients["u2"] = client2

	msg := []byte("broadcast")

	m.Broadcast(msg)

	assert.Equal(t, msg, <-client1.Send)
	assert.Equal(t, msg, <-client2.Send)
}

func TestRemoveClient(t *testing.T) {
	m := NewManager()

	m.clients["user1"] = &Client{UserID: "user1"}

	m.removeClient("user1")

	_, exists := m.clients["user1"]
	assert.False(t, exists)
}

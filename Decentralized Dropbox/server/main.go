package main

// Simple signaling + static file server for the Decentralized Personal Dropbox demo.
// Run: go run main.go
// It serves the web client on / and provides a WebSocket signaling endpoint at /ws.
// This server keeps presence in memory (no Redis required) and relays signaling messages.

import (
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

type Client struct {
	id   string
	conn *websocket.Conn
	send chan map[string]interface{}
}

var (
	clientsMu sync.Mutex
	clients   = make(map[string]*Client)
)

func main() {
	http.Handle("/", http.FileServer(http.Dir("./web")))
	http.HandleFunc("/ws", handleWS)
	log.Println("Server listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func handleWS(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("upgrade:", err)
		return
	}
	// first message expected: {"type":"hello","id":"..."}
	_, raw, err := conn.ReadMessage()
	if err != nil {
		log.Println("read hello:", err)
		conn.Close()
		return
	}
	var hello map[string]interface{}
	if err := json.Unmarshal(raw, &hello); err != nil {
		log.Println("invalid hello:", err)
		conn.Close()
		return
	}
	id, _ := hello["id"].(string)
	if id == "" {
		id = fmt.Sprintf("%d", time.Now().UnixNano())
	}
	client := &Client{id: id, conn: conn, send: make(chan map[string]interface{}, 16)}
	registerClient(client)
	defer unregisterClient(client)

	// Start writer
	go clientWriter(client)

	// Notify existing peers about new peer
	broadcastExcept(map[string]interface{}{
		"type":    "peer-join",
		"peer_id": client.id,
	}, client.id)

	// Read loop
	for {
		_, msgBytes, err := conn.ReadMessage()
		if err != nil {
			log.Println("read:", err)
			break
		}
		var msg map[string]interface{}
		if err := json.Unmarshal(msgBytes, &msg); err != nil {
			log.Println("invalid msg:", err)
			continue
		}
		// relay messages: if message has "to" field, forward to that peer; otherwise broadcast to others
		to, _ := msg["to"].(string)
		if to != "" {
			clientsMu.Lock()
			if dest, ok := clients[to]; ok {
				select {
				case dest.send <- msg:
				default:
					log.Println("drop message to", to)
				}
			}
			clientsMu.Unlock()
		} else {
			// broadcast to all except sender
			broadcastExcept(msg, client.id)
		}
	}

	// done
}

func registerClient(c *Client) {
	clientsMu.Lock()
	defer clientsMu.Unlock()
	clients[c.id] = c
	// send list of peers to the new client
	peers := make([]string, 0, len(clients)-1)
	for id := range clients {
		if id != c.id {
			peers = append(peers, id)
		}
	}
	info := map[string]interface{}{
		"type":  "peers",
		"peers": peers,
	}
	c.send <- info
}

func unregisterClient(c *Client) {
	clientsMu.Lock()
	defer clientsMu.Unlock()
	delete(clients, c.id)
	// notify others
	broadcastExcept(map[string]interface{}{
		"type":    "peer-leave",
		"peer_id": c.id,
	}, c.id)
	c.conn.Close()
}

func clientWriter(c *Client) {
	for msg := range c.send {
		if err := c.conn.WriteJSON(msg); err != nil {
			log.Println("write:", err)
			return
		}
	}
}

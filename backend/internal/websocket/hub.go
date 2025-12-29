package websocket

import (
	"encoding/json"
	"log"
)

type Hub struct {
	clients    map[string]map[*Client]bool
	broadcast  chan Message
	register   chan *Client
	unregister chan *Client
}

type Message struct {
	EndpointID string      `json:"endpoint_id"`
	Type       string      `json:"type"`
	Data       interface{} `json:"data"`
}

func NewHub() *Hub {
	return &Hub{
		clients:    make(map[string]map[*Client]bool),
		broadcast:  make(chan Message),
		register:   make(chan *Client),
		unregister: make(chan *Client),
	}
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			if h.clients[client.endpointID] == nil {
				h.clients[client.endpointID] = make(map[*Client]bool)
			}
			h.clients[client.endpointID][client] = true
			log.Printf("Client connected to endpoint: %s", client.endpointID)

		case client := <-h.unregister:
			if h.clients[client.endpointID] != nil {
				if _, ok := h.clients[client.endpointID][client]; ok {
					delete(h.clients[client.endpointID], client)
					close(client.send)
					if len(h.clients[client.endpointID]) == 0 {
						delete(h.clients, client.endpointID)
					}
					log.Printf("Client disconnected from endpoint: %s", client.endpointID)
				}
			}

		case message := <-h.broadcast:
			if clients, ok := h.clients[message.EndpointID]; ok {
				data, err := json.Marshal(message)
				if err != nil {
					log.Printf("Error marshaling message: %v", err)
					continue
				}
				for client := range clients {
					select {
					case client.send <- data:
					default:
						close(client.send)
						delete(clients, client)
					}
				}
			}
		}
	}
}

func (h *Hub) BroadcastToEndpoint(endpointID string, data interface{}) {
	h.broadcast <- Message{
		EndpointID: endpointID,
		Type:       "new_request",
		Data:       data,
	}
}

func (h *Hub) Register(client *Client) {
	h.register <- client
}


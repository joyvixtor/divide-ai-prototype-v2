package websocket

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
	"github.com/labstack/echo/v4"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true // Permitir conexões de qualquer origem em desenvolvimento
	},
}

type Hub struct {
	// Mapa de clientes conectados por sessão de mesa
	sessions map[string]map[*Client]bool
	// Canal para registrar clientes
	register chan *Client
	// Canal para desregistrar clientes
	unregister chan *Client
	// Canal para broadcast de mensagens
	broadcast chan []byte
	// Mutex para operações thread-safe
	mutex sync.RWMutex
}

type Client struct {
	// Conexão WebSocket
	conn *websocket.Conn
	// ID da sessão da mesa
	sessionID string
	// ID do cliente
	clientID string
	// Canal para enviar mensagens para este cliente
	send chan []byte
	// Referência para o hub
	hub *Hub
}

type Message struct {
	Type      string      `json:"type"`
	SessionID string      `json:"sessionId"`
	ClientID  string      `json:"clientId"`
	Data      interface{} `json:"data"`
	Timestamp string      `json:"timestamp"`
}

func NewHub() *Hub {
	return &Hub{
		sessions:   make(map[string]map[*Client]bool),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		broadcast:  make(chan []byte),
	}
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.mutex.Lock()
			if h.sessions[client.sessionID] == nil {
				h.sessions[client.sessionID] = make(map[*Client]bool)
			}
			h.sessions[client.sessionID][client] = true
			h.mutex.Unlock()

			log.Printf("Cliente %s conectado na sessão %s", client.clientID, client.sessionID)

			// Notificar outros clientes da sessão sobre a nova conexão
			h.BroadcastToSession(client.sessionID, Message{
				Type:      "client_connected",
				SessionID: client.sessionID,
				ClientID:  client.clientID,
				Data:      map[string]string{"message": "Cliente conectado"},
			})

		case client := <-h.unregister:
			h.mutex.Lock()
			if clients, ok := h.sessions[client.sessionID]; ok {
				if _, ok := clients[client]; ok {
					delete(clients, client)
					close(client.send)

					// Se não há mais clientes na sessão, remove a sessão
					if len(clients) == 0 {
						delete(h.sessions, client.sessionID)
					}
				}
			}
			h.mutex.Unlock()

			log.Printf("Cliente %s desconectado da sessão %s", client.clientID, client.sessionID)

			// Notificar outros clientes da sessão sobre a desconexão
			h.BroadcastToSession(client.sessionID, Message{
				Type:      "client_disconnected",
				SessionID: client.sessionID,
				ClientID:  client.clientID,
				Data:      map[string]string{"message": "Cliente desconectado"},
			})

		case message := <-h.broadcast:
			var msg Message
			if err := json.Unmarshal(message, &msg); err != nil {
				log.Printf("Erro ao fazer unmarshal da mensagem: %v", err)
				continue
			}

			h.BroadcastToSession(msg.SessionID, msg)
		}
	}
}

func (h *Hub) BroadcastToSession(sessionID string, message Message) {
	h.mutex.RLock()
	clients, ok := h.sessions[sessionID]
	h.mutex.RUnlock()

	if !ok {
		return
	}

	messageBytes, err := json.Marshal(message)
	if err != nil {
		log.Printf("Erro ao fazer marshal da mensagem: %v", err)
		return
	}

	for client := range clients {
		select {
		case client.send <- messageBytes:
		default:
			close(client.send)
			delete(clients, client)
		}
	}
}

func (h *Hub) HandleWebSocket(c echo.Context) error {
	sessionID := c.QueryParam("sessionId")
	clientID := c.QueryParam("clientId")

	if sessionID == "" || clientID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "sessionId e clientId são obrigatórios",
		})
	}

	conn, err := upgrader.Upgrade(c.Response(), c.Request(), nil)
	if err != nil {
		log.Printf("Erro ao fazer upgrade da conexão: %v", err)
		return err
	}

	client := &Client{
		conn:      conn,
		sessionID: sessionID,
		clientID:  clientID,
		send:      make(chan []byte, 256),
		hub:       h,
	}

	client.hub.register <- client

	// Inicia goroutines para leitura e escrita
	go client.writePump()
	go client.readPump()

	return nil
}

func (c *Client) readPump() {
	defer func() {
		c.hub.unregister <- c
		c.conn.Close()
	}()

	for {
		_, message, err := c.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("Erro na conexão WebSocket: %v", err)
			}
			break
		}

		// Processar mensagem recebida
		var msg Message
		if err := json.Unmarshal(message, &msg); err == nil {
			msg.SessionID = c.sessionID
			msg.ClientID = c.clientID

			// Reenviar mensagem para todos os clientes da sessão
			if msgBytes, err := json.Marshal(msg); err == nil {
				c.hub.broadcast <- msgBytes
			}
		}
	}
}

func (c *Client) writePump() {
	defer c.conn.Close()

	for {
		select {
		case message, ok := <-c.send:
			if !ok {
				c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			if err := c.conn.WriteMessage(websocket.TextMessage, message); err != nil {
				log.Printf("Erro ao enviar mensagem: %v", err)
				return
			}
		}
	}
}

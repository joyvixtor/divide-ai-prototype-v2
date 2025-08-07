package handlers

import (
	"database/sql"
	"net/http"
	"strconv"
	"time"

	"divide-ai-backend/internal/db"
	"divide-ai-backend/internal/websocket"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

type Handler struct {
	queries *db.Queries
	hub     *websocket.Hub
}

func NewHandler(database *sql.DB, hub *websocket.Hub) *Handler {
	return &Handler{
		queries: db.New(database),
		hub:     hub,
	}
}

// Helper function
func parseInt64(str string) int64 {
	val, err := strconv.ParseInt(str, 10, 64)
	if err != nil {
		return 0
	}
	return val
}

// Estruturas de resposta
type TableResponse struct {
	ID            int64                 `json:"id"`
	RestaurantID  int64                 `json:"restaurant_id"`
	TableNumber   int64                 `json:"table_number"`
	Capacity      int64                 `json:"capacity"`
	QrCode        string                `json:"qr_code"`
	Status        string                `json:"status"`
	ActiveSession *TableSessionResponse `json:"active_session,omitempty"`
}

type TableSessionResponse struct {
	ID          int64                   `json:"id"`
	TableID     int64                   `json:"table_id"`
	SessionCode string                  `json:"session_code"`
	Status      string                  `json:"status"`
	StartedAt   time.Time               `json:"started_at"`
	TotalAmount float64                 `json:"total_amount"`
	Clients     []SessionClientResponse `json:"clients"`
}

type SessionClientResponse struct {
	ID            int64     `json:"id"`
	SessionID     int64     `json:"session_id"`
	ClientName    string    `json:"client_name"`
	ClientPhone   *string   `json:"client_phone"`
	JoinedAt      time.Time `json:"joined_at"`
	PaymentStatus string    `json:"payment_status"`
	TotalAmount   float64   `json:"total_amount"`
}

type OrderResponse struct {
	ID                  int64                `json:"id"`
	SessionID           int64                `json:"session_id"`
	ClientID            int64                `json:"client_id"`
	ClientName          string               `json:"client_name"`
	MenuItemID          int64                `json:"menu_item_id"`
	ItemName            string               `json:"item_name"`
	Quantity            int64                `json:"quantity"`
	UnitPrice           float64              `json:"unit_price"`
	TotalPrice          float64              `json:"total_price"`
	Status              string               `json:"status"`
	SpecialInstructions *string              `json:"special_instructions"`
	CreatedAt           time.Time            `json:"created_at"`
	Splits              []OrderSplitResponse `json:"splits,omitempty"`
}

type OrderSplitResponse struct {
	ID              int64   `json:"id"`
	OrderID         int64   `json:"order_id"`
	ClientID        int64   `json:"client_id"`
	ClientName      string  `json:"client_name"`
	SplitPercentage float64 `json:"split_percentage"`
	Amount          float64 `json:"amount"`
}

type MenuCategoryResponse struct {
	ID           int64              `json:"id"`
	Name         string             `json:"name"`
	Description  *string            `json:"description"`
	DisplayOrder int64              `json:"display_order"`
	Items        []MenuItemResponse `json:"items"`
}

type MenuItemResponse struct {
	ID              int64   `json:"id"`
	CategoryID      int64   `json:"category_id"`
	Name            string  `json:"name"`
	Description     *string `json:"description"`
	Price           float64 `json:"price"`
	ImageUrl        *string `json:"image_url"`
	IsAvailable     bool    `json:"is_available"`
	PreparationTime int64   `json:"preparation_time"`
}

// Estruturas de request
type JoinSessionRequest struct {
	ClientName  string `json:"client_name" validate:"required"`
	ClientPhone string `json:"client_phone"`
}

type CreateOrderRequest struct {
	MenuItemID          int64   `json:"menu_item_id" validate:"required"`
	Quantity            int64   `json:"quantity" validate:"required,min=1"`
	SpecialInstructions string  `json:"special_instructions"`
	Collaborators       []int64 `json:"collaborators"` // IDs dos clientes colaboradores
}

type UpdateOrderStatusRequest struct {
	Status string `json:"status" validate:"required"`
}

type UpdatePaymentStatusRequest struct {
	PaymentMethod string  `json:"payment_method" validate:"required"`
	Amount        float64 `json:"amount" validate:"required,min=0"`
}

// ===== HANDLERS DE MESAS =====

// GET /api/tables - Lista todas as mesas com suas sessões ativas
func (h *Handler) GetTables(c echo.Context) error {
	restaurantID := int64(1) // Por enquanto fixo, mas pode ser dinâmico

	tables, err := h.queries.GetTables(c.Request().Context(), restaurantID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Erro ao buscar mesas",
		})
	}

	var response []TableResponse
	for _, table := range tables {
		tableResp := TableResponse{
			ID:           table.ID,
			RestaurantID: table.RestaurantID,
			TableNumber:  table.TableNumber,
			Capacity:     table.Capacity,
			QrCode:       table.QrCode,
			Status:       table.Status,
		}

		// Buscar sessão ativa se existir
		session, err := h.queries.GetActiveTableSession(c.Request().Context(), table.ID)
		if err == nil {
			// Buscar clientes da sessão
			clients, _ := h.queries.GetSessionClients(c.Request().Context(), session.ID)
			var clientsResp []SessionClientResponse
			for _, client := range clients {
				joinedAt := client.JoinedAt.Time
				if !client.JoinedAt.Valid {
					joinedAt = time.Now()
				}

				totalAmount := client.TotalAmount.Float64
				if !client.TotalAmount.Valid {
					totalAmount = 0.0
				}

				clientPhone := ""
				if client.ClientPhone.Valid {
					clientPhone = client.ClientPhone.String
				}

				clientsResp = append(clientsResp, SessionClientResponse{
					ID:            client.ID,
					SessionID:     client.SessionID,
					ClientName:    client.ClientName,
					ClientPhone:   &clientPhone,
					JoinedAt:      joinedAt,
					PaymentStatus: client.PaymentStatus,
					TotalAmount:   totalAmount,
				})
			}

			startedAt := session.StartedAt.Time
			if !session.StartedAt.Valid {
				startedAt = time.Now()
			}

			sessionTotalAmount := session.TotalAmount.Float64
			if !session.TotalAmount.Valid {
				sessionTotalAmount = 0.0
			}

			tableResp.ActiveSession = &TableSessionResponse{
				ID:          session.ID,
				TableID:     session.TableID,
				SessionCode: session.SessionCode,
				Status:      session.Status,
				StartedAt:   startedAt,
				TotalAmount: sessionTotalAmount,
				Clients:     clientsResp,
			}
		}

		response = append(response, tableResp)
	}

	return c.JSON(http.StatusOK, response)
}

// GET /api/tables/:qrCode/session - Inicia ou retorna sessão da mesa pelo QR Code
func (h *Handler) GetOrCreateTableSession(c echo.Context) error {
	qrCode := c.Param("qrCode")

	// Buscar mesa pelo QR Code
	table, err := h.queries.GetTableByQRCode(c.Request().Context(), qrCode)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{
			"error": "Mesa não encontrada",
		})
	}

	// Verificar se já existe uma sessão ativa
	session, err := h.queries.GetActiveTableSession(c.Request().Context(), table.ID)
	if err != nil {
		// Criar nova sessão
		sessionCode := uuid.New().String()
		newSession, err := h.queries.CreateTableSession(c.Request().Context(), db.CreateTableSessionParams{
			TableID:     table.ID,
			SessionCode: sessionCode,
			Status:      "active",
		})
		if err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{
				"error": "Erro ao criar sessão",
			})
		}
		session = newSession

		// Atualizar status da mesa
		h.queries.UpdateTableStatus(c.Request().Context(), db.UpdateTableStatusParams{
			Status: "occupied",
			ID:     table.ID,
		})
	}

	// Buscar clientes da sessão
	clients, _ := h.queries.GetSessionClients(c.Request().Context(), session.ID)
	var clientsResp []SessionClientResponse
	for _, client := range clients {
		joinedAt := client.JoinedAt.Time
		if !client.JoinedAt.Valid {
			joinedAt = time.Now()
		}

		totalAmount := client.TotalAmount.Float64
		if !client.TotalAmount.Valid {
			totalAmount = 0.0
		}

		clientPhone := ""
		if client.ClientPhone.Valid {
			clientPhone = client.ClientPhone.String
		}

		clientsResp = append(clientsResp, SessionClientResponse{
			ID:            client.ID,
			SessionID:     client.SessionID,
			ClientName:    client.ClientName,
			ClientPhone:   &clientPhone,
			JoinedAt:      joinedAt,
			PaymentStatus: client.PaymentStatus,
			TotalAmount:   totalAmount,
		})
	}

	startedAt := session.StartedAt.Time
	if !session.StartedAt.Valid {
		startedAt = time.Now()
	}

	sessionTotalAmount := session.TotalAmount.Float64
	if !session.TotalAmount.Valid {
		sessionTotalAmount = 0.0
	}

	response := TableSessionResponse{
		ID:          session.ID,
		TableID:     session.TableID,
		SessionCode: session.SessionCode,
		Status:      session.Status,
		StartedAt:   startedAt,
		TotalAmount: sessionTotalAmount,
		Clients:     clientsResp,
	}

	return c.JSON(http.StatusOK, response)
}

// POST /api/sessions/:sessionCode/join - Cliente entra na sessão
func (h *Handler) JoinSession(c echo.Context) error {
	sessionCode := c.Param("sessionCode")

	var req JoinSessionRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Dados inválidos",
		})
	}

	// Buscar sessão
	session, err := h.queries.GetTableSessionByCode(c.Request().Context(), sessionCode)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{
			"error": "Sessão não encontrada",
		})
	}

	if session.Status != "active" {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Sessão não está ativa",
		})
	}

	// Adicionar cliente à sessão
	client, err := h.queries.AddClientToSession(c.Request().Context(), db.AddClientToSessionParams{
		SessionID:   session.ID,
		ClientName:  req.ClientName,
		ClientPhone: sql.NullString{String: req.ClientPhone, Valid: req.ClientPhone != ""},
	})
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Erro ao adicionar cliente à sessão",
		})
	}

	// Notificar via WebSocket
	h.hub.BroadcastToSession(sessionCode, websocket.Message{
		Type:      "client_joined",
		SessionID: sessionCode,
		ClientID:  string(rune(client.ID)),
		Data: map[string]interface{}{
			"client": map[string]interface{}{
				"id":   client.ID,
				"name": client.ClientName,
			},
		},
	})

	joinedAt := client.JoinedAt.Time
	if !client.JoinedAt.Valid {
		joinedAt = time.Now()
	}

	totalAmount := client.TotalAmount.Float64
	if !client.TotalAmount.Valid {
		totalAmount = 0.0
	}

	clientPhone := ""
	if client.ClientPhone.Valid {
		clientPhone = client.ClientPhone.String
	}

	response := SessionClientResponse{
		ID:            client.ID,
		SessionID:     client.SessionID,
		ClientName:    client.ClientName,
		ClientPhone:   &clientPhone,
		JoinedAt:      joinedAt,
		PaymentStatus: client.PaymentStatus,
		TotalAmount:   totalAmount,
	}

	return c.JSON(http.StatusCreated, response)
}

// ===== HANDLERS DE MENU =====

// GET /api/menu - Lista todas as categorias e itens do menu
func (h *Handler) GetMenu(c echo.Context) error {
	restaurantID := int64(1) // Por enquanto fixo

	categories, err := h.queries.GetMenuCategories(c.Request().Context(), restaurantID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Erro ao buscar categorias do menu",
		})
	}

	var response []MenuCategoryResponse
	for _, category := range categories {
		items, err := h.queries.GetMenuItemsByCategory(c.Request().Context(), category.ID)
		if err != nil {
			continue
		}

		var itemsResp []MenuItemResponse
		for _, item := range items {
			price := item.Price

			description := ""
			if item.Description.Valid {
				description = item.Description.String
			}

			imageUrl := ""
			if item.ImageUrl.Valid {
				imageUrl = item.ImageUrl.String
			}

			preparationTime := item.PreparationTime.Int64
			if !item.PreparationTime.Valid {
				preparationTime = 15
			}

			isAvailable := item.IsAvailable.Bool
			if !item.IsAvailable.Valid {
				isAvailable = true
			}

			itemsResp = append(itemsResp, MenuItemResponse{
				ID:              item.ID,
				CategoryID:      item.CategoryID,
				Name:            item.Name,
				Description:     &description,
				Price:           price,
				ImageUrl:        &imageUrl,
				IsAvailable:     isAvailable,
				PreparationTime: preparationTime,
			})
		}

		categoryDescription := ""
		if category.Description.Valid {
			categoryDescription = category.Description.String
		}

		displayOrder := category.DisplayOrder.Int64
		if !category.DisplayOrder.Valid {
			displayOrder = 0
		}

		response = append(response, MenuCategoryResponse{
			ID:           category.ID,
			Name:         category.Name,
			Description:  &categoryDescription,
			DisplayOrder: displayOrder,
			Items:        itemsResp,
		})
	}

	return c.JSON(http.StatusOK, response)
}

// ===== HANDLERS DE PEDIDOS =====

// POST /api/sessions/:sessionCode/orders - Criar novo pedido
func (h *Handler) CreateOrder(c echo.Context) error {
	sessionCode := c.Param("sessionCode")
	clientIDStr := c.QueryParam("clientId")

	if clientIDStr == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "clientId é obrigatório",
		})
	}

	clientID := parseInt64(clientIDStr)
	if clientID == 0 {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "clientId inválido",
		})
	}

	var req CreateOrderRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Dados inválidos",
		})
	}

	// Buscar sessão
	session, err := h.queries.GetTableSessionByCode(c.Request().Context(), sessionCode)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{
			"error": "Sessão não encontrada",
		})
	}

	// Buscar item do menu
	menuItem, err := h.queries.GetMenuItemById(c.Request().Context(), req.MenuItemID)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{
			"error": "Item do menu não encontrado",
		})
	}

	// Calcular preços
	unitPrice := menuItem.Price
	totalPrice := unitPrice * float64(req.Quantity)

	// Criar pedido
	order, err := h.queries.CreateOrder(c.Request().Context(), db.CreateOrderParams{
		SessionID:           session.ID,
		ClientID:            clientID,
		MenuItemID:          req.MenuItemID,
		Quantity:            req.Quantity,
		UnitPrice:           unitPrice,
		TotalPrice:          totalPrice,
		SpecialInstructions: sql.NullString{String: req.SpecialInstructions, Valid: req.SpecialInstructions != ""},
	})
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Erro ao criar pedido",
		})
	}

	// Se há colaboradores, criar splits
	if len(req.Collaborators) > 0 {
		// Incluir o cliente que fez o pedido
		allClients := append([]int64{clientID}, req.Collaborators...)
		splitPercentage := 100.0 / float64(len(allClients))
		splitAmount := totalPrice / float64(len(allClients))

		for _, collaboratorID := range allClients {
			h.queries.CreateOrderSplit(c.Request().Context(), db.CreateOrderSplitParams{
				OrderID:         order.ID,
				ClientID:        collaboratorID,
				SplitPercentage: splitPercentage,
				Amount:          splitAmount,
			})
		}
	} else {
		// Apenas o cliente que fez o pedido paga 100%
		h.queries.CreateOrderSplit(c.Request().Context(), db.CreateOrderSplitParams{
			OrderID:         order.ID,
			ClientID:        clientID,
			SplitPercentage: 100.0,
			Amount:          totalPrice,
		})
	}

	// Notificar via WebSocket
	h.hub.BroadcastToSession(sessionCode, websocket.Message{
		Type:      "new_order",
		SessionID: sessionCode,
		ClientID:  clientIDStr,
		Data: map[string]interface{}{
			"order": map[string]interface{}{
				"id":        order.ID,
				"item_name": menuItem.Name,
				"quantity":  req.Quantity,
				"price":     totalPrice,
			},
		},
	})

	createdAt := order.CreatedAt.Time
	if !order.CreatedAt.Valid {
		createdAt = time.Now()
	}

	specialInstructions := ""
	if order.SpecialInstructions.Valid {
		specialInstructions = order.SpecialInstructions.String
	}

	response := OrderResponse{
		ID:                  order.ID,
		SessionID:           order.SessionID,
		ClientID:            order.ClientID,
		MenuItemID:          order.MenuItemID,
		ItemName:            menuItem.Name,
		Quantity:            order.Quantity,
		UnitPrice:           order.UnitPrice,
		TotalPrice:          order.TotalPrice,
		Status:              order.Status,
		SpecialInstructions: &specialInstructions,
		CreatedAt:           createdAt,
	}

	return c.JSON(http.StatusCreated, response)
}

// GET /api/sessions/:sessionCode/orders - Listar pedidos da sessão
func (h *Handler) GetSessionOrders(c echo.Context) error {
	sessionCode := c.Param("sessionCode")
	clientIDStr := c.QueryParam("clientId") // Filtro opcional

	// Buscar sessão
	session, err := h.queries.GetTableSessionByCode(c.Request().Context(), sessionCode)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{
			"error": "Sessão não encontrada",
		})
	}

	// Buscar pedidos da sessão
	orders, err := h.queries.GetOrdersBySession(c.Request().Context(), session.ID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Erro ao buscar pedidos",
		})
	}

	var response []OrderResponse
	for _, order := range orders {
		// Se há filtro por cliente, aplicar
		if clientIDStr != "" {
			clientID := parseInt64(clientIDStr)
			if order.ClientID != clientID {
				continue
			}
		}

		createdAt := order.CreatedAt.Time
		if !order.CreatedAt.Valid {
			createdAt = time.Now()
		}

		specialInstructions := ""
		if order.SpecialInstructions.Valid {
			specialInstructions = order.SpecialInstructions.String
		}

		// Buscar splits do pedido
		splits, _ := h.queries.GetOrderSplits(c.Request().Context(), order.ID)
		var splitsResp []OrderSplitResponse
		for _, split := range splits {
			splitsResp = append(splitsResp, OrderSplitResponse{
				ID:              split.ID,
				OrderID:         split.OrderID,
				ClientID:        split.ClientID,
				ClientName:      split.ClientName,
				SplitPercentage: split.SplitPercentage,
				Amount:          split.Amount,
			})
		}

		response = append(response, OrderResponse{
			ID:                  order.ID,
			SessionID:           order.SessionID,
			ClientID:            order.ClientID,
			ClientName:          order.ClientName,
			MenuItemID:          order.MenuItemID,
			ItemName:            order.ItemName,
			Quantity:            order.Quantity,
			UnitPrice:           order.UnitPrice,
			TotalPrice:          order.TotalPrice,
			Status:              order.Status,
			SpecialInstructions: &specialInstructions,
			CreatedAt:           createdAt,
			Splits:              splitsResp,
		})
	}

	return c.JSON(http.StatusOK, response)
}

// PUT /api/orders/:orderId/status - Atualizar status do pedido (admin)
func (h *Handler) UpdateOrderStatus(c echo.Context) error {
	orderIDStr := c.Param("orderId")
	orderID := parseInt64(orderIDStr)

	if orderID == 0 {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "ID do pedido inválido",
		})
	}

	var req UpdateOrderStatusRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Dados inválidos",
		})
	}

	// Atualizar status
	err := h.queries.UpdateOrderStatus(c.Request().Context(), db.UpdateOrderStatusParams{
		Status: req.Status,
		ID:     orderID,
	})
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Erro ao atualizar status do pedido",
		})
	}

	return c.JSON(http.StatusOK, map[string]string{
		"message": "Status atualizado com sucesso",
	})
}

// ===== HANDLERS DE PAGAMENTO =====

// POST /api/clients/:clientId/payment - Processar pagamento do cliente
func (h *Handler) ProcessPayment(c echo.Context) error {
	clientIDStr := c.Param("clientId")
	clientID := parseInt64(clientIDStr)

	if clientID == 0 {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "ID do cliente inválido",
		})
	}

	var req UpdatePaymentStatusRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Dados inválidos",
		})
	}

	// Atualizar status de pagamento do cliente
	err := h.queries.UpdateClientPaymentStatus(c.Request().Context(), db.UpdateClientPaymentStatusParams{
		PaymentStatus: "paid",
		TotalAmount:   sql.NullFloat64{Float64: req.Amount, Valid: true},
		ID:            clientID,
	})
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Erro ao atualizar pagamento",
		})
	}

	// TODO: Verificar se todos os clientes da sessão pagaram para encerrar a sessão

	return c.JSON(http.StatusOK, map[string]string{
		"message": "Pagamento processado com sucesso",
	})
}

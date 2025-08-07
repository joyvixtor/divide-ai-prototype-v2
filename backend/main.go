package main

import (
	"database/sql"
	"log"
	"os"

	"divide-ai-backend/internal/handlers"
	"divide-ai-backend/internal/websocket"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	_ "github.com/mattn/go-sqlite3"
)

func main() {
	// Conectar ao banco de dados
	db, err := sql.Open("sqlite3", "../database/database.db")
	if err != nil {
		log.Fatal("Erro ao conectar com o banco de dados:", err)
	}
	defer db.Close()

	// Criar tabelas se não existirem
	if err := createTables(db); err != nil {
		log.Fatal("Erro ao criar tabelas:", err)
	}

	// Criar hub WebSocket
	hub := websocket.NewHub()
	go hub.Run()

	// Criar handlers
	h := handlers.NewHandler(db, hub)

	// Configurar Echo
	e := echo.New()

	// Middleware
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	// Configuração específica de CORS para permitir frontend admin e client
	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: []string{
			"http://localhost:3000", // Admin frontend
			"http://localhost:3001", // Client frontend
		},
		AllowMethods: []string{
			echo.GET,
			echo.POST,
			echo.PUT,
			echo.DELETE,
			echo.OPTIONS,
		},
		AllowHeaders: []string{
			echo.HeaderOrigin,
			echo.HeaderContentType,
			echo.HeaderAccept,
			echo.HeaderAuthorization,
		},
		AllowCredentials: true,
	}))

	// Rotas de API
	api := e.Group("/api")

	// ===== ROTAS DE MESAS =====
	api.GET("/tables", h.GetTables)
	api.GET("/tables/:qrCode/session", h.GetOrCreateTableSession)

	// ===== ROTAS DE SESSÕES =====
	api.POST("/sessions/:sessionCode/join", h.JoinSession)
	api.GET("/sessions/:sessionCode/orders", h.GetSessionOrders)
	api.POST("/sessions/:sessionCode/orders", h.CreateOrder)

	// ===== ROTAS DE MENU =====
	api.GET("/menu", h.GetMenu)

	// ===== ROTAS DE PEDIDOS =====
	api.PUT("/orders/:orderId/status", h.UpdateOrderStatus)

	// ===== ROTAS DE PAGAMENTO =====
	api.POST("/clients/:clientId/payment", h.ProcessPayment)

	// WebSocket para comunicação em tempo real
	e.GET("/ws", hub.HandleWebSocket)

	// Definir porta
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// Iniciar servidor
	log.Printf("Servidor iniciado na porta %s", port)
	e.Logger.Fatal(e.Start(":" + port))
}

func createTables(db *sql.DB) error {
	schemaSQL := `
		CREATE TABLE IF NOT EXISTS restaurants (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
		);

		CREATE TABLE IF NOT EXISTS tables (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			restaurant_id INTEGER NOT NULL,
			table_number INTEGER NOT NULL,
			capacity INTEGER NOT NULL DEFAULT 4,
			qr_code TEXT UNIQUE NOT NULL,
			status TEXT NOT NULL DEFAULT 'available',
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (restaurant_id) REFERENCES restaurants(id),
			UNIQUE(restaurant_id, table_number)
		);

		CREATE TABLE IF NOT EXISTS menu_categories (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			restaurant_id INTEGER NOT NULL,
			name TEXT NOT NULL,
			description TEXT,
			display_order INTEGER DEFAULT 0,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (restaurant_id) REFERENCES restaurants(id)
		);

		CREATE TABLE IF NOT EXISTS menu_items (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			restaurant_id INTEGER NOT NULL,
			category_id INTEGER NOT NULL,
			name TEXT NOT NULL,
			description TEXT,
			price DECIMAL(10,2) NOT NULL,
			image_url TEXT,
			is_available BOOLEAN DEFAULT true,
			preparation_time INTEGER DEFAULT 15,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (restaurant_id) REFERENCES restaurants(id),
			FOREIGN KEY (category_id) REFERENCES menu_categories(id)
		);

		CREATE TABLE IF NOT EXISTS table_sessions (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			table_id INTEGER NOT NULL,
			session_code TEXT UNIQUE NOT NULL,
			status TEXT NOT NULL DEFAULT 'active',
			started_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			completed_at DATETIME,
			total_amount DECIMAL(10,2) DEFAULT 0.00,
			FOREIGN KEY (table_id) REFERENCES tables(id)
		);

		CREATE TABLE IF NOT EXISTS session_clients (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			session_id INTEGER NOT NULL,
			client_name TEXT NOT NULL,
			client_phone TEXT,
			joined_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			payment_status TEXT NOT NULL DEFAULT 'pending',
			total_amount DECIMAL(10,2) DEFAULT 0.00,
			FOREIGN KEY (session_id) REFERENCES table_sessions(id)
		);

		CREATE TABLE IF NOT EXISTS orders (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			session_id INTEGER NOT NULL,
			client_id INTEGER NOT NULL,
			menu_item_id INTEGER NOT NULL,
			quantity INTEGER NOT NULL DEFAULT 1,
			unit_price DECIMAL(10,2) NOT NULL,
			total_price DECIMAL(10,2) NOT NULL,
			status TEXT NOT NULL DEFAULT 'pending',
			special_instructions TEXT,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (session_id) REFERENCES table_sessions(id),
			FOREIGN KEY (client_id) REFERENCES session_clients(id),
			FOREIGN KEY (menu_item_id) REFERENCES menu_items(id)
		);

		CREATE TABLE IF NOT EXISTS order_splits (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			order_id INTEGER NOT NULL,
			client_id INTEGER NOT NULL,
			split_percentage DECIMAL(5,2) NOT NULL,
			amount DECIMAL(10,2) NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (order_id) REFERENCES orders(id),
			FOREIGN KEY (client_id) REFERENCES session_clients(id)
		);

		-- Dados de exemplo
		INSERT OR IGNORE INTO restaurants (id, name) VALUES (1, 'Restaurante Demo');

		INSERT OR IGNORE INTO menu_categories (restaurant_id, name, description, display_order) VALUES 
		(1, 'Entradas', 'Pratos para começar bem a refeição', 1),
		(1, 'Pratos Principais', 'Nossos pratos principais', 2),
		(1, 'Bebidas', 'Bebidas geladas e quentes', 3),
		(1, 'Sobremesas', 'Para finalizar com chave de ouro', 4);

		INSERT OR IGNORE INTO menu_items (restaurant_id, category_id, name, description, price, preparation_time) VALUES 
		(1, 1, 'Bruschetta', 'Pão italiano com tomate, manjericão e queijo', 15.90, 10),
		(1, 1, 'Bolinho de Bacalhau', 'Porção com 6 unidades', 22.90, 15),
		(1, 2, 'Lasanha Bolonhesa', 'Lasanha tradicional com molho bolonhesa', 32.90, 25),
		(1, 2, 'Salmão Grelhado', 'Salmão com legumes e arroz', 45.90, 20),
		(1, 3, 'Coca-Cola', 'Refrigerante 350ml', 6.90, 2),
		(1, 3, 'Suco de Laranja', 'Suco natural 300ml', 8.90, 5),
		(1, 4, 'Pudim de Leite', 'Pudim caseiro', 12.90, 5),
		(1, 4, 'Brownie com Sorvete', 'Brownie quente com sorvete', 18.90, 8);

		INSERT OR IGNORE INTO tables (restaurant_id, table_number, capacity, qr_code) VALUES 
		(1, 1, 4, 'QR_TABLE_001'),
		(1, 2, 2, 'QR_TABLE_002'),
		(1, 3, 6, 'QR_TABLE_003'),
		(1, 4, 4, 'QR_TABLE_004'),
		(1, 5, 8, 'QR_TABLE_005');
	`

	_, err := db.Exec(schemaSQL)
	return err
}

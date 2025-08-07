-- Schema para o sistema de gerenciamento de mesas
-- SQLite Database

-- Tabela de restaurantes
CREATE TABLE restaurants (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- Tabela de mesas
CREATE TABLE tables (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    restaurant_id INTEGER NOT NULL,
    table_number INTEGER NOT NULL,
    capacity INTEGER NOT NULL DEFAULT 4,
    qr_code TEXT UNIQUE NOT NULL,
    status TEXT NOT NULL DEFAULT 'available', -- available, occupied, maintenance
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (restaurant_id) REFERENCES restaurants(id),
    UNIQUE(restaurant_id, table_number)
);

-- Tabela de categorias de itens do menu
CREATE TABLE menu_categories (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    restaurant_id INTEGER NOT NULL,
    name TEXT NOT NULL,
    description TEXT,
    display_order INTEGER DEFAULT 0,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (restaurant_id) REFERENCES restaurants(id)
);

-- Tabela de itens do menu
CREATE TABLE menu_items (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    restaurant_id INTEGER NOT NULL,
    category_id INTEGER NOT NULL,
    name TEXT NOT NULL,
    description TEXT,
    price DECIMAL(10,2) NOT NULL,
    image_url TEXT,
    is_available BOOLEAN DEFAULT true,
    preparation_time INTEGER DEFAULT 15, -- em minutos
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (restaurant_id) REFERENCES restaurants(id),
    FOREIGN KEY (category_id) REFERENCES menu_categories(id)
);

-- Tabela de sessões de mesa
CREATE TABLE table_sessions (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    table_id INTEGER NOT NULL,
    session_code TEXT UNIQUE NOT NULL, -- código único para a sessão
    status TEXT NOT NULL DEFAULT 'active', -- active, completed, cancelled
    started_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    completed_at DATETIME,
    total_amount DECIMAL(10,2) DEFAULT 0.00,
    FOREIGN KEY (table_id) REFERENCES tables(id)
);

-- Tabela de clientes na sessão
CREATE TABLE session_clients (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    session_id INTEGER NOT NULL,
    client_name TEXT NOT NULL,
    client_phone TEXT,
    joined_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    payment_status TEXT NOT NULL DEFAULT 'pending', -- pending, paid
    total_amount DECIMAL(10,2) DEFAULT 0.00,
    FOREIGN KEY (session_id) REFERENCES table_sessions(id)
);

-- Tabela de pedidos
CREATE TABLE orders (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    session_id INTEGER NOT NULL,
    client_id INTEGER NOT NULL,
    menu_item_id INTEGER NOT NULL,
    quantity INTEGER NOT NULL DEFAULT 1,
    unit_price DECIMAL(10,2) NOT NULL,
    total_price DECIMAL(10,2) NOT NULL,
    status TEXT NOT NULL DEFAULT 'pending', -- pending, preparing, ready, delivered
    special_instructions TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (session_id) REFERENCES table_sessions(id),
    FOREIGN KEY (client_id) REFERENCES session_clients(id),
    FOREIGN KEY (menu_item_id) REFERENCES menu_items(id)
);

-- Tabela de divisão de pedidos (colaboradores)
CREATE TABLE order_splits (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    order_id INTEGER NOT NULL,
    client_id INTEGER NOT NULL,
    split_percentage DECIMAL(5,2) NOT NULL, -- porcentagem que cada cliente vai pagar
    amount DECIMAL(10,2) NOT NULL, -- valor que este cliente vai pagar
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (order_id) REFERENCES orders(id),
    FOREIGN KEY (client_id) REFERENCES session_clients(id)
);

-- Tabela de pagamentos
CREATE TABLE payments (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    client_id INTEGER NOT NULL,
    session_id INTEGER NOT NULL,
    amount DECIMAL(10,2) NOT NULL,
    payment_method TEXT NOT NULL, -- cash, card, pix
    status TEXT NOT NULL DEFAULT 'pending', -- pending, completed, failed
    transaction_id TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    completed_at DATETIME,
    FOREIGN KEY (client_id) REFERENCES session_clients(id),
    FOREIGN KEY (session_id) REFERENCES table_sessions(id)
);

-- Índices para melhor performance
CREATE INDEX idx_tables_restaurant_id ON tables(restaurant_id);
CREATE INDEX idx_tables_qr_code ON tables(qr_code);
CREATE INDEX idx_menu_items_restaurant_id ON menu_items(restaurant_id);
CREATE INDEX idx_menu_items_category_id ON menu_items(category_id);
CREATE INDEX idx_table_sessions_table_id ON table_sessions(table_id);
CREATE INDEX idx_table_sessions_session_code ON table_sessions(session_code);
CREATE INDEX idx_session_clients_session_id ON session_clients(session_id);
CREATE INDEX idx_orders_session_id ON orders(session_id);
CREATE INDEX idx_orders_client_id ON orders(client_id);
CREATE INDEX idx_order_splits_order_id ON order_splits(order_id);
CREATE INDEX idx_payments_client_id ON payments(client_id);
CREATE INDEX idx_payments_session_id ON payments(session_id);

-- Dados de exemplo
INSERT INTO restaurants (name) VALUES ('Restaurante Demo');

INSERT INTO menu_categories (restaurant_id, name, description, display_order) VALUES 
(1, 'Entradas', 'Pratos para começar bem a refeição', 1),
(1, 'Pratos Principais', 'Nossos pratos principais', 2),
(1, 'Bebidas', 'Bebidas geladas e quentes', 3),
(1, 'Sobremesas', 'Para finalizar com chave de ouro', 4);

INSERT INTO menu_items (restaurant_id, category_id, name, description, price, preparation_time) VALUES 
-- Entradas
(1, 1, 'Bruschetta', 'Pão italiano com tomate, manjericão e queijo', 15.90, 10),
(1, 1, 'Bolinho de Bacalhau', 'Porção com 6 unidades', 22.90, 15),
-- Pratos Principais
(1, 2, 'Lasanha Bolonhesa', 'Lasanha tradicional com molho bolonhesa', 32.90, 25),
(1, 2, 'Salmão Grelhado', 'Salmão com legumes e arroz', 45.90, 20),
-- Bebidas
(1, 3, 'Coca-Cola', 'Refrigerante 350ml', 6.90, 2),
(1, 3, 'Suco de Laranja', 'Suco natural 300ml', 8.90, 5),
-- Sobremesas
(1, 4, 'Pudim de Leite', 'Pudim caseiro', 12.90, 5),
(1, 4, 'Brownie com Sorvete', 'Brownie quente com sorvete', 18.90, 8);

-- Mesas de exemplo
INSERT INTO tables (restaurant_id, table_number, capacity, qr_code) VALUES 
(1, 1, 4, 'QR_TABLE_001'),
(1, 2, 2, 'QR_TABLE_002'),
(1, 3, 6, 'QR_TABLE_003'),
(1, 4, 4, 'QR_TABLE_004'),
(1, 5, 8, 'QR_TABLE_005');

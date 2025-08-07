.PHONY: help install dev dev-backend dev-admin dev-client start start-full build build-admin build-client clean test db-migrate db-reset check-deps restart restart-admin debug-admin

# Variáveis
BACKEND_DIR = backend
ADMIN_DIR = admin-frontend
CLIENT_DIR = client-frontend
DATABASE_DIR = database

help: ## Mostra esta ajuda
	@echo "🚀 DIVIDE AI - Sistema de Gerenciamento de Mesas"
	@echo ""
	@echo "📋 COMANDOS PRINCIPAIS:"
	@echo "  make start-full    - Setup completo + execução (primeira vez)"
	@echo "  make start         - Executa todo o projeto"
	@echo "  make stop          - Para todos os serviços"
	@echo "  make restart       - Reinicia todo o projeto"
	@echo "  make status        - Verifica status dos serviços"
	@echo ""
	@echo "📋 TODOS OS COMANDOS DISPONÍVEIS:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-30s\033[0m %s\n", $$1, $$2}'

install: ## Instala todas as dependências
	@echo "📦 Instalando dependências..."
	cd $(BACKEND_DIR) && go mod download && go mod tidy
	cd $(ADMIN_DIR) && npm install && npm audit fix --force 2>/dev/null || true
	cd $(CLIENT_DIR) && npm install && npm audit fix --force 2>/dev/null || true
	@echo "✅ Dependências instaladas e vulnerabilidades corrigidas!"

dev: ## Executa todos os serviços em desenvolvimento
	@echo "🚀 Iniciando desenvolvimento..."
	make -j3 dev-backend dev-admin dev-client

dev-backend: ## Executa apenas o backend
	@echo "🔧 Iniciando backend..."
	cd $(BACKEND_DIR) && go run main.go

dev-admin: ## Executa apenas o frontend admin
	@echo "💻 Iniciando admin frontend..."
	cd $(ADMIN_DIR) && npm run dev

dev-client: ## Executa apenas o frontend cliente
	@echo "📱 Iniciando client frontend..."
	cd $(CLIENT_DIR) && npm run dev

check-deps: ## Verifica se as dependências estão instaladas
	@echo "🔍 Verificando dependências..."
	@if [ ! -d "$(BACKEND_DIR)/vendor" ] && [ ! -f "$(BACKEND_DIR)/go.sum" ]; then \
		echo "❌ Dependências do backend não encontradas. Execute 'make install'"; \
		exit 1; \
	fi
	@if [ ! -d "$(ADMIN_DIR)/node_modules" ]; then \
		echo "❌ Dependências do admin frontend não encontradas. Execute 'make install'"; \
		exit 1; \
	fi
	@if [ ! -d "$(CLIENT_DIR)/node_modules" ]; then \
		echo "❌ Dependências do client frontend não encontradas. Execute 'make install'"; \
		exit 1; \
	fi
	@echo "✅ Todas as dependências estão instaladas!"

start: check-deps ## 🚀 COMANDO PRINCIPAL: Executa todo o projeto (backend + frontends)
	@echo "🎯 Iniciando todo o projeto Divide AI..."
	@echo "📍 Backend: http://localhost:8080"
	@echo "📍 Admin Frontend: http://localhost:3000"
	@echo "📍 Client Frontend: http://localhost:3001"
	@echo ""
	@echo "💡 Para parar todos os serviços, pressione Ctrl+C"
	@echo ""
	make -j3 dev-backend dev-admin dev-client

start-full: ## 🚀 Setup completo + execução (instala deps, migra DB e executa)
	@echo "🔧 Preparando ambiente completo..."
	make install
	make sqlc-generate
	make db-migrate
	@echo ""
	@echo "🎯 Iniciando todo o projeto Divide AI..."
	make start

stop: ## Para todos os processos do projeto
	@echo "🛑 Parando todos os serviços..."
	@pkill -f "go run main.go" 2>/dev/null || true
	@pkill -f "npm run dev" 2>/dev/null || true
	@pkill -f "next dev" 2>/dev/null || true
	@echo "✅ Todos os serviços foram parados!"

restart: ## Para e reinicia todo o projeto
	@echo "🔄 Reiniciando projeto..."
	make stop
	sleep 2
	make start

restart-admin: ## Para e reinicia apenas o admin frontend
	@echo "🔄 Reiniciando admin frontend..."
	@pkill -f "npm run dev" 2>/dev/null || true
	@sleep 2
	@echo "🧹 Limpando cache do admin..."
	rm -rf $(ADMIN_DIR)/.next
	@echo "💻 Iniciando admin frontend..."
	cd $(ADMIN_DIR) && npm run dev

debug-admin: ## Debug do admin frontend (logs detalhados)
	@echo "🐛 Iniciando admin frontend em modo debug..."
	@pkill -f "npm run dev" 2>/dev/null || true
	@sleep 2
	rm -rf $(ADMIN_DIR)/.next
	cd $(ADMIN_DIR) && npm run dev -- --debug

status: ## Verifica o status dos serviços
	@echo "📊 Status dos serviços:"
	@echo "Backend (porta 8080):"
	@lsof -ti:8080 >/dev/null && echo "  ✅ Rodando" || echo "  ❌ Parado"
	@echo "Admin Frontend (porta 3000):"
	@lsof -ti:3000 >/dev/null && echo "  ✅ Rodando" || echo "  ❌ Parado"  
	@echo "Client Frontend (porta 3001):"
	@lsof -ti:3001 >/dev/null && echo "  ✅ Rodando" || echo "  ❌ Parado"

build: ## Build de produção
	@echo "🏗️ Building para produção..."
	cd $(BACKEND_DIR) && go build -o bin/server main.go
	cd $(ADMIN_DIR) && npm run build
	cd $(CLIENT_DIR) && npm run build
	@echo "✅ Build concluído!"

build-admin: ## Build apenas do admin frontend
	@echo "🏗️ Building admin frontend..."
	cd $(ADMIN_DIR) && npm run build
	@echo "✅ Admin frontend build concluído!"

build-client: ## Build apenas do client frontend
	@echo "🏗️ Building client frontend..."
	cd $(CLIENT_DIR) && npm run build
	@echo "✅ Client frontend build concluído!"

test: ## Executa os testes
	@echo "🧪 Executando testes..."
	cd $(BACKEND_DIR) && go test ./...
	cd $(ADMIN_DIR) && npm test
	cd $(CLIENT_DIR) && npm test

db-migrate: ## Executa migrações do banco
	@echo "🗄️ Executando migrações..."
	@if [ ! -f "$(DATABASE_DIR)/database.db" ]; then \
		echo "📄 Criando banco de dados..."; \
		sqlite3 $(DATABASE_DIR)/database.db < $(DATABASE_DIR)/schema.sql; \
		echo "✅ Banco de dados criado com schema!"; \
	else \
		echo "✅ Banco de dados já existe!"; \
	fi

db-reset: ## Reseta o banco de dados
	@echo "🗑️ Resetando banco de dados..."
	rm -f $(DATABASE_DIR)/database.db
	make db-migrate

clean: ## Limpa arquivos de build
	@echo "🧹 Limpando arquivos..."
	rm -rf $(BACKEND_DIR)/bin
	rm -rf $(ADMIN_DIR)/.next
	rm -rf $(CLIENT_DIR)/.next
	rm -rf $(ADMIN_DIR)/out
	rm -rf $(CLIENT_DIR)/out

sqlc-generate: ## Gera código SQLC
	@echo "⚡ Gerando código SQLC..."
	cd $(BACKEND_DIR) && sqlc generate

install-tools: ## Instala ferramentas necessárias
	@echo "🔧 Instalando ferramentas..."
	go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest
	@echo "✅ Ferramentas instaladas!"

setup: install-tools install sqlc-generate ## Setup completo do projeto

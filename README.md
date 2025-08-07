# Divide AI - Sistema de Gerenciamento de Mesas

Sistema completo para gerenciamento de mesas em restaurantes com divisão de contas e comunicação em tempo real.

## 🏗️ Arquitetura

- **Backend**: Golang + Echo Framework + SQLite + SQLC
- **Frontend Admin**: Next.js + Material-UI (Desktop)
- **Frontend Cliente**: Next.js + Material-UI (Mobile)
- **WebSockets**: Comunicação em tempo real
- **Automação**: Makefile

## 📁 Estrutura do Projeto

```
├── backend/              # API Golang
├── admin-frontend/       # Interface do administrador
├── client-frontend/      # Interface do cliente
├── database/            # Schemas e migrations
├── docs/               # Documentação
└── Makefile           # Comandos de automação
```

## 🚀 Funcionalidades

### Admin (Desktop)

- Visualização de todas as mesas
- Status em tempo real dos clientes
- Gerenciamento de pedidos
- Controle de pagamentos

### Cliente (Mobile)

- QR Code para entrar na sessão
- Cardápio interativo
- Divisão de contas
- Status dos pedidos em tempo real

## 🏃‍♂️ Como executar

```bash
# Instalar dependências
make install

# Executar desenvolvimento
make dev

# Executar produção
make prod
```

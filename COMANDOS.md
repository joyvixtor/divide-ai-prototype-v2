# 🚀 Comandos do Divide AI

## Comandos Principais (Use estes!)

### Para primeira execução:

```bash
make start-full
```

Este comando faz tudo automaticamente:

- Instala todas as dependências (Go, npm)
- Gera código SQLC
- Migra o banco de dados
- Executa todo o projeto

### Para execuções posteriores:

```bash
make start
```

Executa todo o projeto (backend + admin + client)

### Para parar tudo:

```bash
make stop
```

### Para reiniciar:

```bash
make restart
```

### Para verificar se está rodando:

```bash
make status
```

## URLs de Acesso

Após executar `make start` ou `make start-full`:

- **Backend API**: http://localhost:8080
- **Admin Dashboard**: http://localhost:3000
- **Client App (Mobile)**: http://localhost:3001

## Comandos Individuais

Se precisar executar apenas um serviço:

```bash
make dev-backend    # Apenas backend
make dev-admin      # Apenas admin frontend
make dev-client     # Apenas client frontend
```

## Outros Comandos Úteis

```bash
make help           # Mostra todos os comandos
make install        # Instala dependências
make build          # Build de produção
make clean          # Limpa arquivos de build
make test           # Executa testes
make db-reset       # Reseta banco de dados
```

## Exemplo de Uso

```bash
# Clone o repositório
git clone <repo>
cd divide-ai-prototype

# Primeira execução (faz tudo)
make start-full

# Parar quando terminar
make stop

# Próximas execuções
make start
```

## Troubleshooting

Se algo der errado:

1. Pare tudo: `make stop`
2. Limpe: `make clean`
3. Reinstale: `make install`
4. Execute novamente: `make start`

Ou simplesmente execute `make start-full` novamente.

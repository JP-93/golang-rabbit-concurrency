# Worker Pool com RabbitMQ

Aplicação Go que processa mensagens em massa utilizando um sistema de worker pool. As mensagens são consumidas da fila `tasks.in`, processadas simultaneamente por múltiplos workers e os resultados são publicados na fila `tasks.out`.

## 📋 Sobre o Projeto

Esta aplicação demonstra o uso de worker pools em Go para processamento paralelo de mensagens do RabbitMQ. Cada mensagem contém:
- **task_id**: Identificador único da tarefa
- **payload**: Dados a serem processados
- **processing_time_ms**: Tempo de simulação do processamento (em milissegundos)

### Estrutura do Projeto
```
.
├── main.go              # Ponto de entrada da aplicação
├── internal/
│   ├── config/          # Configurações do RabbitMQ
│   ├── rabbitmq/        # Implementação das filas e comunicação
│   └── worker/          # Lógica do worker pool
├── scripts/             # Scripts auxiliares
├── Dockerfile           # Configuração da imagem Docker
├── docker-compose.yml   # Orquestração dos serviços
```

## 🚀 Como Executar

### Opção 1: Com Docker (Aplicação Containerizada - Recomendado)

A aplicação está totalmente containerizada e pronta para uso.

#### Pré-requisitos
- [Docker](https://www.docker.com/get-started) e Docker Compose
- Git

#### Passos
```bash
# 1. Clone o repositório
git clone <golang-rabbit-concurrency.git>
cd <golang-rabbit-concurrency>

# 2. Suba todos os serviços (RabbitMQ + Worker App)
docker compose up -d
# 3. Aguarde ~10 segundos até tudo estar pronto
```

Pronto! A aplicação já está rodando e processando mensagens.

#### Ver logs da aplicação

**⚠️ Importante**: Abra uma **nova janela/aba do terminal** para acompanhar os logs enquanto publica mensagens:
```bash
# Em uma nova janela do terminal, rode:
docker logs -f worker-app
```

Deixe essa janela aberta para ver o processamento em tempo real.

#### Publicar mensagens de teste

**Não esqueça de criar as filas via script sh, sem as filas a aplicação não funciona**

**Em outra janela do terminal**, execute:
```bash
#Cria as filas no rabbitMQ
./scripts/queue.sh

# Uma mensagem customizada
./scripts/publish_message.sh "001" "processar dados" 1500

# Massa de 10 mensagens com valores aleatórios
./scripts/publish_message.sh
```
---

### Opção 2: Sem Docker (Executar main.go localmente)

Se preferir rodar a aplicação localmente sem containerizá-la:

#### Pré-requisitos
- [Go](https://golang.org/dl/) 1.21+
- [Docker](https://www.docker.com/get-started) (apenas para o RabbitMQ)

#### Ajustar docker-compose.yml

Remova ou comente o serviço `worker-app` no `docker-compose.yml`:
```yaml
version: '3.8'

services:
  rabbitmq:
    image: rabbitmq:3-management-alpine
    container_name: rabbitmq
    ports:
      - "5672:5672"
      - "15672:15672"
    environment:
      RABBITMQ_DEFAULT_USER: admin
      RABBITMQ_DEFAULT_PASS: admin123
    healthcheck:
      test: ["CMD", "rabbitmq-diagnostics", "ping"]
      interval: 10s
      timeout: 5s
      retries: 5
networks:
  app-network:
    driver: bridge

volumes:
  rabbitmq_data:
```
#### Executar
```bash
# 1. Suba apenas o RabbitMQ e crie as filas
docker compose up -d

# 2. Instale as dependências Go
go mod download

# 3. Rode a aplicação localmente
go run main.go
```

#### Ver logs

Como está rodando localmente, os logs já aparecem no terminal onde você executou `go run main.go`.

**Não esqueça de criar as filas via script sh, sem as filas a aplicação não funciona**

**Para publicar mensagens**, abra outra janela do terminal:
```bash

#Cria as filas no rabbitMQ
./scripts/queue.sh

# Mensagem única
./scripts/publish_message.sh "001" "teste local" 1000

# Massa de mensagens
./scripts/publish_message.sh
```

---

## 📊 Monitoramento

### Painel RabbitMQ

Acesse: [http://localhost:15672](http://localhost:15672)
- **Usuário**: `admin`
- **Senha**: `admin123`

Você pode monitorar:
- Mensagens nas filas `tasks.in` e `tasks.out`
- Taxa de processamento
- Conexões ativas

### Ver logs em tempo real

**Sempre use uma janela separada do terminal** para acompanhar os logs:
```bash
# Se usando Docker
docker logs -f worker-app

---

## 🧪 Publicar Mensagens

### Script de publicação

O script `publish_message.sh` permite publicar mensagens de forma fácil.

**Sintaxe:**
```bash
./scripts/publish_message.sh [task_id] [payload] [processing_time_ms]
```

**Exemplos:**
```bash
# Mensagem customizada
./scripts/publish_message.sh "001" "processar dados" 1500

# Sem parâmetros = massa de 10 mensagens aleatórias
./scripts/publish_message.sh

# Mensagem rápida (100ms)
./scripts/publish_message.sh "fast-001" "tarefa rápida" 100

# Mensagem lenta (5 segundos)
./scripts/publish_message.sh "slow-001" "tarefa lenta" 5000
```

### Testar worker pool

Publique várias mensagens simultaneamente para ver os workers em ação:
```bash
# Terminal 1: Logs
docker compose logs -f worker-app

# Terminal 2: Publicar mensagens
for i in {1..10}; do
  ./scripts/publish_message.sh "task-$i" "teste $i" $((RANDOM % 1500 + 500))
done
```

Você verá múltiplos workers processando as tarefas em paralelo! 🚀

---

## 🧪 Testes

Execute os testes unitários:
```bash
go test ./... -v

---

## 🐳 Arquitetura Docker

### Serviços

- **rabbitmq**: Broker de mensagens com painel de gerenciamento
- **queue-setup**: Container temporário que cria as filas automaticamente
- **worker-app**: Aplicação Go que processa mensagens com worker pool

---

## 📚 Tecnologias Utilizadas

- **Go 1.24.5**: Linguagem de programação
- **RabbitMQ 3**: Message broker
- **Docker & Docker Compose**: Containerização
- **AMQP**: Protocolo de mensageria
- **Worker Pool Pattern**: Processamento paralelo

---
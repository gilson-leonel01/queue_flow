# QueueFlow

API REST para gestão inteligente de filas presenciais em clínicas, bancos, serviços públicos, lojas e outros locais de atendimento. O sistema permite emitir senhas normais ou prioritárias, chamar clientes com segurança concorrente, concluir atendimentos e acompanhar métricas operacionais.

## Problema resolvido

Filas presenciais normalmente oferecem pouca previsibilidade para clientes e operadores. O QueueFlow centraliza o fluxo de atendimento e utiliza o histórico da própria fila para estimar o tempo de espera e a duração necessária para atender as pessoas pendentes.

## Principais funcionalidades

- Criação e listagem de filas de atendimento.
- Emissão de senhas normais e prioritárias.
- Cálculo de pessoas à frente e tempo estimado de espera.
- Chamada segura da próxima senha disponível.
- Conclusão de atendimentos.
- Consulta de senhas por estado: `waiting`, `serving` ou `completed`.
- Estatísticas diárias e previsão de escoamento da fila.
- Auditoria assíncrona de operações.
- Documentação OpenAPI com Swagger UI.

## Diferencial técnico

A operação de chamada da próxima senha utiliza uma transação PostgreSQL com:

```sql
FOR UPDATE SKIP LOCKED
```

Esse bloqueio impede que dois atendentes concorrentes selecionem a mesma senha. Registos já bloqueados por outra transação são ignorados, permitindo processamento paralelo sem duplicação de atendimento.

## Tecnologias

- Go 1.22+
- `net/http`
- PostgreSQL
- MySQL
- Docker e Docker Compose
- OpenAPI 3.0
- Swagger UI
- `database/sql`
- `log/slog`

## Arquitetura

O projeto segue uma arquitetura em camadas, com regras de negócio independentes dos detalhes de HTTP e persistência:

```text
Cliente HTTP
    ↓
Handler HTTP
    ↓
Application Service
    ↓
Repository Interface
    ↓
PostgreSQL
```

Os eventos operacionais seguem um fluxo separado:

```text
Application Service
    ↓
Buffered Channel
    ↓
Audit Worker
    ↓
MySQL
```

### Responsabilidade dos bancos

- **PostgreSQL:** filas, senhas, estados, estatísticas, transações e bloqueios concorrentes.
- **MySQL:** eventos de auditoria e métricas operacionais processados de forma assíncrona.

A separação evita uma transação distribuída frágil entre os dois bancos.

## Estrutura relacionada

```text
cmd/queueflow/
└── main.go                    # composição e inicialização da API

internal/queueflow/
├── domain.go                  # entidades e contratos do domínio
├── handler.go                 # endpoints HTTP
├── repository.go              # persistência PostgreSQL
├── service.go                 # casos de uso e regras de negócio
└── service_test.go            # testes unitários

internal/platform/             # HTTP, config, banco, auditoria e servidor
migrations/queueflow/          # migrações PostgreSQL e MySQL
api/queueflow/openapi.yaml     # especificação OpenAPI
```

## Pré-requisitos

Para execução com Docker:

- Docker Engine
- Docker Compose

Para execução local:

- Go 1.22 ou superior
- PostgreSQL
- MySQL

## Como executar com Docker

Na raiz do projeto:

```bash
docker compose up --build
```

O Compose também inicia PostgreSQL e MySQL por causa das dependências declaradas.

Serviços disponíveis:

| Serviço | Endereço |
|---|---|
| API | `http://localhost:8081` |
| Swagger UI | `http://localhost:8081/swagger/` |
| OpenAPI | `http://localhost:8081/swagger/openapi.yaml` |
| Liveness | `http://localhost:8081/health/live` |
| Readiness | `http://localhost:8081/health/ready` |


## Como executar localmente

Configure PostgreSQL e MySQL, copie o arquivo de exemplo e exporte as variáveis:

```bash
cp .env.example .env
set -a
. ./.env
set +a
```

Instale as dependências e execute:

```bash
go mod tidy
go run ./cmd/queueflow
```

### Variáveis principais

```env
QUEUEFLOW_HTTP_ADDR=:8081
QUEUEFLOW_POSTGRES_DSN=postgres://daily:daily@localhost:5432/queueflow?sslmode=disable
QUEUEFLOW_MYSQL_DSN=daily:daily@tcp(localhost:3306)/queueflow_audit?parseTime=true&multiStatements=true
QUEUEFLOW_MIGRATION_DIR=./migrations/queueflow
QUEUEFLOW_OPENAPI_FILE=./api/queueflow/openapi.yaml
```

## Como usar

A URL base da API é:

```text
http://localhost:8081/api/v1
```

### 1. Criar uma fila

```bash
curl -X POST http://localhost:8081/api/v1/queues \
  -H 'Content-Type: application/json' \
  -d '{
    "name": "Atendimento geral",
    "average_service_minutes": 8
  }'
```

### 2. Emitir uma senha

Substitua `QUEUE_ID` pelo identificador retornado na criação da fila:

```bash
curl -X POST http://localhost:8081/api/v1/queues/QUEUE_ID/tickets \
  -H 'Content-Type: application/json' \
  -d '{
    "customer_name": "Ana Manuel",
    "priority": 1
  }'
```

A prioridade aceita valores entre `0` e `3`.

### 3. Chamar a próxima senha

```bash
curl -X POST http://localhost:8081/api/v1/queues/QUEUE_ID/call-next
```

### 4. Concluir o atendimento

```bash
curl -X POST http://localhost:8081/api/v1/tickets/TICKET_ID/complete
```

### 5. Consultar estatísticas

```bash
curl http://localhost:8081/api/v1/queues/QUEUE_ID/stats
```

## Endpoints

| Método | Rota | Finalidade |
|---|---|---|
| `POST` | `/queues` | Criar uma fila |
| `GET` | `/queues` | Listar filas |
| `POST` | `/queues/{queueID}/tickets` | Emitir uma senha |
| `GET` | `/queues/{queueID}/tickets` | Listar senhas |
| `POST` | `/queues/{queueID}/call-next` | Chamar a próxima senha |
| `POST` | `/tickets/{ticketID}/complete` | Concluir atendimento |
| `GET` | `/queues/{queueID}/stats` | Consultar indicadores |

## Qualidade e segurança da implementação

- Validação dos dados de entrada.
- Rejeição de campos JSON desconhecidos.
- Limite de tamanho para requests.
- Erros HTTP padronizados sem exposição de detalhes SQL.
- `context.Context` propagado até a persistência.
- Timeouts HTTP e encerramento gracioso.
- Recuperação de `panic`.
- Request ID e logs estruturados.
- Migrações SQL idempotentes.
- Testes unitários e deteção de condições de corrida.

## Comandos úteis

```bash
make fmt
make test
make vet
make build
make docker-up
make docker-down
```

## Limitações do MVP

Antes de utilizar em produção, devem ser adicionados autenticação, autorização por função, rate limiting, TLS, gestão segura de segredos, paginação, métricas, tracing, testes de integração e Transactional Outbox para eventos que não podem ser perdidos.


## Publicar este projeto no GitHub

Este diretório já é um projeto independente. Antes do primeiro commit, substitua o nome de utilizador usado no caminho do módulo Go.

### Linux ou macOS

```bash
./scripts/set-github-user.sh SEU_USUARIO_GITHUB
```

### Windows PowerShell

```powershell
.\scripts\set-github-user.ps1 -GitHubUser SEU_USUARIO_GITHUB
```

Depois, crie um repositório vazio chamado `queueflow` no GitHub e execute:

```bash
git init
git add .
git commit -m "feat: initial QueueFlow API"
git branch -M main
git remote add origin https://github.com/SEU_USUARIO_GITHUB/queueflow.git
git push -u origin main
```

Não copie arquivos de `dailyapis` para este diretório depois da separação. Este repositório contém a sua própria cópia de `internal/platform`, das migrações, do Swagger e da configuração Docker.

# memed-challenge

API REST para gerenciamento de segmentações de usuários e importação de dados via CSV.

## Sumário

- [Dependências](#-dependências)
- [Setup Inicial](#-setup-inicial)
- [Uso da API](#-uso-da-api)
- [Testes](#-testes)
- [Arquitetura](#-arquitetura)

## Dependências

Para rodar este projeto, você precisa ter instalado:

- **Docker**: versão 20.10 ou superior
- **Docker Compose**: versão 2.0 ou superior

Verifique as versões instaladas:

```bash
docker --version
docker compose version
```

## Setup Inicial

### 1. Clone o repositório

```bash
git clone https://github.com/aafreire/memed-challenge.git
cd memed-challenge
```

### 2. Configure as variáveis de ambiente

Copie o arquivo `.env.example` para `.env`:

```bash
cp .env.example .env
```

As principais variáveis são:

```env
ENVIRONMENT=development
HTTP_PORT=5000
DATABASE_URL=postgres://postgres:postgres@postgres:5432/memed_dev?sslmode=disable
CSV_MAX_FILE_SIZE_MB=500
CSV_BATCH_SIZE=1000
CSV_WORKER_COUNT=4
CSV_TEMP_DIR=/tmp/csv-imports
CSV_MAX_ERRORS_STORED=100
```

### 3. Inicie os serviços

```bash
# Sobe os containers (PostgreSQL e aplicação)
make up

# Executa as migrations do banco de dados
make migrate
```

### 4. Verifique se está funcionando

A aplicação estará disponível em `http://localhost:5000`

Teste o endpoint de health:

```bash
curl http://localhost:5000/health
```

Resposta esperada:
```json
{
  "status": "healthy"
}
```

### Comandos úteis do Makefile

```bash
make up              # Inicia os containers em background
make down            # Para os containers
make logs            # Exibe logs dos containers
make migrate         # Executa migrations pendentes
make migrate-down    # Reverte a última migration
make test            # Roda os testes unitários
make test-setup      # Cria banco de teste e roda migrations
make lint            # Executa o linter
make clean           # Para containers e remove volumes
```

## Uso da API

### Endpoints Disponíveis

#### 1. Health Check

Verifica se a aplicação e o banco de dados estão funcionando.

```bash
curl http://localhost:5000/health
```

**Resposta (200 OK):**
```json
{
  "data": {
    "status": "healthy"
  },
  "message": "OK"
}
```

---

#### 2. Upload de CSV

Faz upload de um arquivo CSV para importação de segmentações.

**Formato esperado do CSV:**
```csv
user_id,segmentation_type,segmentation_name,data
1,specialty,Cardiologia,{"experience_years": 5}
2,city,São Paulo,{"region": "Southeast"}
3,drug,Aspirina,{"dosage": "100mg"}
```

**Request:**
```bash
curl -X POST http://localhost:5000/api/v1/csv-imports \
  -F "file=@/path/to/your/file.csv"
```

**Resposta (202 Accepted):**
```json
{
  "data": {
    "import_id": "498ee777-26b8-4078-930f-99d7ec78a57d",
    "status": "pending",
    "status_url": "/api/v1/csv-imports/498ee777-26b8-4078-930f-99d7ec78a57d"
  },
  "message": "Accepted"
}
```

**Validações:**
- Arquivo deve ter extensão `.csv`
- Tamanho máximo configurável (padrão: 500MB)
- Colunas obrigatórias: `user_id`, `segmentation_type`, `segmentation_name`, `data`
- Campo `data` deve ser um JSON válido

---

#### 3. Consultar Status da Importação

Verifica o status de uma importação de CSV.

```bash
curl http://localhost:5000/api/v1/csv-imports/{csv_id}
```

**Resposta (200 OK):**
```json
{
  "data": {
    "id": "ead3c490-443d-4611-9b6c-b939cadda353",
    "filename": "segmentations.csv",
    "status": "processing",
    "processed_rows": 0,
    "failed_rows": 0,
    "started_at": "2025-10-24T23:22:54.73802Z",
    "created_at": "2025-10-24T23:22:54.650974Z"
  },
  "message": "OK"
}
```

**Status possíveis:**
- `pending`: Aguardando processamento
- `processing`: Em processamento
- `completed`: Concluído com sucesso
- `failed`: Falhou (veja `error_details`)

---

#### 4. Listar Importações

Lista todas as importações com paginação.

```bash
# Listar primeiras 100 importações (padrão)
curl http://localhost:5000/api/v1/csv-imports

# Com paginação customizada
curl "http://localhost:5000/api/v1/csv-imports?limit=20&offset=40"
```

**Resposta (200 OK):**
```json
{
  "data": {
    "imports": [
      {
        "id": "ead3c490-443d-4611-9b6c-b939cadda353",
        "filename": "segmentations.csv",
        "status": "processing",
        "processed_rows": 0,
        "failed_rows": 0,
        "started_at": "2025-10-24T23:22:54.73802Z",
        "created_at": "2025-10-24T23:22:54.650974Z"
      },
      {
        "id": "498ee777-26b8-4078-930f-99d7ec78a57d",
        "filename": "segmentations.csv",
        "status": "processing",
        "processed_rows": 0,
        "failed_rows": 0,
        "started_at": "2025-10-24T23:22:42.142293Z",
        "created_at": "2025-10-24T23:22:42.106357Z"
      },
      {
        "id": "6ebe7863-00f9-4992-a3e3-771e5ae15200",
        "filename": "segmentations.csv",
        "status": "processing",
        "processed_rows": 0,
        "failed_rows": 0,
        "started_at": "2025-10-24T22:54:26.323964Z",
        "created_at": "2025-10-24T22:54:26.282473Z"
      }
    ],
    "pagination": {
      "total": 3,
      "limit": 100,
      "has_more": false
    }
  },
  "message": "OK"
}
```

---

#### 5. Consultar Segmentações de um Usuário

Retorna todas as segmentações de um usuário específico, agrupadas por tipo.

```bash
curl http://localhost:5000/api/v1/users/1/segmentations
```

**Resposta (200 OK):**
```json
{
  "data": {
    "user_id": 1,
    "segmentations": {
      "drugs": [
        {
          "name": "Alopáticos",
          "data": {
            "quantity": "196"
          }
        }
      ],
      "patients": [
        {
          "name": "0 to 5 years",
          "data": {
            "quantity": "46"
          }
        }
      ],
      "specialties": [
        {
          "name": "Cardiologia",
          "data": {
            "certification": "CRM3742",
            "experience_years": 9
          }
        }
      ]
    },
    "pagination": {
      "total": 108,
      "limit": 100,
      "next_cursor": "MGYyYTA3YTEtYTY3Ny00YjZjLThlOWQtZDBjNWQwNjViNzlj",
      "has_more": true
    }
  },
  "message": "OK"
}
```

**Resposta quando usuário não tem segmentações (200 OK):**
```json
{
  "data": {
    "user_id": 999,
    "segmentations": {},
    "pagination": {
      "total": 0,
      "limit": 100,
      "has_more": false
    }
  },
  "message": "OK"
}
```

---

### Exemplo de fluxo completo

```bash
# 1. Upload do CSV
IMPORT_ID=$(curl -s -X POST http://localhost:5000/api/v1/csv-imports \
  -F "file=@data.csv" | jq -r '.data.import_id')

echo "Import ID: $IMPORT_ID"

# 2. Acompanhar o processamento
curl http://localhost:5000/api/v1/csv-imports/$IMPORT_ID | jq

# 3. Após conclusão, consultar segmentações de um usuário
curl http://localhost:5000/api/v1/users/1/segmentations | jq
```

## Testes

O projeto possui uma suite completa de testes unitários.

### Executar todos os testes

```bash
make test
```

Este comando irá:
1. Criar automaticamente o banco de dados de teste (`memed_test`)
2. Executar as migrations no banco de teste
3. Rodar todos os testes unitários

### Executar apenas o linter

```bash
make lint
```

### Tipos de testes

- **Testes unitários**: Validam lógica de negócio isolada
- **Testes de controller**: Validam endpoints HTTP e validações
- **Testes E2E**: Validam fluxo completo com banco de dados real

## Arquitetura

O projeto segue uma arquitetura em camadas com separação clara de responsabilidades.

```
.
├── cmd
│ └── app                    # Ponto de entrada da aplicação
├── config                   # Configurações (env vars, structs de config)
├── helpers                  # Utilitários compartilhados
│ ├── adapter               # Adaptadores de tipos
│ ├── environment           # Gerenciamento de ambientes (dev, prod, test)
│ ├── logger                # Sistema de logging estruturado (zerolog)
│ └── request               # Helpers para requisições HTTP
├── infra                    # Infraestrutura (DB, logger, módulos FX)
├── internal                 # Código da aplicação
│ ├── controllers           # Camada HTTP: recebe requests, valida, chama services, retorna JSON
│ ├── db                    # Helpers de banco de dados
│ ├── dto                   # Data Transfer Objects: contratos de entrada/saída da API
│ ├── models                # Entidades de domínio com mapeamento GORM
│ └── services              # Regras de negócio e interação com banco de dados
├── migrations               # Versionamento do schema (golang-migrate)
└── routes                   # Definição de rotas e middlewares HTTP
```

### Responsabilidades das Camadas

- **cmd/app**: Inicializa a aplicação usando Uber FX para injeção de dependências
- **config**: Carrega e valida variáveis de ambiente, expõe structs de configuração
- **helpers**: Funções utilitárias reutilizáveis (logging, parsing, validação)
- **infra**: Setup de infraestrutura (conexão DB, logger, environment)
- **controllers**: Camada fina que trata HTTP - valida entrada, chama services, mapeia para status codes
- **services**: Implementa lógica de negócio, orquestra operações, gerencia transações
- **dto**: Define contratos da API com validações, transforma entre models e responses
- **models**: Entidades de domínio com tags GORM, métodos de negócio
- **migrations**: Scripts SQL versionados (`.up.sql` para aplicar, `.down.sql` para reverter)
- **routes**: Registra endpoints, aplica middlewares (logging, timeout, recovery)

### Processamento Assíncrono de CSV

O processamento de CSV é feito de forma assíncrona:

1. **Upload** → Retorna 202 Accepted imediatamente
2. **Validação** → Workers paralelos validam linhas
3. **Inserção** → Batch inserts para performance
4. **Atualização** → Status atualizado em tempo real

**Configurações de performance:**
- `CSV_BATCH_SIZE`: Linhas por batch insert (padrão: 1000)
- `CSV_WORKER_COUNT`: Workers paralelos para validação (padrão: 4)
- `CSV_MAX_FILE_SIZE_MB`: Tamanho máximo do arquivo (padrão: 500MB)

### Tecnologias Utilizadas

- **Framework HTTP**: [chi](https://github.com/go-chi/chi) - Router leve e idiomático
- **ORM**: [GORM](https://gorm.io/) - ORM para Go
- **DI**: [fx](https://github.com/uber-go/fx) - Injeção de dependências
- **Logging**: [zerolog](https://github.com/rs/zerolog) - Logger estruturado
- **Migrations**: [golang-migrate](https://github.com/golang-migrate/migrate)
- **Validação**: [govalidator](https://github.com/asaskevich/govalidator)
- **UUID**: [gofrs/uuid](https://github.com/gofrs/uuid)

---

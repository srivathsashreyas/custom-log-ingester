# Multi-Tenant Log Ingestion Service

A Go-based multi-tenant log ingestion system with agent-based collection. This system allows multiple applications from different tenants to collect and centralize their logs through a lightweight agent.

## Architecture

```
┌─────────────────┐     ┌─────────────────┐     ┌─────────────────┐
│   Mock App 1    │     │   Mock App 2    │     │   Mock App 3    │
│ (ecommerce-api) │     │ (auth-service)  │     │(payment-gateway)│
│  Tenant: Acme   │     │  Tenant: Acme   │     │Tenant: GlobalPay│
└────────┬────────┘     └────────┬────────┘     └────────┬────────┘
         │                       │                       │
         ▼                       ▼                       ▼
    ┌────────┐              ┌────────┐              ┌────────┐
    │ Agent  │              │ Agent  │              │ Agent  │
    │config.json            │config.json            │config.json
    └────┬───┘              └────┬───┘              └────┬───┘
         │                       │                       │
         └───────────────────────┼───────────────────────┘
                                 │
                                 ▼
                    ┌────────────────────────┐
                    │   Ingestion Service    │
                    │     (HTTP Server)      │
                    │      Port 8080         │
                    └───────────┬────────────┘
                                │
                                ▼
                    ┌────────────────────────┐
                    │    ingested_logs/      │
                    │  ├── tenant-acme-corp/ │
                    │  │   ├── ecommerce.log │
                    │  │   └── auth.log      │
                    │  └── tenant-globalpay/ │
                    │      └── payment.log   │
                    └────────────────────────┘
```

## Components

### 1. Ingestion Service (`cmd/ingestion-service/`)
Central HTTP server that receives log batches from agents and writes them to disk, organized by tenant.

**Features:**
- Multi-tenant log storage
- HTTP API for log ingestion
- Health check endpoint
- Tenant listing endpoint

### 2. Agent (`cmd/agent/`)
Lightweight log collector that reads logs from a file and pushes them to the ingestion service.

**Features:**
- Configurable via JSON config file
- Automatic log level detection
- Timestamp extraction
- Batch log submission

### 3. Mock Apps (`cmd/mock-apps/`)
Sample applications that generate realistic log output:

- **ecommerce-api**: E-commerce API simulator (Tenant: Acme Corp)
- **auth-service**: Authentication service simulator (Tenant: Acme Corp)
- **payment-gateway**: Payment processing simulator (Tenant: GlobalPay Inc)

## Quick Start

### Prerequisites
- Go 1.21 or later

### Step 1: Start the Ingestion Service

```bash
# From the project root
go run ./cmd/ingestion-service/

# Or build and run
go build -o bin/ingestion-service ./cmd/ingestion-service/
./bin/ingestion-service
```

The service will start on port 8080 by default. You can change this with the `PORT` environment variable.

### Step 2: Generate Logs with Mock Apps

Run each mock app to generate log files:

```bash
# Terminal 2: Run the e-commerce API mock
cd cmd/mock-apps/ecommerce-api
go run main.go

# Terminal 3: Run the auth service mock
cd cmd/mock-apps/auth-service
go run main.go

# Terminal 4: Run the payment gateway mock (different tenant)
cd cmd/mock-apps/payment-gateway
go run main.go
```

Each app will generate an `app.log` file in its directory.

### Step 3: Push Logs with the Agent

After generating logs, run the agent for each app:

```bash
# Push e-commerce API logs
cd cmd/mock-apps/ecommerce-api
go run ../../agent/main.go -config config.json

# Push auth service logs
cd cmd/mock-apps/auth-service
go run ../../agent/main.go -config config.json

# Push payment gateway logs
cd cmd/mock-apps/payment-gateway
go run ../../agent/main.go -config config.json
```

### Step 4: Verify Ingested Logs

Check the ingested logs in the `ingested_logs/` directory:

```bash
# List tenants
ls ingested_logs/

# View logs for a tenant
cat ingested_logs/tenant-acme-corp/ecommerce-api.log
cat ingested_logs/tenant-acme-corp/auth-service.log
cat ingested_logs/tenant-globalpay-inc/payment-gateway.log
```

Or use the API:

```bash
# Check service health
curl http://localhost:8080/health

# List all tenants
curl http://localhost:8080/tenants
```

## Configuration

### Agent Configuration (config.json)

Each mock app includes a `config.json` file for the agent:

```json
{
    "tenant_id": "tenant-acme-corp",
    "app_name": "ecommerce-api",
    "ingestion_endpoint": "http://localhost:8080",
    "log_file_path": "./app.log"
}
```

| Field | Description |
|-------|-------------|
| `tenant_id` | Unique identifier for the tenant |
| `app_name` | Name of the application (used for log file naming) |
| `ingestion_endpoint` | URL of the ingestion service |
| `log_file_path` | Path to the log file to collect |

## API Reference

### POST /ingest
Ingest a batch of logs.

**Request Body:**
```json
{
    "tenant_id": "tenant-acme-corp",
    "app_name": "ecommerce-api",
    "logs": [
        {
            "timestamp": "2024-01-22T10:30:00Z",
            "level": "INFO",
            "message": "Server started",
            "source": "main.go:42"
        }
    ]
}
```

**Response:**
```json
{
    "success": true,
    "message": "Logs ingested successfully",
    "logs_received": 1
}
```

### GET /health
Health check endpoint.

**Response:**
```json
{
    "status": "healthy",
    "time": "2024-01-22T10:30:00Z"
}
```

### GET /tenants
List all tenants with ingested logs.

**Response:**
```json
{
    "tenants": ["tenant-acme-corp", "tenant-globalpay-inc"],
    "count": 2
}
```

## Project Structure

```
custom-log-ingester/
├── cmd/
│   ├── agent/                      # Log collection agent
│   │   └── main.go
│   ├── ingestion-service/          # Central ingestion service
│   │   └── main.go
│   └── mock-apps/                  # Sample applications
│       ├── ecommerce-api/
│       │   ├── main.go
│       │   └── config.json
│       ├── auth-service/
│       │   ├── main.go
│       │   └── config.json
│       └── payment-gateway/
│           ├── main.go
│           └── config.json
├── internal/
│   └── models/
│       └── log.go                  # Shared data models
├── ingested_logs/                  # Log storage (created at runtime)
│   ├── tenant-acme-corp/
│   │   ├── ecommerce-api.log
│   │   └── auth-service.log
│   └── tenant-globalpay-inc/
│       └── payment-gateway.log
├── go.mod
└── README.md
```

## Extending the System

### Adding a New Mock App

1. Create a new directory under `cmd/mock-apps/`
2. Create a `main.go` that writes logs using `log.Printf()`
3. Create a `config.json` with the appropriate tenant and app settings
4. Run the app to generate logs
5. Run the agent to push logs

### Adding a New Tenant

Simply use a new `tenant_id` in the agent's `config.json`. The ingestion service will automatically create a new directory for the tenant.

## License

MIT License

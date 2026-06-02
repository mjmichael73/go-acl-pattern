# Go ACL Pattern — Order Management Service

A reference implementation of the **Anti-Corruption Layer (ACL)** pattern in Go. This project demonstrates how to integrate a modern order management service with a legacy ERP system while keeping your domain model clean, expressive, and free of legacy concepts.

The service exposes a REST API with a well-defined ubiquitous language (`Order`, `Status`, `Priority`, `SKU`) and translates all communication with the legacy system through a dedicated ACL composed of a **Facade**, **Translator**, and **Adapter**.

## Table of Contents

- [The Problem](#the-problem)
- [The Solution: Anti-Corruption Layer](#the-solution-anti-corruption-layer)
- [Architecture](#architecture)
- [Project Structure](#project-structure)
- [Prerequisites](#prerequisites)
- [Getting Started](#getting-started)
  - [Run Locally](#run-locally)
  - [Run with Docker](#run-with-docker)
- [API Reference](#api-reference)
- [Translation Mappings](#translation-mappings)
- [Configuration](#configuration)
- [Design Principles](#design-principles)
- [Limitations](#limitations)
- [Tech Stack](#tech-stack)

## The Problem

Legacy ERP systems often come with:

- Cryptic field names (`ord_sts`, `prt_no`, `pri_flg`)
- Numeric status and priority codes instead of expressive enums
- Inconsistent data types (amounts stored as cents in `float64`, timestamps as Unix epoch strings)
- Denormalized models and non-standard API conventions (`rtn_cd`, `rtn_msg` wrappers)
- Different units (weight in pounds vs. kilograms)

If you let this legacy model leak into your application code, your domain becomes coupled to a system you do not control. Every legacy change ripples through your business logic, tests, and API contracts.

## The Solution: Anti-Corruption Layer

The ACL sits between your **domain** and the **legacy infrastructure**, acting as a translation boundary:

| Layer | Responsibility |
|-------|----------------|
| **Facade** | Provides a simplified, stable gateway to the legacy system. Hides HTTP details, authentication, and raw response formats. |
| **Translator** | Converts between legacy data structures and your domain model. Contains all "translation dictionaries" (status codes, field mappings, unit conversions). |
| **Adapter** | Implements the domain's `Repository` interface by orchestrating the Facade and Translator. The application layer never knows the legacy system exists. |

The application service depends only on `order.Repository`. The adapter is wired in at startup (dependency injection in `cmd/server/main.go`).

## Architecture

```mermaid
flowchart TB
    subgraph API["API Layer"]
        H[Order Handler]
        M[Middleware]
    end

    subgraph App["Application Layer"]
        S[Order Service]
    end

    subgraph Domain["Domain Layer"]
        O[Order Aggregate]
        R[(Repository Interface)]
    end

    subgraph ACL["Anti-Corruption Layer"]
        A[ERP Order Adapter]
        T[Order Translator]
        F[Legacy ERP Facade]
    end

    subgraph Infra["Infrastructure Layer"]
        C[Legacy HTTP Client]
        E[Legacy ERP Simulator]
    end

    Client((HTTP Client)) --> M --> H --> S
    S --> R
    A -.implements.-> R
    S --> O
    A --> F
    A --> T
    F --> C
    T --> O
    C --> E
```

**Request flow (Get Order):**

1. HTTP handler receives `GET /api/v1/orders/ORD-00001`
2. Application service calls `repository.FindByLegacyOrderNo()`
3. Adapter calls Facade → Legacy Client → Legacy ERP
4. Translator converts `LegacyOrder` → domain `Order`
5. Service maps domain model → API response DTO

## Project Structure

```
go-acl-pattern/
├── cmd/
│   └── server/
│       └── main.go                 # Entry point, dependency wiring, HTTP server
├── internal/
│   ├── acl/                        # Anti-Corruption Layer
│   │   ├── adapter/
│   │   │   └── order_adapter.go    # Implements order.Repository
│   │   ├── facade/
│   │   │   └── erp_facade.go       # Simplified legacy ERP gateway
│   │   └── translator/
│   │       └── order_translator.go # Legacy ↔ domain translation
│   ├── api/
│   │   ├── handler/
│   │   │   └── order_handler.go    # REST endpoints
│   │   └── middleware/
│   │       └── middleware.go       # Request ID, logging, recovery, CORS
│   ├── application/
│   │   └── service/
│   │       └── order_service.go    # Use cases (get, list, create)
│   ├── domain/
│   │   └── order/                  # Domain model, value objects, repository interface
│   │       ├── order.go
│   │       ├── status.go
│   │       ├── priority.go
│   │       ├── money.go
│   │       ├── address.go
│   │       └── repository.go
│   └── infrastructure/
│       └── legacy/                 # Legacy ERP client + in-process simulator
│           ├── client.go
│           ├── models.go
│           └── simulator.go
├── pkg/
│   ├── errors/                     # Structured domain errors
│   └── logger/                     # Zap-based structured logging
├── configs/
│   └── config.yaml                 # Reference configuration (not loaded at runtime)
└── deployments/
    └── docker/
        ├── Dockerfile              # Multi-stage scratch image
        └── docker-compose.yml      # Service + optional API tester
```

## Prerequisites

- **Go 1.25.5+**
- **Docker & Docker Compose** (optional, for containerized deployment)

## Getting Started

### Run Locally

```bash
# Clone the repository
git clone https://github.com/mjmichael73/go-acl-pattern.git
cd go-acl-pattern

# Download dependencies
go mod download

# Start the server (starts both the API on :8080 and the legacy ERP simulator on :9090)
go run ./cmd/server
```

Verify the service is running:

```bash
curl http://localhost:8080/health
```

### Run with Docker

```bash
cd deployments/docker
docker compose up --build
```

This starts:

| Service | Port | Description |
|---------|------|-------------|
| `order-service` | `8080` | Order Management REST API |
| `order-service` | `9090` | Legacy ERP Simulator (embedded) |
| `api-tester` | — | One-shot curl-based smoke tests (runs after health check passes) |

## API Reference

All endpoints return a standard envelope:

```json
{
  "success": true,
  "data": { ... }
}
```

Errors follow the same shape:

```json
{
  "success": false,
  "error": {
    "code": "NOT_FOUND",
    "message": "order ORD-99999 not found in legacy ERP"
  }
}
```

### Health Check

```
GET /health
GET /ready
```

**Response (200):**

```json
{
  "status": "healthy",
  "service": "order-management-service",
  "version": "1.0.0"
}
```

### Get Order by Legacy Order Number

```
GET /api/v1/orders/{order_no}
```

**Example:**

```bash
curl http://localhost:8080/api/v1/orders/ORD-00001
```

**Response (200):**

```json
{
  "success": true,
  "data": {
    "ID": "a1b2c3d4-...",
    "LegacyOrderNo": "ORD-00001",
    "Status": "DELIVERED",
    "Priority": "STANDARD",
    "EstimatedDays": 5,
    "Customer": {
      "ID": "CUST-001",
      "Name": "John Doe",
      "Email": "john.doe@example.com"
    },
    "ShippingAddress": {
      "Line1": "123 Main St",
      "Line2": "Apt 4B",
      "City": "New York",
      "State": "NY",
      "PostalCode": "10001",
      "CountryCode": "US"
    },
    "Items": [
      {
        "SKU": "SKU-A100",
        "Name": "Wireless Keyboard",
        "Quantity": 1,
        "UnitPrice": 79.99,
        "TotalPrice": 79.99,
        "WeightKg": 0.68,
        "Barcode": "012345678901"
      }
    ],
    "Subtotal": 139.97,
    "Tax": 12.99,
    "ShippingCost": 9.99,
    "Total": 150.99,
    "Currency": "USD",
    "IsInternational": false,
    "PlacedAt": "2024-01-15T10:30:00Z",
    "UpdatedAt": "2024-01-17T14:20:00Z"
  }
}
```

### List Orders by Customer

```
GET /api/v1/customers/{customer_id}/orders
```

**Example:**

```bash
curl http://localhost:8080/api/v1/customers/CUST-001/orders
```

**Response (200):**

```json
{
  "success": true,
  "data": {
    "customer_id": "CUST-001",
    "total_orders": 1,
    "orders": [ ... ]
  }
}
```

### Create Order

```
POST /api/v1/orders
Content-Type: application/json
```

**Request body:**

```json
{
  "customer_id": "CUST-001",
  "priority": "EXPRESS",
  "currency": "USD",
  "shipping_address": {
    "line1": "456 Oak Ave",
    "line2": "",
    "city": "San Francisco",
    "state": "CA",
    "postal_code": "94102",
    "country_code": "US"
  },
  "items": [
    {
      "sku": "SKU-C300",
      "name": "Monitor Stand",
      "quantity": 1,
      "unit_price": 49.99,
      "weight_kg": 2.5,
      "barcode": "012345678903"
    }
  ]
}
```

**Example:**

```bash
curl -X POST http://localhost:8080/api/v1/orders \
  -H "Content-Type: application/json" \
  -d '{
    "customer_id": "CUST-001",
    "priority": "EXPRESS",
    "shipping_address": {
      "line1": "456 Oak Ave",
      "city": "San Francisco",
      "state": "CA",
      "postal_code": "94102",
      "country_code": "US"
    },
    "items": [
      {
        "sku": "SKU-C300",
        "name": "Monitor Stand",
        "quantity": 1,
        "unit_price": 49.99,
        "weight_kg": 2.5
      }
    ]
  }'
```

**Response (201):** Returns the created order with a legacy-assigned `LegacyOrderNo` (e.g. `ORD-00002`).

### Priority Values

| Value | Description | Estimated Delivery |
|-------|-------------|-------------------|
| `STANDARD` | Normal shipping | 5 business days |
| `EXPRESS` | Expedited shipping | 2 business days |
| `OVERNIGHT` | Next-day delivery | 1 business day |

### HTTP Status Codes

| Status | Error Code | When |
|--------|------------|------|
| `400` | `INVALID_INPUT` | Malformed request or validation failure |
| `401` | `UNAUTHORIZED` | Missing or invalid credentials |
| `404` | `NOT_FOUND` | Order or customer not found |
| `502` | `EXTERNAL_SYSTEM_ERROR` | Legacy ERP communication failure |
| `500` | `TRANSLATION_ERROR` | Failed to translate legacy data to domain model |
| `500` | `INTERNAL_SERVER_ERROR` | Unexpected server error |

## Translation Mappings

The `OrderTranslator` encapsulates all legacy-to-domain conversions. Key mappings:

### Status Codes

| Legacy (`ord_sts`) | Domain Status |
|--------------------|---------------|
| `1` (New) | `PENDING` |
| `2` (Processing) | `PROCESSING` |
| `3` (Shipped) | `SHIPPED` |
| `4` (Delivered) | `DELIVERED` |
| `9` (Cancelled) | `CANCELLED` |

### Priority Codes

| Legacy (`pri_flg`) | Domain Priority |
|--------------------|-----------------|
| `0` (Normal) | `STANDARD` |
| `1` (Express) | `EXPRESS` |
| `2` (Overnight) | `OVERNIGHT` |

### Field Semantics

| Legacy Field | Domain Concept | Notes |
|--------------|----------------|-------|
| `prt_no` | `SKU` | Part number → product SKU |
| `prt_desc` | `Name` | Part description → product name |
| `unt_prc` / `lin_amt` | `Money` | Cents stored as `float64` → `Money` value object |
| `wgt_lbs` | `WeightKg` | Pounds → kilograms (`× 0.453592`) |
| `crt_ts` / `upd_ts` | `PlacedAt` / `UpdatedAt` | Unix epoch string → `time.Time` |
| `intnl_flg` | `IsInternational` | `0` = domestic, `1` = international |

### Seed Data (Simulator)

The built-in legacy ERP simulator ships with sample data for local development:

| Resource | ID | Notes |
|----------|----|-------|
| Customer | `CUST-001` | John Doe (individual) |
| Customer | `CUST-002` | Acme Corporation (business) |
| Order | `ORD-00001` | Delivered order for CUST-001 with 2 line items |

## Configuration

Configuration is driven by **environment variables** at runtime. The file `configs/config.yaml` serves as a reference for deployment defaults.

| Variable | Default | Description |
|----------|---------|-------------|
| `SERVER_PORT` | `8080` | HTTP port for the order management API |
| `LEGACY_ERP_URL` | `http://localhost:9090` | Base URL of the legacy ERP system |
| `LEGACY_ERP_API_KEY` | `legacy-secret-key` | API key sent as `X-API-Key` to the legacy system |
| `GIN_MODE` | `debug` | Gin framework mode (`debug`, `release`, `test`) |
| `LOG_LEVEL` | `info` | Logging level (via logger package) |

In production, point `LEGACY_ERP_URL` at your real legacy ERP endpoint instead of the embedded simulator.

## Design Principles

1. **Domain isolation** — The domain layer defines its own language and repository contracts. No legacy imports appear in `internal/domain/`.

2. **Dependency inversion** — The application service depends on `order.Repository` (an interface), not on concrete infrastructure.

3. **Single translation point** — All legacy ↔ domain conversions live in `OrderTranslator`. When the legacy system changes, you update one place.

4. **Fail gracefully on bad data** — When listing orders, individual records that fail translation are logged and skipped rather than failing the entire request.

5. **Structured errors** — Domain errors carry typed codes (`NOT_FOUND`, `TRANSLATION_ERROR`, etc.) that map cleanly to HTTP responses.

6. **Layered construction** — Dependencies are wired explicitly at startup:

   ```
   Legacy Client → Facade → Translator → Adapter → Service → Handler
   ```

## Limitations

This is a **reference implementation**, not a production-ready order management system:

- **No persistence layer** — Orders live in the legacy ERP simulator's in-memory store. Restarting the process clears created orders (seed data is reloaded).
- **Create only** — The legacy ERP API does not support order updates. Attempting to save an order that already has a `LegacyOrderNo` returns an error.
- **No authentication** — The public API has no auth middleware. The legacy client uses a static API key.
- **Embedded simulator** — For local dev, the legacy ERP runs in-process. In production you would run it separately or connect to a real system.
- **Config file not loaded** — `configs/config.yaml` is documentation only; the server reads environment variables directly.

## Tech Stack

| Component | Technology |
|-----------|------------|
| Language | Go 1.25.5 |
| HTTP Framework | [Gin](https://github.com/gin-gonic/gin) |
| Logging | [Uber Zap](https://github.com/uber-go/zap) |
| UUIDs | [google/uuid](https://github.com/google/uuid) |
| Container | Multi-stage Docker build (`scratch` base image) |

## License

This project is provided as an educational reference. See the repository for license details.

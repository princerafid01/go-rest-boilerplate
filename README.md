# Go REST API Boilerplate

A production-ready Go backend boilerplate following the **Ports & Adapters (Hexagonal Architecture)** pattern. Zero frameworks — pure stdlib `net/http`, `sqlx`, and PostgreSQL.

---

## Stack

| Concern        | Library                  |
|----------------|--------------------------|
| HTTP           | `net/http` (stdlib)      |
| Database       | `sqlx` + `lib/pq`        |
| Migrations     | `rubenv/sql-migrate`     |
| Auth           | Hand-rolled HS256 JWT    |
| Config         | `godotenv` + env vars    |
| Password hash  | `golang.org/x/crypto/bcrypt` |

---

## Project Structure

```
.
├── main.go                        # Entry point
├── cmd/
│   └── serve.go                   # Dependency wiring (DI root)
├── config/
│   └── config.go                  # Env-based config (singleton)
├── domain/
│   ├── user.go                    # Pure domain structs
│   └── example.go
├── infra/
│   └── db/
│       ├── connection.go          # sqlx connection
│       └── migrate.go             # Auto-migration runner
├── {feature}/                     # One directory per domain feature
│   ├── port.go                    # Service + Repo interfaces
│   └── service.go                 # Business logic
├── repo/
│   └── {feature}.go               # sqlx repo implementations
├── rest/
│   ├── server.go                  # HTTP server + global middleware chain
│   ├── middlewares/
│   │   ├── manager.go             # Middleware chaining (global + per-route)
│   │   ├── middlewares.go         # Config-aware middleware container
│   │   ├── authenticate_jwt.go    # JWT auth → injects user_id into context
│   │   ├── cors.go
│   │   ├── logger.go
│   │   └── preflight.go
│   └── handlers/
│       └── {feature}/
│           ├── port.go            # Handler-level Service interface
│           ├── handler.go         # Handler struct + constructor
│           ├── dto.go             # Request / Response types
│           ├── routes.go          # Route registration
│           ├── create.go
│           ├── get.go
│           ├── list.go
│           ├── update.go
│           └── delete.go
├── utils/
│   ├── jwt.go                     # JWT create / encode / decode
│   ├── response.go                # SendData, SendError
│   └── pagination.go              # SendWithPagination
└── migrations/
    └── *.sql                      # Up/down migration files
```

---

## Quick Start

```bash
# 1. Clone and rename module
git clone <this-repo> my-project
cd my-project
find . -type f -name "*.go" | xargs sed -i 's/boilerplate/my-project/g'
go mod edit -module my-project

# 2. Copy env and fill in values
cp .env.example .env

# 3. Download dependencies
go mod tidy

# 4. Run
go run main.go
```

---

## Architecture: How Data Flows

```
HTTP Request
    │
    ▼
Middleware Chain (Preflight → CORS → Logger)
    │
    ▼
Route-Specific Middleware (AuthenticateJWT → injects userID into ctx)
    │
    ▼
Handler (parses request, calls service)
    │
    ▼
Service (business logic, depends only on interfaces)
    │
    ▼
Repo (sqlx SQL, implements the repo interface)
    │
    ▼
PostgreSQL
```

**Key rule:** each layer only depends on the layer *below it via an interface*. Nothing imports concretely across layers except `cmd/serve.go`.

---

## Adding a New Feature (Step-by-Step)

Say you want to add a `Product` feature.

### 1. Add the domain model

```go
// domain/product.go
package domain

import "time"

type Product struct {
    ID        int64     `json:"id"         db:"id"`
    UserID    int64     `json:"user_id"    db:"user_id"`
    Name      string    `json:"name"       db:"name"`
    Price     float64   `json:"price"      db:"price"`
    CreatedAt time.Time `json:"created_at" db:"created_at"`
    UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}
```

### 2. Define the handler-level Service interface

```go
// rest/handlers/product/port.go
package product

import "boilerplate/domain"

type Service interface {
    Create(domain.Product) (*domain.Product, error)
    Get(id, userID int64) (*domain.Product, error)
    List(userID, page, limit int64) ([]*domain.Product, error)
    Count(userID int64) (int64, error)
    Update(domain.Product) (*domain.Product, error)
    Delete(id, userID int64) error
}
```

### 3. Create the feature service + ports

```go
// product/port.go
package product

import (
    "boilerplate/domain"
    productHandler "boilerplate/rest/handlers/product"
)

type Service interface {
    productHandler.Service // embedding keeps interfaces in sync
}

type ProductRepo interface {
    Create(domain.Product) (*domain.Product, error)
    // ... same methods
}
```

```go
// product/service.go
package product

import "boilerplate/domain"

type service struct{ repo ProductRepo }

func NewService(repo ProductRepo) Service { return &service{repo: repo} }

func (s *service) Create(p domain.Product) (*domain.Product, error) {
    return s.repo.Create(p)
}
// ... implement remaining methods
```

### 4. Implement the repo

```go
// repo/product.go
package repo

import (
    "boilerplate/domain"
    "boilerplate/product"
    "github.com/jmoiron/sqlx"
)

type ProductRepo interface{ product.ProductRepo }

type productRepo struct{ db *sqlx.DB }

func NewProductRepo(db *sqlx.DB) ProductRepo { return &productRepo{db: db} }

func (r *productRepo) Create(p domain.Product) (*domain.Product, error) {
    // ... INSERT query
}
```

### 5. Add the handler + routes

```go
// rest/handlers/product/handler.go
package product

import middleware "boilerplate/rest/middlewares"

type Handler struct {
    middlewares *middleware.Middlewares
    svc         Service
}

func NewHandler(mw *middleware.Middlewares, svc Service) *Handler {
    return &Handler{middlewares: mw, svc: svc}
}
```

```go
// rest/handlers/product/routes.go
func (h *Handler) RegisterRoutes(mux *http.ServeMux, manager *middleware.Manager) {
    mux.Handle("GET /api/products", manager.With(
        http.HandlerFunc(h.List), h.middlewares.AuthenticateJWT,
    ))
    // ... other routes
}
```

### 6. Wire it up in cmd/serve.go

```go
productRepo := repo.NewProductRepo(dbCon)
productSvc  := product.NewService(productRepo)
prodHandler := productHandler.NewHandler(middlewares, productSvc)

server := rest.NewServer(cnf, exHandler, prodHandler) // add to server
```

### 7. Add the migration

```sql
-- migrations/0000002-create-products.up.sql
-- +migrate Up
CREATE TABLE products (
    id         BIGSERIAL PRIMARY KEY,
    user_id    BIGINT         NOT NULL,
    name       VARCHAR(255)   NOT NULL,
    price      DECIMAL(12, 2) NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ    NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ    NOT NULL DEFAULT NOW()
);
```

---

## Environment Variables

| Variable            | Description                        |
|---------------------|------------------------------------|
| `VERSION`           | App version string                 |
| `SERVICE_NAME`      | Service identifier                 |
| `HTTP_PORT`         | Port to listen on                  |
| `JWT_SECRET_KEY`    | HMAC-SHA256 signing secret         |
| `DB_HOST`           | PostgreSQL host                    |
| `DB_PORT`           | PostgreSQL port                    |
| `DB_NAME`           | Database name                      |
| `DB_USER`           | Database user                      |
| `DB_PASSWORD`       | Database password                  |
| `DB_ENABLE_SSL_MODE`| `true` or `false`                  |

---

## Middleware Notes

**Global** (applied to every request, registered in `server.go`):
- `Preflight` → handles `OPTIONS` early
- `Cors` → sets CORS headers
- `Logger` → logs method, path, duration

**Per-route** (applied via `manager.With(...)`):
- `AuthenticateJWT` → validates token, injects `userID` into `context`

Reading `userID` in a handler:
```go
userID, ok := r.Context().Value(middleware.UserIDKey).(int64)
if !ok {
    utils.SendError(w, http.StatusUnauthorized, "Unauthorized")
    return
}
```

---

## Improvements Over Original

- `SendError` now returns `{"error": "..."}` JSON instead of a plain string
- `TotalPages` calculation accounts for remainders correctly
- JWT auth checks for `Bearer` prefix case-insensitively
- Config loader uses a cleaner `mustGetEnv` / `mustGetInt` / `mustGetBool` helper pattern
- Migration runner logs the number of applied migrations

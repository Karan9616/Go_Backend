[README.md](https://github.com/user-attachments/files/36798151/README.md)
# Go E-Commerce Backend

A RESTful e-commerce backend built with **Golang**, **PostgreSQL**, and a layered architecture. The project includes customer registration and login, JWT-based access authentication, refresh-token rotation, product listing, and order creation.

> **Project status:** PostgreSQL persistence and the core authentication flow are implemented. This is an actively developed learning/project codebase, not yet production-hardened. Review the security notes before exposing it to the public internet.

## Table of Contents

- [Features](#features)
- [Tech Stack](#tech-stack)
- [Architecture](#architecture)
- [Project Structure](#project-structure)<img width="2862" height="1773" alt="go_backend_schema" src="https://github.com/user-attachments/assets/04b3e0c6-2649-4960-9c9e-47c629fc687c" />
<img width="2862" height="1773" alt="go_backend_architecture" src="https://github.com/user-attachments/assets/34754c66-b470-40fb-8c19-46b072c4a9af" />

- [Database Design](#database-design)
- [Prerequisites](#prerequisites)
- [Getting Started](#getting-started)
- [Environment Variables](#environment-variables)
- [Run the API](#run-the-api)
- [API Endpoints](#api-endpoints)
- [Example Requests](#example-requests)
- [Database Commands](#database-commands)
- [Run Tests](#run-tests)
- [Security and Known Limitations](#security-and-known-limitations)
- [Future Improvements](#future-improvements)

## Features

### Authentication and authorization

- Customer registration and login.
- Password hashing with `bcrypt`.
- JWT access-token generation and validation.
- Bearer-token authentication middleware.
- Role-checking middleware for customer/admin roles.
- Refresh-token rotation and logout/revocation.
- Refresh tokens stored as hashes in PostgreSQL.

### E-commerce functionality

- List all products.
- Retrieve a product by ID.
- Create an order for the authenticated customer.
- Retrieve orders.
- PostgreSQL-backed repositories for users, products, orders, and refresh tokens.

### Backend engineering

- Layered architecture: Handler → Service → Repository.
- Repository interfaces to separate business logic from persistence.
- PostgreSQL connection pooling through `database/sql` and `pgx`.
- SQL schema with primary keys, foreign keys, constraints, and indexes.
- Docker Compose configuration for local PostgreSQL.

## Tech Stack

| Area | Technology |
|---|---|
| Language | Go (`go 1.27.4` in `go.mod`) |
| HTTP server | Go standard library `net/http` |
| Database | PostgreSQL 17 |
| PostgreSQL driver | pgx v5 (`database/sql` stdlib adapter) |
| Authentication | JWT (`github.com/golang-jwt/jwt/v5`) |
| Password hashing | `golang.org/x/crypto/bcrypt` |
| Environment configuration | `github.com/joho/godotenv` |
| Local database environment | Docker Compose |

## Architecture

The application follows a layered design. HTTP handlers deal with transport concerns, services contain application/business logic, and repository implementations handle data persistence.

```text
                 HTTP Client
                      |
                      v
              Go HTTP Server
                net/http
                      |
          +-----------+-----------+
          |           |           |
          v           v           v
      Auth routes  Product      Order routes
          |        handlers        |
          v           |            v
      Auth handler    v       Auth middleware
          |         Product        |
          v         service        v
      Auth service     |       Order handler
          |            v            |
          |        Product repo    v
          |            |       Order service
          |            |            |
          v            v            v
      User repo     PostgreSQL   Order repo
          |                         |
          +------------+------------+
                       |
                       v
                  PostgreSQL
```

### Request flow

1. A client sends an HTTP request to the Go server.
2. The registered handler parses and validates the request.
3. Protected order routes pass through authentication middleware.
4. Middleware validates the access JWT and places the authenticated user's ID and role in the request context.
5. The handler calls the relevant service.
6. The service uses a repository interface to read or write data.
7. The PostgreSQL repository executes SQL queries.
8. The handler returns the HTTP response.

### Dependency injection

Repositories are constructed in `api/main.go` and passed into services. Services are then passed into handlers. This keeps the business logic independent of the concrete PostgreSQL implementation and makes alternative repository implementations possible.

## Project Structure

```text
Go_Backend/
├── api/
│   └── main.go
├── internal/
│   ├── auth/
│   │   ├── auth.go
│   │   ├── authhandler.go
│   │   ├── authmiddleware.go
│   │   ├── authservice.go
│   │   ├── auth_test.go
│   │   ├── jwt.go
│   │   ├── refershtoken.go
│   │   ├── refershtoken_memory.go
│   │   └── refershtoken_postgres.go
│   ├── database/
│   │   └── postgres.go
│   ├── migrations/
│   │   └── 001_init.sql
│   ├── order/
│   │   ├── handler.go
│   │   ├── memory.go
│   │   ├── order.go
│   │   ├── order_postgres.go
│   │   └── service.go
│   ├── platform/
│   │   └── httpx/
│   │       └── json.go
│   ├── product/
│   │   ├── handler.go
│   │   ├── memory.go
│   │   ├── product.go
│   │   ├── product_postgres.go
│   │   ├── seed.go
│   │   └── service.go
│   └── user/
│       ├── handler.go
│       ├── memory.go
│       ├── service.go
│       ├── user.go
│       └── user_postgres.go
├── docker-compose.yaml
├── go.mod
├── go.sum
└── README.md
```

## Database Design

The initial SQL schema is in [`internal/migrations/001_init.sql`](internal/migrations/001_init.sql).

### Tables

| Table | Purpose |
|---|---|
| `users` | Customer/admin accounts, email, password hash, role, and creation time |
| `products` | Product catalogue, price, stock, and creation time |
| `orders` | Customer orders, status, total amount, and creation time |
| `order_items` | Products and quantities associated with each order, including purchase-time unit price |
| `refresh_tokens` | Hashed refresh tokens, user association, expiry, revocation, and token-family rotation metadata |

### Entity relationships

```text
users
  | 1
  |--------------------< many orders
  |
  | 1
  |--------------------< many refresh_tokens


orders
  | 1
  |--------------------< many order_items


products
  | 1
  |--------------------< many order_items


refresh_tokens
  | replaced_by_hash
  +--------------------> refresh_tokens (self-reference)
```

- One user can have many orders.
- One order can contain many order items.
- Each order item references one product.
- One user can have multiple refresh-token records.
- A refresh-token record can reference its replacement token.

`order_items.unit_price` stores the price at the time of purchase so that historical order totals do not depend on future product-price changes.

## Prerequisites

Install the following:

- [Go](https://go.dev/dl/) — use a version compatible with the `go 1.27.4` directive in `go.mod`.
- [Docker Desktop](https://www.docker.com/products/docker-desktop/) or Docker Engine.
- Docker Compose.
- `curl` or [Postman](https://www.postman.com/) for API testing.

Verify your tools:

```bash
go version
docker --version
docker compose version
```

## Getting Started

### 1. Clone the repository

```bash
git clone https://github.com/<YOUR_GITHUB_USERNAME>/<YOUR_REPOSITORY_NAME>.git
cd <YOUR_REPOSITORY_NAME>
```

Replace the repository URL and directory with your actual GitHub repository details.

### 2. Download Go dependencies

Run this from the project root (the directory containing `go.mod`):

```bash
go mod download
```

### 3. Configure environment variables

Create a `.env` file in the project root:

```env
DATABASE_URL=postgres://ecommerce_user:ecommerce_password@localhost:5433/ecommerce_db?sslmode=disable
JWT_SECRET=replace-with-a-long-random-secret
```

Generate a strong secret rather than using the example value. For example:

```bash
openssl rand -base64 48
```

Copy the generated output into `JWT_SECRET`.

**Never commit `.env`, database credentials, or JWT secrets.** The repository's `.gitignore` already excludes `.env`.

### 4. Start PostgreSQL with Docker Compose

The included `docker-compose.yaml` starts PostgreSQL 17 Alpine with:

| Setting | Value |
|---|---|
| Container name | `ecommerce-postgres` |
| Database | `ecommerce_db` |
| User | `ecommerce_user` |
| Local host port | `5433` |
| Container port | `5432` |
| Persistent volume | `postgres_data` |

Start the database:

```bash
docker compose up -d
```

Check its status:

```bash
docker compose ps
```

Wait for the health check to report healthy. You can also run:

```bash
docker exec ecommerce-postgres pg_isready -U ecommerce_user -d ecommerce_db
```

### 5. Apply the database schema

The current application startup code connects to PostgreSQL but does **not** automatically execute SQL migrations. Apply the initial schema once to a new database:

```bash
docker exec -i ecommerce-postgres psql \
  -v ON_ERROR_STOP=1 \
  -U ecommerce_user \
  -d ecommerce_db \
  < internal/migrations/001_init.sql
```

Verify that the tables were created:

```bash
docker exec -it ecommerce-postgres psql \
  -U ecommerce_user \
  -d ecommerce_db \
  -c "\dt"
```

Expected tables:

```text
users
products
orders
order_items
refresh_tokens
```

> **Note:** `001_init.sql` is an initial schema script, not an idempotent migration. Do not run it repeatedly on an already initialized database. A migration runner/versioning tool should be added as the project evolves.

## Run the API

From the repository root:

```bash
go run ./api
```

The server listens on:

```text
http://localhost:8080
```

The application connects to PostgreSQL during startup and seeds products using the product seed function.

Stop the server with `Ctrl+C`.

## API Endpoints

The routes below reflect the route registrations currently present in the code.

### Authentication

| Method | Endpoint | Description |
|---|---|---|
| `POST` | `/auth/register` | Register a customer |
| `POST` | `/auth/login` | Log in and receive access/refresh tokens |
| `POST` | `/auth/refresh` | Rotate a refresh token and issue a new token pair |
| `POST` | `/auth/logout` | Revoke a refresh token |

### Products

| Method | Endpoint | Description | Authentication |
|---|---|---|---|
| `GET` | `/products` | List products | Not required in current route registration |
| `GET` | `/products/{id}` | Retrieve a product | Not required in current route registration |

### Orders

| Method | Endpoint | Description | Authentication |
|---|---|---|---|
| `POST` | `/orders` | Place an order for the authenticated customer | Required; customer role |
| `GET` | `/orders` | List orders | Required |
| `GET` | `/orders/{id}` | Retrieve an order by ID | Required |

**Authorization caveat:** Although the order read endpoints require authentication, the current handlers do not yet scope the returned orders to the authenticated customer or enforce order ownership. See [Security and Known Limitations](#security-and-known-limitations).

### Users

| Method | Endpoint | Description |
|---|---|---|
| `GET` | `/users` | List users |
| `GET` | `/users/{id}` | Retrieve a user |
| `POST` | `/users` | Create a user |

These legacy user routes are currently registered without authentication middleware. Do not expose them publicly in their current state.

## Example Requests

Use the following examples with the API running locally.

### Register a customer

```bash
curl -i -X POST http://localhost:8080/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Alice",
    "email": "alice@example.com",
    "password": "ChangeThisPassword123!"
  }'
```

The current registration handler returns a creation message.

### Log in

```bash
curl -i -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "alice@example.com",
    "password": "ChangeThisPassword123!"
  }'
```

The login endpoint returns the token response. Copy the access token and refresh token from the response.

### List products

```bash
curl -i http://localhost:8080/products
```

### Retrieve a product

Replace `<PRODUCT_ID>` with an ID returned by the product-list endpoint:

```bash
curl -i http://localhost:8080/products/<PRODUCT_ID>
```

### Place an order

Replace `<ACCESS_TOKEN>` and `<PRODUCT_ID>` with values from your environment:

```bash
curl -i -X POST http://localhost:8080/orders \
  -H "Authorization: Bearer <ACCESS_TOKEN>" \
  -H "Content-Type: application/json" \
  -d '{
    "items": [
      {
        "product_id": "<PRODUCT_ID>",
        "quantity": 2
      }
    ]
  }'
```

The customer ID is taken from the authenticated JWT identity by the handler; it is not supplied by the client.

### Refresh an access session

```bash
curl -i -X POST http://localhost:8080/auth/refresh \
  -H "Content-Type: application/json" \
  -d '{
    "refresh_token": "<REFRESH_TOKEN>"
  }'
```

Store the newly returned refresh token. With rotation, use the latest token for the next refresh request.

### Log out

```bash
curl -i -X POST http://localhost:8080/auth/logout \
  -H "Content-Type: application/json" \
  -d '{
    "refresh_token": "<LATEST_REFRESH_TOKEN>"
  }'
```

## Database Commands

Open a PostgreSQL shell:

```bash
docker exec -it ecommerce-postgres \
  psql -U ecommerce_user -d ecommerce_db
```

Useful `psql` commands:

```sql
\dt
\d users
\d products
\d orders
\d order_items
\d refresh_tokens
```

Exit:

```sql
\q
```

## Stop and Reset

Stop the containers while preserving database data:

```bash
docker compose down
```

Start the database again later:

```bash
docker compose up -d
```

**Warning: The following command deletes the named PostgreSQL volume and all database data stored in it.**

```bash
docker compose down -v
```

After a destructive reset, start PostgreSQL and apply `001_init.sql` again before starting the API.

## Run Tests

Run all Go tests:

```bash
go test ./...
```

Run tests with the race detector:

```bash
go test -race ./...
```

Run static analysis:

```bash
go vet ./...
```

The repository currently includes authentication tests in `internal/auth/auth_test.go`. Add service, handler, repository, and PostgreSQL integration tests as the project grows.

## Security and Known Limitations

This project is still under development. Address the following before deploying it to a public or production environment:

1. **Order ownership:** `GET /orders/{id}` currently fetches by order ID without checking that the authenticated customer owns the order.
2. **Order list isolation:** `GET /orders` currently retrieves all orders for any authenticated caller. Customer requests should be scoped to their own user ID; admin access should be handled explicitly.
3. **User route protection:** `/users` routes are currently registered without authentication or admin authorization.
4. **Sensitive logging:** Remove any access-token logging. Never log passwords, access tokens, or refresh tokens.
5. **Inventory management:** Add stock validation and atomic stock decrement as part of the order transaction to prevent overselling.
6. **Migrations:** Add a migration runner and schema version tracking rather than relying on manual execution of the initial SQL file.
7. **HTTP hardening:** Add request-body limits, stricter JSON decoding, server read/write/idle timeouts, and graceful shutdown.
8. **Error handling:** Avoid returning internal database errors directly to API clients.
9. **Testing:** Add tests for customer-to-customer order isolation, admin authorization, refresh-token reuse, concurrent refresh requests, and inventory edge cases.
10. **Production configuration:** Use managed secrets/environment configuration, TLS, restricted database credentials, and production-appropriate PostgreSQL settings.

## Future Improvements

- Enforce customer ownership and admin authorization on order operations.
- Add atomic inventory reservation/decrement during order placement.
- Add versioned database migrations.
- Add pagination, filtering, and sorting for product/order listing.
- Add comprehensive unit and PostgreSQL integration tests.
- Add structured logging, request IDs, health/readiness endpoints, and graceful shutdown.
- Add Dockerfile for the Go API and a complete multi-service Compose environment.
- Add CI pipeline for formatting, tests, vetting, and build checks.
- Add API documentation using OpenAPI/Swagger.

## Contributing

Contributions and suggestions are welcome. For significant changes, open an issue first to discuss the proposed change. Please include tests for new behavior and never commit secrets or local environment files.

## License

No license file is currently included. Add a `LICENSE` file before presenting this repository as open source, and choose a license that matches how you want others to use the project.

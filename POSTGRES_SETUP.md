# PostgreSQL setup

The API uses PostgreSQL through the repository interfaces. The HTTP handlers and
services continue to use the same domain repositories; `api/main.go` selects the
PostgreSQL implementations at startup.

## 1. Start PostgreSQL

Install Docker Desktop, then from the repository root run this in PowerShell:

```powershell
docker compose up -d --wait db
```

The Compose file starts a local database named `ecommerce` with development-only
credentials. Do not use the example password in production.

## 2. Create the tables

Apply the SQL migration once after the database starts:

```powershell
Get-Content .\migrations\001_init.sql | docker compose exec -T db psql -U app -d ecommerce
```

It is safe to apply this migration again: the tables and indexes use
`IF NOT EXISTS`.

The schema contains:

| Table | Purpose |
| --- | --- |
| `users` | User ID and name |
| `products` | Product catalog, integer price, stock, and creation time |
| `orders` | Order status and its customer reference |
| `order_items` | Product, quantity, and unit-price snapshot for each order line |

Foreign keys and check constraints prevent orders referencing missing users or
products and reject negative stock/prices or non-positive quantities.

## 3. Configure and run the API

Set the connection string in the same PowerShell window where you run the API:

```powershell
$env:DATABASE_URL = "postgres://app:local-dev-password@localhost:5432/ecommerce?sslmode=disable"
go run ./api
```

`.env.example` documents the local value, but the Go program reads the
`DATABASE_URL` environment variable directly; it does not load `.env` files.
The API exits with an explicit error if it cannot connect to PostgreSQL or if
the schema has not been applied.

The server seeds the four existing catalog products at startup. The database
repository ignores a seed row whose ID is already present, so restarting the
server does not duplicate or reset existing product rows.

## 4. Try the API in Postman

With the server running at `http://localhost:8080`:

1. **Create a user** — `POST /users`, JSON body:
   ```json
   { "name": "Alice" }
   ```
   Save the returned `id`.
2. **List products** — `GET /products`. Save a product `id`.
3. **Place an order** — `POST /orders`, JSON body:
   ```json
   {
     "customer_id": "USER_ID_FROM_STEP_1",
     "items": [
       { "product_id": "PRODUCT_ID_FROM_STEP_2", "quantity": 2 }
     ]
   }
   ```
4. **Read stored data** — use `GET /users`, `GET /orders`, or
   `GET /orders/ORDER_ID_FROM_RESPONSE`.
5. Stop and restart the API, then repeat the GET requests. The rows remain
   because they are stored in PostgreSQL rather than process memory.

`GET /products` and `GET /products/{id}` are the product routes currently
exposed by this project. The existing seed list populates products; there is no
product-creation HTTP route yet.

## Files involved

- `migrations/001_init.sql` — PostgreSQL table definitions and constraints
- `compose.yaml` — local development PostgreSQL container
- `internal/platform/postgres/` — database connection and repository adapters
- `api/main.go` — database-backed application wiring
- `internal/order/` — order line persistence and validation

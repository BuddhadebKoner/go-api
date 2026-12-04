# Go REST API: PostgreSQL + GORM

A learning project for building a REST API in Go with Chi, PostgreSQL, and GORM. This guide describes what is in the repository now and gives you a reliable place to continue learning later.

> **Learning project only:** the current API is not production-ready. In particular, the create-user handler has password-handling issues listed in [Next learning steps](#next-learning-steps). Use only disposable local data and sample credentials.

## What is implemented

- Go HTTP server using [Chi](https://github.com/go-chi/chi)
- PostgreSQL connection using GORM's PostgreSQL driver
- GORM auto-migration for the ten models in `internal/models`
- User repository methods for create, list, find by ID, and find by email
- HTTP endpoints to create a user, list users, and get one user by ID
- A shared JSON response helper with unit tests

The current API does **not** yet have update/delete endpoints, authentication, or JWT middleware.

## Project layout

```text
.
├── cmd/
│   └── api/
│       └── main.go                 # Application entry point and dependency wiring
├── internal/
│   ├── handlers/
│   │   └── user_handler.go         # HTTP request/response handling
│   ├── models/                     # GORM persistence models
│   ├── repository/
│   │   └── user_repo.go            # Database operations
│   └── routes/
│       └── user_routes.go          # User route registration
├── pkg/
│   └── utils/
│       ├── response.go             # JSON response helpers
│       └── response_test.go        # Response helper tests
├── basic.md                        # Additional API and architecture notes
├── go.mod
└── go.sum
```

`cmd/api` contains the executable entry point. Go's `internal` directory keeps application packages private to this module. The request flow is:

```text
HTTP request
  -> Chi route
  -> handler
  -> user repository
  -> GORM
  -> PostgreSQL
```

## Requirements

- Go version compatible with the `go` directive in [go.mod](./go.mod)
- PostgreSQL running locally or reachable over the network
- `psql` or another PostgreSQL client is useful for inspecting the database

Check the installed Go version:

```powershell
go version
```

## Configure PostgreSQL

Create a local database and user, or use an existing development database. For example, from `psql` as a PostgreSQL administrator:

```sql
CREATE USER goapi_user WITH PASSWORD 'replace-with-a-local-password';
CREATE DATABASE goapi OWNER goapi_user;
```

Create a `.env` file in the project root (next to `go.mod`):

```dotenv
APP_NAME=goapi
PORT=8080
DB_URL=host=localhost user=goapi_user password=replace-with-a-local-password dbname=goapi port=5432 sslmode=disable
```

Replace the sample password with your own local development password. Keep `.env` out of source control and never use real or production credentials in this learning project. GORM's PostgreSQL driver accepts PostgreSQL DSNs; see the [GORM PostgreSQL connection documentation](https://gorm.io/docs/connecting_to_the_database.html#PostgreSQL).

On startup, the application calls `AutoMigrate` for all ten models in `internal/models`. GORM creates or updates the corresponding tables to match the models; it does not delete columns. Each model embeds `gorm.Model`, which adds `ID`, `CreatedAt`, `UpdatedAt`, and `DeletedAt`. See the [data model analysis](../docs/data-model-analysis.md) for all table fields, relationships, and current persistence notes.

## Start the API

The current entry point loads `.env` from the relative path `../../.env`. Therefore, start it with `cmd\api` as the working directory:

```powershell
Set-Location .\cmd\api
go run .
```

The API connects to PostgreSQL, runs migrations for the ten models, and listens on port `8080`. Although `PORT` is loaded and printed, the current server code still binds to `:8080` directly; changing `PORT` does not change the listening port yet.

To stop the server, press `Ctrl+C`.

## Try the endpoints

Open another PowerShell terminal from the project root (or use another HTTP client).

### Health and root

```powershell
Invoke-WebRequest http://localhost:8080/
Invoke-WebRequest http://localhost:8080/health
```

### Create a user

```powershell
$body = @{
    name = "Example User"
    email = "example@example.test"
    password = "local-learning-password"
} | ConvertTo-Json

Invoke-RestMethod `
    -Method Post `
    -Uri http://localhost:8080/users `
    -ContentType "application/json" `
    -Body $body
```

### List users

```powershell
Invoke-RestMethod http://localhost:8080/users
```

### Get a user by ID

```powershell
Invoke-RestMethod http://localhost:8080/users/1
```

The `1` in the URL is an example; use an ID returned by the create/list endpoint. Invalid IDs return `400`, and IDs not found in the database return `404`.

The user endpoints return a JSON envelope with `status`, `msg`, and `data` fields. The response helper is in [response.go](./pkg/utils/response.go).

## Run the tests

From the project root:

```powershell
go test ./...
```

The existing tests cover the JSON response helpers. They do not require a running PostgreSQL server.

## How to continue learning

Follow the request through the layers rather than adding all features in one file:

1. **Trace a request:** start at `RegisterUserRoutes`, follow the handler call, then follow the repository method into GORM.
2. **Practice SQL:** inspect the `users` table and rows with `psql`:

   ```sql
   \dt
   \d users
   SELECT id, name, email, created_at FROM users;
   ```

3. **Fix and test user creation:** decode and validate the request before hashing its password; check and handle the bcrypt error; remove password/hash logging; and ensure API responses never expose the password.
4. **Improve the database layer:** handle duplicate email errors reliably and add repository tests. The unique email constraint is the final protection against duplicate values; a prior lookup alone cannot prevent concurrent duplicate requests.
5. **Add update and delete:** implement repository operations first, then handlers and routes, and return suitable HTTP status codes.
6. **Use configuration consistently:** load configuration once, validate required values such as `DB_URL`, and bind the HTTP server to the configured port.
7. **Add request validation and tests:** cover malformed JSON, missing fields, duplicate email, not-found records, and database failures.
8. **Learn migrations:** `AutoMigrate` is convenient while learning. For a deployed application, study versioned database migrations and review schema changes explicitly.

### Important current issue in create-user

Before using `POST /users`, inspect `Create` in [user_handler.go](./internal/handlers/user_handler.go). At present, it calls bcrypt before decoding the request body and prints the resulting hash. Consequently, the password is hashed while still empty, and sensitive derived data is written to standard output. The handler also returns the GORM user model, which includes the password field. Fix these before treating the endpoint as safe, even for anything beyond disposable local learning data.

## Useful Go and PostgreSQL commands

```powershell
# Run all packages' tests
go test ./...

# Check and download module dependencies
go mod tidy

# Format Go files
gofmt -w .\cmd .\internal .\pkg

# Build the API executable
go build -o .\goapi.exe .\cmd\api
```

`go.mod` records direct and transitive Go module dependencies; `go.sum` records checksums. Do not edit `go.sum` by hand.

## Resume checklist

When returning to this project:

1. Open this README and review [Next learning steps](#next-learning-steps).
2. Confirm PostgreSQL is running and the project-root `.env` has a valid local `DB_URL`.
3. From the project root, run `go test ./...`.
4. Start the server from `cmd\api` with `go run .`.
5. Try `GET /health`, then trace or fix `POST /users` before building more features.

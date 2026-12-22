# sso-auth

[![CI](https://github.com/MahmudovMZ/sso-auth/actions/workflows/ci.yml/badge.svg)](https://github.com/MahmudovMZ/sso-auth/actions)

> A lightweight, interface-driven Go SDK for user registration, login, bcrypt password hashing and JWT issuing.

Drop it into any Go service that needs email + password authentication, plug in your own database, and stop rewriting the same auth boilerplate.

---

## Table of Contents

- [Features](#features)
- [Requirements](#requirements)
- [Installation](#installation)
- [Quick Start](#quick-start)
- [How It Works](#how-it-works)
- [API Reference](#api-reference)
- [Errors](#errors)
- [Implementing `UserProvider`](#implementing-userprovider)
- [Examples](#examples)
  - [In-memory storage (runnable)](#in-memory-storage-runnable)
  - [PostgreSQL](#postgresql)
  - [HTTP handlers with `net/http`](#http-handlers-with-nethttp)
- [Verifying Tokens](#verifying-tokens)
- [Token Details & Limitations](#token-details--limitations)
- [Development](#development)
- [Changelog](#changelog)
- [License](#license)

---

## Features

- ✅ User registration with bcrypt password hashing
- ✅ User login that returns a signed JWT (HS256)
- ✅ Exported errors you can check with `errors.Is`
- ✅ Input validation and email normalization built in
- ✅ Unknown email and wrong password look the same, so registered emails are not revealed
- ✅ Interface-driven design: bring your own database
- ✅ No dependency on any specific database or web framework
- ✅ Small public API: `auth.New`, `Register`, `Login`

---

## Requirements

- **Go 1.26+** (as declared in [`go.mod`](go.mod))
- A JWT secret key. Use a random string of **at least 32 characters** and keep it out of source control (for example, load it from an environment variable).

---

## Installation

```bash
go get github.com/MahmudovMZ/sso-auth@latest
```

Packages you will import:

| Import path | What it gives you |
|---|---|
| `github.com/MahmudovMZ/sso-auth` | `auth.New` (the entry point), `auth.Service` and `auth.UserProvider` |
| `github.com/MahmudovMZ/sso-auth/pkg/models` | `models.User` and the library's errors (`models.ErrInvalidCredentials`, ...) |

Everything under `internal/` is an implementation detail and cannot be imported from your code.

---

## Quick Start

```go
import (
    auth "github.com/MahmudovMZ/sso-auth"
    "github.com/MahmudovMZ/sso-auth/pkg/models"
)

// 1. storage is your type that implements SaveUser and UserByEmail (see below).
authService, err := auth.New(storage, os.Getenv("JWT_SECRET"))
if err != nil {
    log.Fatal(err) // returned only if the secret is empty
}

// 2. Register a user.
err = authService.Register(ctx, "user@example.com", "securepassword")
if errors.Is(err, models.ErrUserAlreadyExists) {
    log.Println("this email is already taken")
}

// 3. Log in and get a JWT.
token, err := authService.Login(ctx, "user@example.com", "securepassword")
if errors.Is(err, models.ErrInvalidCredentials) {
    log.Println("wrong email or password")
}
fmt.Println("token:", token)
```

---

## How It Works

```
Your App
   │
   ▼
auth.New(storage, secretKey)
   │
   ├── Register(ctx, email, password)
   │      └── normalize + validate email, validate password
   │          → bcrypt.Hash(password) → new models.User{ID: uuid, ...} → storage.SaveUser(user)
   │
   └── Login(ctx, email, password)
          └── normalize + validate email, validate password
              → storage.UserByEmail(email) → bcrypt.Compare(password, hash) → JWT (HS256, 24h)
```

Validation, email normalization, bcrypt hashing, UUID generation and JWT signing all happen inside the library. You only write the storage layer.

---

## API Reference

### `auth.New`

```go
func New(storage UserProvider, secretKey string) (*Service, error)
```

Creates the authentication service. If `secretKey` is empty, it returns an error and a `nil` service.

### `Register`

```go
func (s *Service) Register(ctx context.Context, email, password string) error
```

1. Normalizes the email: trims spaces and converts it to lower case.
2. Validates the input. On invalid input it returns a [validation error](#errors) and does not touch the storage.
3. Hashes `password` with bcrypt (default cost). The password itself is never changed: spaces and case in it matter.
4. Builds a `models.User` with a new random `uuid.UUID`, the normalized email, the hash, and `CreatedAt`/`UpdatedAt` set to now.
5. Calls `storage.SaveUser`. Any error from your storage is returned unchanged, so `models.ErrUserAlreadyExists` from your storage reaches the caller.

### `Login`

```go
func (s *Service) Login(ctx context.Context, email, password string) (string, error)
```

1. Normalizes and validates the input exactly like `Register`.
2. Calls `storage.UserByEmail` with the normalized email.
3. Compares `password` with the stored bcrypt hash.
4. On success, returns a signed JWT that is valid for 24 hours.

An **unknown email and a wrong password both return `models.ErrInvalidCredentials`**, with the same error text. That way an attacker cannot use `Login` to find out which emails are registered. Any other error means that something failed (for example, your storage), and it is wrapped with context.

### `models.User`

```go
type User struct {
    ID           uuid.UUID // generated on Register
    Username     string    // optional, not set by the library
    Email        string    // login identifier, always normalized (lower case, no surrounding spaces)
    PasswordHash []byte    // bcrypt hash
    CreatedAt    time.Time
    UpdatedAt    time.Time
}
```

### Holding the service in your own types

`auth.New` returns `*auth.Service`, so you can keep the service in a struct field or pass it to functions:

```go
type Handler struct {
    auth *auth.Service
}

func NewHandler(svc *auth.Service) *Handler {
    return &Handler{auth: svc}
}
```

For unit tests of your own handlers, you can still hide it behind a small interface and pass a fake. `*auth.Service` satisfies it:

```go
type Authenticator interface {
    Register(ctx context.Context, email, password string) error
    Login(ctx context.Context, email, password string) (string, error)
}

var _ Authenticator = (*auth.Service)(nil)
```

---

## Errors

All errors live in `pkg/models`. They may be wrapped with extra context, so always check them with `errors.Is`, never by comparing strings.

| Error | Returned by | When |
|---|---|---|
| `ErrInvalidCredentials` | `Login` | Unknown email or wrong password |
| `ErrUserAlreadyExists` | your `SaveUser`, passed through by `Register` | The email is already taken |
| `ErrUserNotFound` | your `UserByEmail` (`Login` turns it into `ErrInvalidCredentials`) | No user has this email |
| `ErrEmptyEmail` | `Register`, `Login` | The email is empty or only spaces |
| `ErrWrongEmailFormat` | `Register`, `Login` | The email has no `@` |
| `ErrEmptyPassword` | `Register`, `Login` | The password is empty |
| `ErrPassIsTooLong` | `Register`, `Login` | The password is longer than 72 **bytes** (the bcrypt limit; a Cyrillic letter takes 2 bytes) |

Typical mapping to HTTP status codes:

| Error | Status |
|---|---|
| validation errors (`ErrEmptyEmail`, `ErrWrongEmailFormat`, `ErrEmptyPassword`, `ErrPassIsTooLong`) | `400 Bad Request` |
| `ErrUserAlreadyExists` | `409 Conflict` |
| `ErrInvalidCredentials` | `401 Unauthorized` |
| anything else | `500 Internal Server Error` (log it, do not show it to the user) |

What the library validates is deliberately minimal: an email must contain `@`, and a password must be 1 to 72 bytes. Rules such as a **minimum password length** are your application's policy: check them before calling `Register`.

---

## Implementing `UserProvider`

`sso-auth` does not care which database you use. Your storage type implements `auth.UserProvider`, which has two methods:

```go
type UserProvider interface {
    SaveUser(ctx context.Context, user *models.User) error
    UserByEmail(ctx context.Context, email string) (*models.User, error)
}
```

Add a compile-time check next to your type. If a method is missing or has the wrong signature, your code will not compile:

```go
var _ auth.UserProvider = (*PostgresStorage)(nil)
```

Rules your implementation must follow:

- **`SaveUser`** must persist at least `ID`, `Email`, `PasswordHash` and `CreatedAt`. If the email is already taken, it must return `models.ErrUserAlreadyExists` (wrapping it with `%w` is fine).
- **`UserByEmail`** must return the user if it exists. If it does not, it must return `models.ErrUserNotFound` (wrapping it with `%w` is fine).
- **`UserByEmail` must never return `nil, nil`.** Return either a user or an error. If it does return `nil, nil`, `Login` fails with an error instead of logging anyone in.
- `UserByEmail` must return the `PasswordHash` exactly as it was saved.
- Any other error (database down, timeout) can be returned as is. The library wraps it and does **not** turn it into `ErrInvalidCredentials`.
- Emails arrive **already normalized** (trimmed and lower-cased), so you can compare them directly. A `UNIQUE` constraint on the email column is still recommended.
- Store `PasswordHash` as binary (`BYTEA`, `BLOB`) or as text. A bcrypt hash is plain ASCII, so either works.

> **Upgrading from v0.3.x?** Since v0.4.0, emails are normalized. If your database already has emails with upper-case letters or surrounding spaces, normalize those rows (for example, `UPDATE users SET email = lower(trim(email))`), or those users will not be able to log in. See the [changelog](CHANGELOG.md).

---

## Examples

### In-memory storage (runnable)

A complete program with no database. Copy it into `main.go`, run `go mod init demo && go get github.com/MahmudovMZ/sso-auth@latest`, then `go run .`.

```go
package main

import (
    "context"
    "errors"
    "fmt"
    "log"
    "sync"

    auth "github.com/MahmudovMZ/sso-auth"
    "github.com/MahmudovMZ/sso-auth/pkg/models"
)

type MemoryStorage struct {
    mu    sync.RWMutex
    users map[string]models.User // key: email
}

func NewMemoryStorage() *MemoryStorage {
    return &MemoryStorage{users: make(map[string]models.User)}
}

func (s *MemoryStorage) SaveUser(_ context.Context, user *models.User) error {
    s.mu.Lock()
    defer s.mu.Unlock()
    if _, ok := s.users[user.Email]; ok {
        return models.ErrUserAlreadyExists
    }
    s.users[user.Email] = *user
    return nil
}

func (s *MemoryStorage) UserByEmail(_ context.Context, email string) (*models.User, error) {
    s.mu.RLock()
    defer s.mu.RUnlock()
    user, ok := s.users[email]
    if !ok {
        return nil, models.ErrUserNotFound
    }
    return &user, nil
}

func main() {
    ctx := context.Background()

    authService, err := auth.New(NewMemoryStorage(), "change-me-to-a-long-random-secret-key")
    if err != nil {
        log.Fatal(err)
    }

    // The email is normalized: it is stored as "alice@example.com".
    if err := authService.Register(ctx, "  Alice@Example.com ", "s3cret-pass"); err != nil {
        log.Fatal(err)
    }

    token, err := authService.Login(ctx, "alice@example.com", "s3cret-pass")
    if err != nil {
        log.Fatal(err)
    }
    fmt.Println("token:", token)

    _, err = authService.Login(ctx, "alice@example.com", "wrong")
    fmt.Println("wrong password:", errors.Is(err, models.ErrInvalidCredentials))

    _, err = authService.Login(ctx, "nobody@example.com", "s3cret-pass")
    fmt.Println("unknown email:", errors.Is(err, models.ErrInvalidCredentials))

    err = authService.Register(ctx, "ALICE@example.com", "another-pass")
    fmt.Println("duplicate email:", errors.Is(err, models.ErrUserAlreadyExists))
}
```

### PostgreSQL

Schema:

```sql
CREATE TABLE users (
    id            UUID        PRIMARY KEY,
    username      TEXT        NOT NULL DEFAULT '',
    email         TEXT        NOT NULL UNIQUE,
    password_hash BYTEA       NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL,
    updated_at    TIMESTAMPTZ NOT NULL
);
```

Storage built on `database/sql`. The example uses the [pgx](https://github.com/jackc/pgx) driver; any Postgres driver works.

```go
package storage

import (
    "context"
    "database/sql"
    "errors"
    "fmt"

    "github.com/MahmudovMZ/sso-auth/pkg/models"
    "github.com/jackc/pgx/v5/pgconn"
    _ "github.com/jackc/pgx/v5/stdlib" // registers the "pgx" driver
)

type PostgresStorage struct {
    db *sql.DB
}

func NewPostgres(dsn string) (*PostgresStorage, error) {
    db, err := sql.Open("pgx", dsn)
    if err != nil {
        return nil, err
    }
    if err := db.Ping(); err != nil {
        return nil, err
    }
    return &PostgresStorage{db: db}, nil
}

func (s *PostgresStorage) SaveUser(ctx context.Context, u *models.User) error {
    _, err := s.db.ExecContext(ctx,
        `INSERT INTO users (id, username, email, password_hash, created_at, updated_at)
         VALUES ($1, $2, $3, $4, $5, $6)`,
        u.ID, u.Username, u.Email, u.PasswordHash, u.CreatedAt, u.UpdatedAt,
    )
    var pgErr *pgconn.PgError
    if errors.As(err, &pgErr) && pgErr.Code == "23505" { // unique_violation
        return models.ErrUserAlreadyExists
    }
    if err != nil {
        return fmt.Errorf("save user: %w", err)
    }
    return nil
}

func (s *PostgresStorage) UserByEmail(ctx context.Context, email string) (*models.User, error) {
    u := &models.User{}
    err := s.db.QueryRowContext(ctx,
        `SELECT id, username, email, password_hash, created_at, updated_at
         FROM users WHERE email = $1`, email,
    ).Scan(&u.ID, &u.Username, &u.Email, &u.PasswordHash, &u.CreatedAt, &u.UpdatedAt)
    if errors.Is(err, sql.ErrNoRows) {
        return nil, models.ErrUserNotFound
    }
    if err != nil {
        return nil, fmt.Errorf("user by email: %w", err)
    }
    return u, nil
}
```

Wiring it up:

```go
store, err := storage.NewPostgres(os.Getenv("DATABASE_URL"))
if err != nil {
    log.Fatal(err)
}
authService, err := auth.New(store, os.Getenv("JWT_SECRET"))
```

### HTTP handlers with `net/http`

`POST /register` and `POST /login` endpoints, plus a protected `GET /me` route. The handlers take an `Authenticator` interface instead of `*auth.Service`, so you can test them with a fake. `MemoryStorage` comes from the [in-memory example](#in-memory-storage-runnable), and `ParseToken` comes from [Verifying Tokens](#verifying-tokens).

```go
type Authenticator interface {
    Register(ctx context.Context, email, password string) error
    Login(ctx context.Context, email, password string) (string, error)
}

type credentials struct {
    Email    string `json:"email"`
    Password string `json:"password"`
}

// isValidationError reports whether err means "the client sent bad input".
func isValidationError(err error) bool {
    return errors.Is(err, models.ErrEmptyEmail) ||
        errors.Is(err, models.ErrWrongEmailFormat) ||
        errors.Is(err, models.ErrEmptyPassword) ||
        errors.Is(err, models.ErrPassIsTooLong)
}

func registerHandler(svc Authenticator) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        var c credentials
        if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
            http.Error(w, "invalid JSON", http.StatusBadRequest)
            return
        }
        // Minimum length is the application's policy, not the library's.
        if len(c.Password) < 8 {
            http.Error(w, "password must be at least 8 characters", http.StatusBadRequest)
            return
        }

        err := svc.Register(r.Context(), c.Email, c.Password)
        switch {
        case err == nil:
            w.WriteHeader(http.StatusCreated)
        case isValidationError(err):
            http.Error(w, err.Error(), http.StatusBadRequest)
        case errors.Is(err, models.ErrUserAlreadyExists):
            http.Error(w, "user already exists", http.StatusConflict)
        default:
            log.Println("register:", err)
            http.Error(w, "internal error", http.StatusInternalServerError)
        }
    }
}

func loginHandler(svc Authenticator) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        var c credentials
        if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
            http.Error(w, "invalid JSON", http.StatusBadRequest)
            return
        }

        token, err := svc.Login(r.Context(), c.Email, c.Password)
        switch {
        case err == nil:
            w.Header().Set("Content-Type", "application/json")
            json.NewEncoder(w).Encode(map[string]string{"token": token})
        case isValidationError(err):
            http.Error(w, err.Error(), http.StatusBadRequest)
        case errors.Is(err, models.ErrInvalidCredentials):
            http.Error(w, "invalid email or password", http.StatusUnauthorized)
        default:
            log.Println("login:", err)
            http.Error(w, "internal error", http.StatusInternalServerError)
        }
    }
}

type ctxKey struct{}

// RequireAuth checks the "Authorization: Bearer <token>" header
// and puts the user ID into the request context.
func RequireAuth(secret string, next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        raw, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
        if !ok {
            http.Error(w, "missing token", http.StatusUnauthorized)
            return
        }
        userID, err := ParseToken(raw, secret)
        if err != nil {
            http.Error(w, "invalid token", http.StatusUnauthorized)
            return
        }
        next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, userID)))
    })
}

func main() {
    secret := os.Getenv("JWT_SECRET")
    authService, err := auth.New(NewMemoryStorage(), secret)
    if err != nil {
        log.Fatal(err)
    }

    mux := http.NewServeMux()
    mux.HandleFunc("POST /register", registerHandler(authService))
    mux.HandleFunc("POST /login", loginHandler(authService))
    mux.Handle("GET /me", RequireAuth(secret, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        fmt.Fprintf(w, "hello, user %s\n", r.Context().Value(ctxKey{}).(uuid.UUID))
    })))

    log.Fatal(http.ListenAndServe(":8080", mux))
}
```

Trying it out:

```bash
export JWT_SECRET="change-me-to-a-long-random-secret-key"
go run .
```

```bash
curl -i -X POST localhost:8080/register -d '{"email":"alice@example.com","password":"s3cret-pass"}'
```

```bash
TOKEN=$(curl -s -X POST localhost:8080/login -d '{"email":"alice@example.com","password":"s3cret-pass"}' | jq -r .token)
```

```bash
curl -H "Authorization: Bearer $TOKEN" localhost:8080/me
```

---

## Verifying Tokens

`sso-auth` only **issues** tokens. To check a token on incoming requests, parse it with [`golang-jwt/jwt/v5`](https://github.com/golang-jwt/jwt), the same library used internally, and the same secret:

```go
import (
    "errors"

    "github.com/golang-jwt/jwt/v5"
    "github.com/google/uuid"
)

// ParseToken validates the signature and expiry and returns the user ID from "sub".
func ParseToken(raw, secret string) (uuid.UUID, error) {
    token, err := jwt.Parse(raw,
        func(t *jwt.Token) (any, error) { return []byte(secret), nil },
        jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}), // reject other algorithms, including "none"
        jwt.WithExpirationRequired(),
    )
    if err != nil {
        return uuid.Nil, err
    }
    sub, err := token.Claims.GetSubject()
    if err != nil {
        return uuid.Nil, err
    }
    if sub == "" {
        return uuid.Nil, errors.New("token has no subject")
    }
    return uuid.Parse(sub)
}
```

Always pin the algorithm with `WithValidMethods`. Without it, a forged token that names a different algorithm may be accepted.

---

## Token Details & Limitations

What a token contains:

| Property | Value |
|---|---|
| Algorithm | HS256 (HMAC-SHA256, symmetric secret) |
| `sub` claim | User ID (`models.User.ID` as a UUID string) |
| `exp` claim | Issue time + **24 hours** |
| Other claims | none (no `iat`, `iss`, `aud`, email or roles) |

Current limitations, to plan around:

- **Fixed lifetime.** The 24-hour expiry cannot be changed yet.
- **No verification helper.** Validate tokens yourself, as shown in [Verifying Tokens](#verifying-tokens).
- **No refresh tokens, logout or revocation.** A token stays valid until it expires. If you need to revoke tokens, keep a denylist in your own storage.
- **Minimal validation.** The library only checks that the email contains `@` and that the password is 1–72 bytes. Stricter rules (minimum password length, email format) are up to your application.
- **No timing protection.** `Login` answers faster for an unknown email than for a wrong password, because it skips the slow bcrypt check. The error is the same, but response time can still hint whether an email is registered. Rate-limit your login endpoint.
- **Shared secret.** Every service that verifies tokens needs the same secret. If it leaks, anyone can mint valid tokens, so rotate it if that happens.

---

## Development

```bash
git clone https://github.com/MahmudovMZ/sso-auth.git
```

```bash
cd sso-auth
```

```bash
go test -race ./...
```

```bash
go vet ./...
```

Project layout:

```
.
├── auth.go                    # public API: auth.New, auth.Service, auth.UserProvider
├── auth_test.go               # integration tests for the whole flow
├── auth_api_test.go           # public API compatibility tests
├── pkg/models/
│   ├── user.go                # public User model
│   └── errors.go              # public errors
└── internal/
    ├── service/               # Register / Login logic, validation, UserProvider interface
    ├── hasher/                # bcrypt PasswordHasher
    └── lib/jwt/               # HS256 token issuing
```

CI runs `go vet` and the tests with `-race` on every push and pull request to `main` ([workflow](.github/workflows/ci.yml)).

---

## Changelog

See [CHANGELOG.md](CHANGELOG.md) for what changed in each version.

---

## License

[MIT](LICENSE.txt)

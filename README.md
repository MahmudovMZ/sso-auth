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
- [Implementing `UserProvider`](#implementing-userprovider)
- [Examples](#examples)
  - [In-memory storage (runnable)](#in-memory-storage-runnable)
  - [PostgreSQL](#postgresql)
  - [HTTP handlers with `net/http`](#http-handlers-with-nethttp)
- [Verifying Tokens](#verifying-tokens)
- [Token Details & Limitations](#token-details--limitations)
- [Development](#development)
- [License](#license)

---

## Features

- ✅ User registration with bcrypt password hashing
- ✅ User login that returns a signed JWT (HS256)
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
| `github.com/MahmudovMZ/sso-auth` | `auth.New`: the entry point |
| `github.com/MahmudovMZ/sso-auth/pkg/models` | `models.User`: the struct your storage saves and loads |

Everything under `internal/` is an implementation detail and cannot be imported from your code.

---

## Quick Start

```go
import (
    auth "github.com/MahmudovMZ/sso-auth"
)

// 1. storage is your type that implements SaveUser and UserByEmail (see below).
authService, err := auth.New(storage, os.Getenv("JWT_SECRET"))
if err != nil {
    log.Fatal(err) // returned only if the secret is empty
}

// 2. Register a user.
if err := authService.Register(ctx, "user@example.com", "securepassword"); err != nil {
    log.Println("registration failed:", err)
}

// 3. Log in and get a JWT.
token, err := authService.Login(ctx, "user@example.com", "securepassword")
if err != nil {
    log.Println("login failed:", err)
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
   │      └── bcrypt.Hash(password) → new models.User{ID: uuid, ...} → storage.SaveUser(user)
   │
   └── Login(ctx, email, password)
          └── storage.UserByEmail(email) → bcrypt.Compare(password, hash) → JWT (HS256, 24h)
```

bcrypt hashing, UUID generation and JWT signing all happen inside the library. You only write the storage layer.

---

## API Reference

### `auth.New`

```go
func New(storage UserProvider, secretKey string) (*AuthService, error)
```

Creates the authentication service. Returns an error if `secretKey` is empty.

### `Register`

```go
func (s *AuthService) Register(ctx context.Context, email, password string) error
```

1. Hashes `password` with bcrypt (default cost).
2. Builds a `models.User` with a new random `uuid.UUID`, the `email`, the hash, and `CreatedAt`/`UpdatedAt` set to now.
3. Calls `storage.SaveUser`. Any error from your storage is returned unchanged.

> The library does **not** validate the email format or password strength, and does **not** check whether the email is already taken. Do that before calling `Register`, or enforce it in your database (for example, with a `UNIQUE` constraint).

### `Login`

```go
func (s *AuthService) Login(ctx context.Context, email, password string) (string, error)
```

1. Calls `storage.UserByEmail`. Any error from your storage (such as "not found") is returned unchanged.
2. Compares `password` with the stored bcrypt hash. A wrong password returns an error.
3. On success, returns a signed JWT that is valid for 24 hours.

> When you expose `Login` to clients, answer every error with the same generic message (for example, `401 invalid credentials`). That way an attacker cannot tell "no such user" from "wrong password".

### `models.User`

```go
type User struct {
    ID           uuid.UUID // generated on Register
    Username     string    // optional, not set by the library
    Email        string    // login identifier
    PasswordHash []byte    // bcrypt hash
    CreatedAt    time.Time
    UpdatedAt    time.Time
}
```

### Holding the service in your own types

`auth.New` returns a type from an `internal` package, so you cannot name it in your code. Store the service in a variable, or, better, behind a small interface you define:

```go
type Authenticator interface {
    Register(ctx context.Context, email, password string) error
    Login(ctx context.Context, email, password string) (string, error)
}

var svc Authenticator = authService
```

The interface also makes your handlers easy to test with a fake.

---

## Implementing `UserProvider`

`sso-auth` does not care which database you use. Your storage type needs two methods:

```go
type UserProvider interface {
    SaveUser(ctx context.Context, user *models.User) error
    UserByEmail(ctx context.Context, email string) (*models.User, error)
}
```

Rules your implementation must follow:

- `SaveUser` must persist at least `ID`, `Email`, `PasswordHash` and `CreatedAt`. It should return an error if the email already exists.
- `UserByEmail` must return **either** a non-nil `*models.User` **or** a non-nil error. Returning `nil, nil` makes `Login` panic.
- `UserByEmail` must return the `PasswordHash` exactly as it was saved.
- Store `PasswordHash` as binary (`BYTEA`, `BLOB`) or as text. A bcrypt hash is plain ASCII, so either works.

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

var (
    ErrUserExists   = errors.New("user already exists")
    ErrUserNotFound = errors.New("user not found")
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
        return ErrUserExists
    }
    s.users[user.Email] = *user
    return nil
}

func (s *MemoryStorage) UserByEmail(_ context.Context, email string) (*models.User, error) {
    s.mu.RLock()
    defer s.mu.RUnlock()
    user, ok := s.users[email]
    if !ok {
        return nil, ErrUserNotFound
    }
    return &user, nil
}

func main() {
    ctx := context.Background()

    authService, err := auth.New(NewMemoryStorage(), "change-me-to-a-long-random-secret-key")
    if err != nil {
        log.Fatal(err)
    }

    if err := authService.Register(ctx, "alice@example.com", "s3cret-pass"); err != nil {
        log.Fatal(err)
    }

    token, err := authService.Login(ctx, "alice@example.com", "s3cret-pass")
    if err != nil {
        log.Fatal(err)
    }
    fmt.Println("token:", token)

    if _, err := authService.Login(ctx, "alice@example.com", "wrong"); err != nil {
        fmt.Println("wrong password rejected:", err != nil)
    }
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

var (
    ErrUserExists   = errors.New("user already exists")
    ErrUserNotFound = errors.New("user not found")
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
        return ErrUserExists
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
        return nil, ErrUserNotFound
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

`POST /register` and `POST /login` endpoints, plus a protected `GET /me` route. `ParseToken` comes from [Verifying Tokens](#verifying-tokens).

```go
type Authenticator interface {
    Register(ctx context.Context, email, password string) error
    Login(ctx context.Context, email, password string) (string, error)
}

type credentials struct {
    Email    string `json:"email"`
    Password string `json:"password"`
}

func registerHandler(svc Authenticator) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        var c credentials
        if err := json.NewDecoder(r.Body).Decode(&c); err != nil || c.Email == "" || len(c.Password) < 8 {
            http.Error(w, "invalid request", http.StatusBadRequest)
            return
        }
        err := svc.Register(r.Context(), c.Email, c.Password)
        if errors.Is(err, ErrUserExists) { // the error your storage returns
            http.Error(w, "user already exists", http.StatusConflict)
            return
        }
        if err != nil {
            http.Error(w, "internal error", http.StatusInternalServerError)
            return
        }
        w.WriteHeader(http.StatusCreated)
    }
}

func loginHandler(svc Authenticator) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        var c credentials
        if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
            http.Error(w, "invalid request", http.StatusBadRequest)
            return
        }
        token, err := svc.Login(r.Context(), c.Email, c.Password)
        if err != nil {
            // Same answer for "no such user" and "wrong password".
            http.Error(w, "invalid credentials", http.StatusUnauthorized)
            return
        }
        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(map[string]string{"token": token})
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
- **No input validation.** Check email format and password length before calling `Register`. bcrypt only uses the **first 72 bytes** of a password, and `Register` returns an error for anything longer.
- **Email uniqueness is your job.** Enforce it in `SaveUser` or with a database constraint.
- **Raw errors.** `Login` returns your storage's error for an unknown user and a bcrypt error for a wrong password. There are no exported sentinel errors yet, so treat any `Login` error as "invalid credentials".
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
go test ./...
```

```bash
go vet ./...
```

Project layout:

```
.
├── auth.go                    # public entry point: auth.New
├── pkg/models/user.go         # public User model
└── internal/
    ├── service/               # Register / Login logic and the UserProvider interface
    ├── hasher/                # bcrypt PasswordHasher
    └── lib/jwt/               # HS256 token issuing
```

CI runs `go vet` and the tests with `-race` on every push and pull request to `main` ([workflow](.github/workflows/ci.yml)).

---

## License

[MIT](LICENSE.txt)

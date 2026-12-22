# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).
Until v1.0.0, minor versions may contain behavior changes; they are always listed under **Changed**.

## [Unreleased]

### Added

- `auth.Service`: the public service type returned by `auth.New`. You can now name it in your own code,
  for example in a struct field or a function parameter. It exposes only `Register` and `Login`;
  internal changes no longer leak into the public API.
- `auth.UserProvider`: the public name of the storage interface. It is an alias of the internal
  definition, so there is a single source of truth for the contract, and its doc comment lists
  the rules an implementation must follow.
- Compatibility tests for the public API (`auth_api_test.go`).

### Changed

- `auth.New` now accepts `auth.UserProvider` and returns `*auth.Service` instead of a type from an
  internal package. Existing code keeps compiling without changes: `Register` and `Login` have the
  same signatures, and errors are passed through unchanged.

## [0.4.0]

### Added

- Exported errors in `pkg/models` that callers can check with `errors.Is`:
  - `ErrInvalidCredentials`: returned by `Login` for an unknown email or a wrong password.
  - `ErrUserNotFound`: returned by a `UserProvider` when no user has the given email.
  - `ErrUserAlreadyExists`: returned by a `UserProvider` when the email is already taken.
  - Input validation errors: `ErrEmptyEmail`, `ErrWrongEmailFormat`, `ErrEmptyPassword`, `ErrPassIsTooLong`.
- Input validation in `Register` and `Login`. It runs before any storage call or password hashing:
  - the email must not be empty and must contain `@`;
  - the password must not be empty and must be at most 72 bytes (the bcrypt limit).
- Email normalization: `Register` and `Login` trim spaces and lower-case the email,
  so `" Alice@Example.COM "` and `"alice@example.com"` are the same user.
  Passwords are never changed.
- A documented contract for `UserProvider`: which errors to return, and never `(nil, nil)`.
- Unit tests for the hasher, the service and the errors, and integration tests for the whole
  `auth.New` → `Register` → `Login` flow.
- Doc comments for all public errors and internal packages.

### Changed

- **Behavior change:** a wrong password now returns `models.ErrInvalidCredentials`.
  Before, it returned a wrapped bcrypt error (`failed to compare password: crypto/bcrypt: ...`).
  If you compared error strings, switch to `errors.Is(err, models.ErrInvalidCredentials)`.
- **Behavior change:** when the storage returns `models.ErrUserNotFound`, `Login` now returns
  `models.ErrInvalidCredentials`, so callers cannot find out which emails are registered.
  Other storage errors are wrapped with context and returned.
- **Behavior change:** emails reach your `UserProvider` already normalized (trimmed and lower-cased).
  If your database already has users with upper-case letters or spaces in their emails,
  normalize those rows, or those users will not be able to log in.
- Internal: `PasswordHasher.Compare` now returns only `error` instead of `(bool, error)`.
- README rewritten with a full usage guide, verified examples and a list of limitations.

### Fixed

- A wrong password was never reported as "invalid credentials": the `!ok` branch in `Login`
  was unreachable, because bcrypt reports a mismatch as an error.
- `Login` panicked when a `UserProvider` returned `(nil, nil)`. It now returns an error.
- A corrupted password hash in the database is no longer reported as a wrong password.

## [0.3.0]

### Changed

- **Breaking:** removed `UserByID` from the `UserProvider` interface. A provider now needs
  only `SaveUser` and `UserByEmail`.
- Improved doc comments for the `auth`, `service` and `models` packages.
- Added a CI badge to the README.

## [0.2.0]

### Added

- GitHub Actions CI workflow: `go vet` and tests with the race detector.

### Fixed

- `auth.New` did not return the error when the JWT manager could not be created.
- Password comparison errors in `Login` are now wrapped with context.

## [0.1.0]

### Added

- First release: `auth.New`, `Register` with bcrypt password hashing, and `Login` that returns
  an HS256 JWT valid for 24 hours. Storage is provided by the caller through `UserProvider`.

[Unreleased]: https://github.com/MahmudovMZ/sso-auth/compare/v0.4.0...HEAD
[0.4.0]: https://github.com/MahmudovMZ/sso-auth/compare/v0.3.0...v0.4.0
[0.3.0]: https://github.com/MahmudovMZ/sso-auth/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/MahmudovMZ/sso-auth/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/MahmudovMZ/sso-auth/releases/tag/v0.1.0

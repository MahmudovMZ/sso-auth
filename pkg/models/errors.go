package models

import "errors"

// Errors returned by the library and by UserProvider implementations.
// Check them with errors.Is, because they may be wrapped with extra context.
var (
	// ErrInvalidCredentials is returned by Login when the email is unknown
	// or the password is wrong. Both cases return the same error on purpose,
	// so callers cannot find out which emails are registered.
	ErrInvalidCredentials = errors.New("invalid password or email")

	// ErrUserNotFound must be returned (or wrapped) by UserProvider.UserByEmail
	// when no user has the given email. Login turns it into ErrInvalidCredentials.
	ErrUserNotFound = errors.New("user not found")

	// ErrUserAlreadyExists must be returned (or wrapped) by UserProvider.SaveUser
	// when the email is already taken. Register passes it through to the caller.
	ErrUserAlreadyExists = errors.New("user already exists")
)

// Input validation errors returned by Register and Login
// before any storage call or password hashing.
var (
	// ErrEmptyEmail is returned when the email is empty or contains only spaces.
	ErrEmptyEmail = errors.New("email can not be empty")

	// ErrEmptyPassword is returned when the password is empty.
	ErrEmptyPassword = errors.New("password can not be empty")

	// ErrPassIsTooLong is returned when the password is longer than 72 bytes
	// (bytes, not characters), the maximum that bcrypt supports.
	ErrPassIsTooLong = errors.New("password is greater than 72 bytes")

	// ErrWrongEmailFormat is returned when the email has no "@" sign.
	ErrWrongEmailFormat = errors.New("wrong email format")
)

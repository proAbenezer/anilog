package user

import (
	"errors"
	"time"
)

var (
	ErrUserNotFound        = errors.New("user Not found")
	ErrNameRequired        = errors.New("name is required")
	ErrUsernameRequired    = errors.New("username is required")
	ErrUsernameIsNotUnique = errors.New("username is already taken")
	ErrEmailRequired       = errors.New("password is required")
	ErrEmailIsNotUnique    = errors.New("username is already taken")
	ErrPasswordRequired    = errors.New("password is required")
	ErrInvalidName         = errors.New(`name must be 2-100 characters and contains only letters `)
	ErrInvlaidUsername     = errors.New(`username must be 2-100 characters start with letter or underscore and contains only letter, underscore and number`)
	ErrInvalidEmail        = errors.New(`email must be a valid email address and no more 254 characters`)
	ErrInvalidPassword     = errors.New(`passowrd must be 8-20 characters`)
)

type User struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Username  string    `json:"username"`
	Email     string    `json:"email"`
	Password  string    `json:"password"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CreateNewUserRquest struct {
	Name     string `json:"name"`
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type UpdateRequest struct {
	Name     string `json:"name"`
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

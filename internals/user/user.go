package user

import (
	"errors"
	"time"
)

var (
	ErrUserNotFound = errors.New("user Not found")
	ErrNameRequired = errors.New("name is required")
	ErrUsernameRequired = errors.New("username is required")
	ErrEmailRequired = errors.New("password is required")
	ErrPasswordRequired = errors.New("password is required")

)

type User struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Username string `json:"username"`
	Email string `json:"email"`
	Password string `json:"password"` 
	CreatedAt time.Time `json:"created_at"`
}

type CreateNewUserRquest struct{
	Name     string `json:"name"`
	Username string `json:"username"`
	Email string `json:"email"`
	Password string `json:"password"` 
	CreatedAt time.Time `json:"created_at"`

}

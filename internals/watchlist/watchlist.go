package watchlist

import (
	"time"
)

type Watchlist struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CreateWatchlistRequest struct {
	UserID string `json:"user_id"`
	Name   string `json:"name"`
}

type UpdateWatchlistRequest struct {
	UserID string `json:"user_id"`
	Name   string `json:"name"`
}

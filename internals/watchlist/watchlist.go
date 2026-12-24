package watchlist

import (
	"time"
)

type Watchlist struct {
	ID              string    `json:"id"`
	UserID          string    `json:"user_id"`
	AnimeID         string    `json:"anime_id"`
	EpisodesWatched string    `json:"episodes_watched"`
	Status          string    `json:"status"`
	Score           float64   `json:"score"`
	StartedAt       string    `json:"started_at"`
	CompletedAt     string    `json:"completed_at"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type CreateWatchlistRequest struct {
	UserID          string  `json:"user_id"`
	AnimeID         string  `json:"anime_id"`
	EpisodesWatched string  `json:"episodes_watched"`
	Status          string  `json:"status"`
	Score           float64 `json:"score"`
	StartedAt       string  `json:"started_at"`
}

type UpdateWatchlistRequest struct {
	EpisodesWatched string    `json:"episodes_watched"`
	Status          string    `json:"status"`
	Score           float64   `json:"score"`
	CompletedAt     string    `json:"completed_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

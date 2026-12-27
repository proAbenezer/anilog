package watchlistItems

import (
	"time"
)

type WatchlistItems struct {
	ID          string    `json:"id"`
	AnimeID     string    `json:"anime_id"`
	WatchlistID string    `json:"watchlist_id"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type CreateWatchlisItemstRequest struct {
	AnimeID     string `json:"anime_id"`
	WatchlistID string `json:"watchlist_id"`
}

type AddToWatchlistRequest struct {
	AnimeID     string `json:"anime_id"`
	WatchlistID string `json:"watchlist_id"`
}

type DeleteAnimeRequest struct {
	AnimeID string `json:"watchlist_id"`
}

package anime

import (
	"time"
)

type Anime struct {
	ID            string    `json:"id"`
	MALID         int       `json:"mal_id"`
	Title         string    `json:"title"`
	JapaneseTitle string    `json:"japanese_title"`
	Synopsis      string    `json:"synopsis"`
	Status        string    `json:"status"`
	Score         float64   `json:"score"`
	Genres        []string  `json:"genres"`
	ImgageURL     string    `json:"image_url"`
	Release       string    `json:"release"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}
type GetAnimeRequest struct {
	ID            string    `json:"id"`
	MALID         int       `json:"mal_id"`
	Title         string    `json:"title"`
	JapaneseTitle string    `json:"japanese_title"`
	Synopsis      string    `json:"synopsis"`
	Status        string    `json:"status"`
	Score         float64   `json:"score"`
	Genres        []string  `json:"genres"`
	ImgageURL     string    `json:"image_url"`
	Release       string    `json:"release"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type CreateAnimeRequest struct {
	MALID         int      `json:"mal_id"`
	Title         string   `json:"title"`
	JapaneseTitle string   `json:"japanese_title"`
	Synopsis      string   `json:"synopsis"`
	Status        string   `json:"status"`
	Score         float64  `json:"score"`
	Genres        []string `json:"genres"`
	ImgageURL     string   `json:"image_url"`
	Release       string   `json:"release"`
}

type UpdateAnimeRequest struct {
	Title         string   `json:"title"`
	JapaneseTitle string   `json:"japanese_title"`
	Synopsis      string   `json:"synopsis"`
	Status        string   `json:"status"`
	Score         float64  `json:"score"`
	Genres        []string `json:"genres"`
	ImgageURL     string   `json:"image_url"`
	Release       string   `json:"release"`
}

package watchlist

import (
	"context"
	"database/sql"
	"time"

	"github.com/proAbenezer/anilog/internals/anime"
)

type PostgresRepository struct {
	db *sql.DB
}

func NewPostgressRepository(db *sql.DB) *PostgresRepository {
	return &PostgresRepository{db: db}
}
func (r *PostgresRepository) ByID(
	ctx context.Context,
	id string,
) (Watchlist, error) {

	query := `SELECT
	id,
	user_id,
	anime_id
	EpisodesWatched,
	status,
	score,
	started_at,
	completed_at,
	created_at,
	updated_at
	FROM watchlist
	WHERE id = $1
	ORDER BY SCORE DESC
	LIMIT 20
	`
	var w Watchlist
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&w.ID,
		&w.UserID,
		&w.AnimeID,
		&w.EpisodesWatched,
		&w.Status,
		&w.Score,
		&w.StartedAt,
		&w.CompletedAt,
		&w.CreatedAt,
		&w.UpdatedAt,
	)
	if err != nil {
		return Watchlist{}, err
	}

	return w, nil
}

func (r *PostgresRepository) Create(
	ctx context.Context,
	w Watchlist,
) error {
	query := `INSERT INTO watchlist (
		id,
		user_id,
		anime_id,
		episodes_watched,
		status,
		score,
		started_at,
		completed_at,
		created_at,
		updated_at
	)
	VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10);
	`

	//fmt.Printf("ID: %s, UserId: %s, Anime: %s", w.ID, w.UserID, w.AnimeID)
	_, err := r.db.ExecContext(
		ctx,
		query,
		w.ID,
		w.UserID,
		w.AnimeID,
		w.EpisodesWatched,
		w.Status,
		w.Score,
		w.StartedAt,
		w.CompletedAt,
		w.CreatedAt,
		w.UpdatedAt,
	)
	if err != nil {
		return err
	}
	return nil
}

func (r *PostgresRepository) Delete(
	ctx context.Context,
	id string,
) error {
	query := `DELETE FROM watchlist WHERE id = $1`

	_, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}
	return nil
}

func (r *PostgresRepository) Update(
	ctx context.Context,
	id string,
	payload UpdateWatchlistRequest,
) error {

	query := `UPDATE watchlist SET
	episodes_count = $1
	status = $2,
	score = $3,
	completed_at = $4
	updated_at = $5
	WHERE id = $6
	`

	_, err := r.db.ExecContext(ctx, query,
		payload.EpisodesWatched,
		payload.Status,
		payload.Score,
		payload.CompletedAt,
		time.Now().UTC(),
		id,
	)
	if err != nil {
		return err
	}
	return nil
}

func (r *PostgresRepository) GetAnime(
	ctx context.Context,
	id string,
) (anime.Anime, error) {
	query := `SELECT
	a.id,
	a.mal_id,
	a.title,
	a.Japanese_title,
	a.synopsis,
	a.status,
	a.score,
	a.genres,
	a.image_url,
	a.release,
	a.created_at,
	a.updated_at
	FROM watchlist w
	JOIN anime a on a.id = w.anime_id
	WHERE id = $1
	ORDER BY SCORE DESC
	LIMIT 20
	`

	var a anime.Anime
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		a.ID,
		a.MALID,
		a.Title,
		a.JapaneseTitle,
		a.Synopsis,
		a.Status,
		a.Score,
		a.Genres,
		a.ImgageURL,
		a.Release,
		a.CreatedAt,
		a.UpdatedAt,
	)
	if err != nil {
		return anime.Anime{}, err
	}

	return a, nil
}

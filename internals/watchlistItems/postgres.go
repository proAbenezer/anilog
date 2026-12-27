package watchlistItems

import (
	"context"
	"database/sql"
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
) (WatchlistItems, error) {

	query := `SELECT
	id,
	anime_id,
	watchlist_id,
	created_at,
	updated_at
	FROM watchlist
	WHERE id = $1
	ORDER BY SCORE DESC
	LIMIT 20
	`
	var w WatchlistItems
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&w.ID,
		&w.AnimeID,
		&w.WatchlistID,
		&w.CreatedAt,
		&w.UpdatedAt,
	)
	if err != nil {
		return WatchlistItems{}, err
	}

	return w, nil
}

func (r *PostgresRepository) Create(
	ctx context.Context,
	w WatchlistItems,
) error {
	query := `INSERT INTO watchlistItem(
		id,
		anime_id,
		watchlist_id,
		created_at,
		updated_at
	)
	VALUES ($1, $2, $3, $4, $5);
	`

	_, err := r.db.ExecContext(
		ctx,
		query,
		w.ID,
		w.AnimeID,
		w.WatchlistID,
		w.CreatedAt,
		w.UpdatedAt,
	)
	if err != nil {
		return err
	}
	return nil
}
func (r *PostgresRepository) AddAnime(
	ctx context.Context,
	w WatchlistItems,
) error {
	query := `INSERT INTO watchlist_item(
		id,
		anime_id,
		watchlist_id,
		created_at,
		updated_at
	)
	VALUES ($1, $2, $3, $4, $5);
	`
	_, err := r.db.ExecContext(
		ctx,
		query,
		w.ID,
		w.AnimeID,
		w.WatchlistID,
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
	watchlistID string,
) error {
	query := `DELETE FROM watchlist_item WHERE id = $1 `
	_, err := r.db.ExecContext(ctx, query, watchlistID)
	if err != nil {
		return err
	}
	return nil
}

func (r *PostgresRepository) DeleteAnime(
	ctx context.Context,
	animeID string,
	watchlistID string,
) error {
	query := `DELETE FROM watchlist_item anime_id = $1 AND watchlist_id = $2`
	_, err := r.db.ExecContext(ctx, query, animeID, watchlistID)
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
	id,
	mal_id,
	title,
	Japanese_title,
	synopsis,
	status,
	score,
	genres,
	images_url,
	release,
	created_at,
	updated_at
	FROM anime
	WHERE id = $1
	ORDER BY SCORE DESC
	LIMIT 20
	`

	var a anime.Anime
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&a.ID,
		&a.MALID,
		&a.Title,
		&a.JapaneseTitle,
		&a.Synopsis,
		&a.Status,
		&a.Score,
		&a.Genres,
		&a.ImagesURL,
		&a.Release,
		&a.CreatedAt,
		&a.UpdatedAt,
	)
	if err != nil {
		return anime.Anime{}, err
	}

	return a, nil
}

func (r *PostgresRepository) GetAnimes(
	ctx context.Context,
	id string,
) ([]anime.Anime, error) {
	query := `
	SELECT
	mal_id,
	title,
	japanese_title,
	episodes,
	status,
	score,
	genres,
	images_url,
	release,
	created_at,
	updated_at
	FROM anime
	JOIN watchlist_items wi ON
	wi.anime_id == a.id
	`
	var animes []anime.Anime
	rows, err := r.db.QueryContext(ctx, query, id)
	if err != nil {
		return []anime.Anime{}, err
	}
	defer rows.Close()
	for rows.Next() {
		var a anime.Anime
		err := rows.Scan(
			&a.ID,
			&a.MALID,
			&a.Title,
			&a.JapaneseTitle,
			&a.Synopsis,
			&a.Status,
			&a.Score,
			&a.Genres,
			&a.ImagesURL,
			&a.Release,
			&a.CreatedAt,
			&a.UpdatedAt,
		)

		if err != nil {
			return []anime.Anime{}, err
		}

		animes = append(animes, a)
	}

	if err := rows.Err(); err != nil {
		return []anime.Anime{}, err
	}

	return animes, nil
}

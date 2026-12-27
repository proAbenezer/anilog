package watchlist

import (
	"context"
	"database/sql"
	"github.com/proAbenezer/anilog/internals/anime"
	"time"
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
	name,
	created_at,
	updated_at
	FROM watchlist
	WHERE id = $1
	`
	var w Watchlist
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&w.ID,
		&w.UserID,
		&w.Name,
		&w.CreatedAt,
		&w.UpdatedAt,
	)
	if err != nil {
		return Watchlist{}, err
	}

	return w, nil
}

func (r *PostgresRepository) GetAllWatchlist(
	ctx context.Context,
) ([]Watchlist, error) {
	query := `
	SELECT
	id,
	user_id,
	name,
	created_at,
	updated_at
	FROM watchlist
	ORDER BY created_at DESC
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return []Watchlist{}, err
	}

	defer rows.Close()
	var watchlists []Watchlist
	for rows.Next() {
		var w Watchlist
		err := rows.Scan(
			&w.ID,
			&w.UserID,
			&w.Name,
			&w.CreatedAt,
			&w.UpdatedAt,
		)

		if err != nil {
			return []Watchlist{}, err
		}
		watchlists = append(watchlists, w)
	}

	if err := rows.Err(); err != nil {
		return []Watchlist{}, err
	}
	return watchlists, nil
}
func (r *PostgresRepository) GetAllAnimes(
	ctx context.Context,
	id string,
) ([]anime.Anime, error) {
	animes, err := r.GetAllAnimes(ctx, id)
	if err != nil {
		return []anime.Anime{}, err
	}
	return animes, nil
}
func (r *PostgresRepository) Create(
	ctx context.Context,
	w Watchlist,
) error {
	query := `INSERT INTO watchlist (
		id,
		user_id,
		name,
		created_at,
		updated_at
	)
	VALUES ($1, $2, $3, $4, $5);
	`

	_, err := r.db.ExecContext(
		ctx,
		query,
		w.ID,
		w.UserID,
		w.Name,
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
	user_id = $1
	name = $2,
	updated_at = $3
	WHERE id = $4
	`

	_, err := r.db.ExecContext(ctx, query,
		payload.UserID,
		payload.Name,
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
	query := `SELECT a.*
	FROM anime a
	JOIN watchlist_items wi
	ON a.id = wi.anime_id
	WHERE wi.watchlist_id = $1;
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

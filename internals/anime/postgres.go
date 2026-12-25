package anime

import (
	"context"
	"database/sql"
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
) (GetAnimeRequest, error) {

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

	var a GetAnimeRequest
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
		return GetAnimeRequest{}, err
	}

	return a, nil
}
func (r *PostgresRepository) ByTitle(
	ctx context.Context,
	title string,
) (GetAnimeRequest, error) {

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
	WHERE title ILIKE '%' || $1 || '%'
	ORDER BY SCORE DESC
	LIMIT 20
	`

	var a GetAnimeRequest
	err := r.db.QueryRowContext(ctx, query, title).Scan(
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
		return GetAnimeRequest{}, err
	}

	return a, nil
}

func (r *PostgresRepository) Create(
	ctx context.Context,
	a Anime,
) error {
	query := `INSERT INTO
	anime(
		id,
		mal_id,
		title,
		japanese_title,
		episodes,
		synopsis,
		status,
		score,
		genres,
		images_url,
		release,
		created_at,
		updated_at
	    )
		VALUES($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
		`

	_, err := r.db.ExecContext(
		ctx,
		query,
		a.ID,
		a.MALID,
		a.Title,
		a.JapaneseTitle,
		a.Episodes,
		a.Synopsis,
		a.Status,
		a.Score,
		a.Genres,
		a.ImagesURL,
		a.Release,
		a.CreatedAt,
		a.UpdatedAt,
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
	query := `DELETE FROM anime WHERE id = $1`

	_, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}
	return nil
}

func (r *PostgresRepository) Update(
	ctx context.Context,
	id string,
	payload UpdateAnimeRequest,
) error {
	query := `UPDATE anime SET
	title = $1,
	Japanese_title = $2,
	synopsis = $3,
	status = $4,
	score = $5,
	genres = $6,
	images_url = $7,
	release = $8,
	updated_at = $9
	WHERE id = $10
	`

	_, err := r.db.ExecContext(ctx, query,
		payload.Title,
		payload.JapaneseTitle,
		payload.Synopsis,
		payload.Status,
		payload.Score,
		payload.Genres,
		payload.ImagesURL,
		payload.Release,
		time.Now().UTC(),
		id,
	)
	if err != nil {
		return err
	}
	return nil
}

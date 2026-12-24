package user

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

func (r *PostgresRepository) ByUsername(
	ctx context.Context,
	username string,
) (User, error) {

	query := `
	SELECT id, name, username, email
	FROM users
	WHERE username = $1
	`
	var u User
	err := r.db.QueryRowContext(ctx, query, username).Scan(
		&u.ID,
		&u.Name,
		&u.Username,
		&u.Email,
	)
	if err != nil {
		return User{}, err
	}

	return u, nil
}

func (r *PostgresRepository) Create(ctx context.Context, u User) error {
	query := `INSERT INTO
	users(id, name, username, email, password, created_at, updated_at)
	VALUES($1, $2, $3, $4, $5, $6, $7)`

	_, err := r.db.ExecContext(
		ctx,
		query,
		u.ID,
		u.Name,
		u.Username,
		u.Email,
		u.Password,
		u.CreatedAt,
		u.UpdatedAt,
	)
	if err != nil {
		return err
	}
	return nil
}

func (r *PostgresRepository) Delete(
	ctx context.Context,
	username string,
) error {
	query := `DELETE FROM users WHERE username = $1`

	_, err := r.db.ExecContext(ctx, query, username)
	if err != nil {
		return err
	}
	return nil
}

func (r *PostgresRepository) Update(
	ctx context.Context,
	id string,
	payload UpdateRequest,
) error {
	query := `UPDATE users SET
	name = $1,
	username = $2,
	email = $3,
	password = $4,
	updated_at = $5
	WHERE id = $6
	`

	_, err := r.db.ExecContext(ctx, query,
		payload.Name,
		payload.Username,
		payload.Email,
		payload.Password,
		time.Now().UTC(),
		id,
	)
	if err != nil {
		return err
	}

	return nil
}

func (r *PostgresRepository) UsernameExists(ctx context.Context, username string) (bool, error) {
	query := `
	SELECT EXISTS (
		SELECT 1
		FROM users
		WHERE username = $1
	);	`

	var exists bool

	err := r.db.QueryRowContext(ctx, query, username).Scan(&exists)
	if err != nil {
		return false, err
	}

	return exists, nil
}

func (r *PostgresRepository) EmailExists(ctx context.Context, email string) (bool, error) {
	query := `
	SELECT EXISTS (
		SELECT 1
		FROM users
		WHERE email = $1
	);	`

	var exists bool

	err := r.db.QueryRowContext(ctx, query, email).Scan(&exists)
	if err != nil {
		return false, err
	}

	return exists, nil
}

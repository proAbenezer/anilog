package user

import (
	"context"
	"database/sql"
	"time"
)
type PostgresRepository struct{
	db *sql.DB
}
func NewPostgressRepository(db *sql.DB) *PostgresRepository{
	return &PostgresRepository{db: db}
}

func (r *PostgresRepository) Create(ctx context.Context, u User) error{
	query := `INSERT INTO 
	users(id, name, username, email, password, created_at) 
	VALUES($1, $2, $3, $4, $5, $6 )`
	_, err := 
	r.db.ExecContext(
		ctx, 
		query, 
		u.ID,
		u.Name, 
		u.Username, 
		u.Email, 
		u.Password,
		time.Now().UTC(),
	)
	if err != nil{
		return err
	}
	return nil
}


func (r *PostgresRepository) ByID(ctx context.Context, id string) (User, error){
	query := `
	SELECT id, name, username, email 
	FROM user 
	WHERE $1 == id
	`
	var u User 
	err := r.db.QueryRowContext(ctx, query, id).Scan(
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

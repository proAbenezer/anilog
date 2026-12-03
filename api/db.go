package main

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	_"github.com/jackc/pgx/v5/stdlib"

)


func openDB(conn string) (*sql.DB, error){
	db, err := sql.Open("pgx", conn)
	if err !=  nil{
		return nil, fmt.Errorf("opening database: %w \n", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(),time.Second * 5)
	defer cancel()

	if err := db.PingContext(ctx); err != nil{
		return nil, fmt.Errorf("connecting to database: %w \n", err)
	}
	return db, nil 
}

package main

import (
	"database/sql"
	"log"
	"net/http"
	"time"
)

type Application struct {
	DB *sql.DB
}

func main() {
	conn := "postgres://proabeni:proabeni@localhost:5432/anilog?sslmode=disable"
	db, err := openDB(conn)
	if err != nil {
		log.Fatal("Failed Conntecting to Database: \n", err.Error())
	}
	defer db.Close()

	app := Application{
		DB: db,
	}

	srv := &http.Server{
		Addr:        ":8080",
		Handler:     app.routes(),
		ReadTimeout: time.Second * 5,
	}

	log.Print("Server running on port ", srv.Addr)
	err = srv.ListenAndServe()
	if err != nil {
		log.Fatal("Server failed: ", err)
	}
}

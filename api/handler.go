package main

import (
	"net/http"
	"github.com/proAbenezer/anilog/internals/user"
)

func (app *Application) routes() http.Handler {
	mux := http.NewServeMux()
	userRepo := user.NewPostgressRepository(app.DB)
	userSvc := user.NewSerivce(userRepo)
	userHandler := user.NewHandler(userSvc)


	userHandler.Register(mux)

	return mux
}

package main

import (
	"net/http"

	"github.com/proAbenezer/anilog/internals/anime"
	"github.com/proAbenezer/anilog/internals/user"
	"github.com/proAbenezer/anilog/internals/watchlist"
	"github.com/proAbenezer/anilog/internals/watchlistItems"
)

func (app *Application) routes() http.Handler {
	mux := http.NewServeMux()

	//User
	userRepo := user.NewPostgressRepository(app.DB)
	userSvc := user.NewSerivce(userRepo)
	userHandler := user.NewHandler(userSvc)
	userHandler.Register(mux)

	//Anime
	animeRepo := anime.NewPostgressRepository(app.DB)
	animeSVC := anime.NewSerivce(animeRepo)
	animeHandler := anime.NewHandler(animeSVC)

	animeHandler.Register(mux)

	//Watchlist
	watchlistRepo := watchlist.NewPostgressRepository(app.DB)
	watchlistSvc := watchlist.NewSerivce(watchlistRepo)
	watchlistHandler := watchlist.NewHandler(watchlistSvc)

	watchlistHandler.Register(mux)

	//wathclistItems
	wathclistItemsRepo := watchlistItems.NewPostgressRepository(app.DB)
	watchlistItemsSvc := watchlistItems.NewSerivce(wathclistItemsRepo)
	wathclistItemsHandler := watchlistItems.NewHandler(watchlistItemsSvc)

	wathclistItemsHandler.Register(mux)

	return mux
}

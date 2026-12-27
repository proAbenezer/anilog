package watchlistItems

import (
	"encoding/json"
	"fmt"
	httpx "github.com/proAbenezer/anilog/internals/platform"
	"net/http"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /watchlistItems/{id}", h.GetWatchlistItemsByID)
	mux.HandleFunc("DELETE /watchlistItems/{id}", h.DeleteWatchlistItems)
	mux.HandleFunc("POST /watchlistItems/", h.CreateWatchlistItems)

	mux.HandleFunc("GET /watchlist/{id}/anime", h.GetWatchlistAnimes)
	mux.HandleFunc("DELETE /watchlist/{id}/anime", h.RemoveAnimeFromWatchlist)
	mux.HandleFunc("POST /watchlist/anime", h.AddToWatchlist)

}

func (h *Handler) GetWatchlistItemsByID(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "id required", http.StatusBadRequest)
		return
	}
	watchlistItems, err := h.svc.ByID(ctx, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	httpx.JSON(w, http.StatusOK, watchlistItems)
}

func (h *Handler) GetWatchlistAnimes(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id := r.PathValue("id")

	if id == "" {
		http.Error(w, "id required", http.StatusBadRequest)
		return
	}

	animes, err := h.svc.GetWatchlistAnimes(ctx, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	httpx.JSON(w, http.StatusOK, animes)
}

func (h *Handler) CreateWatchlistItems(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var req CreateWatchlisItemstRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, fmt.Sprintln("Invalid JSON: ", err.Error()), http.StatusBadRequest)
		return
	}
	watchlistItems, err := h.svc.Create(ctx, req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	httpx.JSON(w, http.StatusCreated, watchlistItems)
}

func (h *Handler) AddToWatchlist(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var req []AddToWatchlistRequest
	err := json.NewDecoder(r.Body).Decode(&req)

	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
	}
	animes, err := h.svc.AddToWatchList(ctx, req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	httpx.JSON(w, http.StatusOK, animes)
}
func (h *Handler) DeleteWatchlistItems(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id := r.PathValue("id")

	err := h.svc.Delete(ctx, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	httpx.JSON(w, http.StatusCreated,
		fmt.Sprintf("Anime: %s was deleted", id),
	)
}

func (h *Handler) RemoveAnimeFromWatchlist(
	w http.ResponseWriter,
	r *http.Request,
) {
	ctx := r.Context()
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "id required", http.StatusBadRequest)
		return
	}
	var req []DeleteAnimeRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	deletedAnimeList, err := h.svc.RemoveAnimeFromWatchlist(ctx, req, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	httpx.JSON(w, http.StatusCreated,
		fmt.Sprintf("Watchlist with id: %s animes was deleted", deletedAnimeList),
	)
}

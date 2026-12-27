package watchlist

import (
	"encoding/json"
	"fmt"
	"net/http"

	httpx "github.com/proAbenezer/anilog/internals/platform"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /watchlist/", h.GetAllWatchlsits)
	mux.HandleFunc("GET /watchlist/{id}", h.GetWatchlistByID)
	mux.HandleFunc("DELETE /watchlist/{id}", h.DeleteWatchlist)
	mux.HandleFunc("PATCH /watchlist/{id}", h.UpdateWatchlist)
	mux.HandleFunc("POST /watchlist/", h.CreateWatchlist)

}

func (h *Handler) GetAllWatchlsits(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	wathclists, err := h.svc.GetAllWatchlist(ctx)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	httpx.JSON(w, http.StatusOK, wathclists)
}
func (h *Handler) GetWatchlistByID(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "id required", http.StatusBadRequest)
		return
	}

	wathclist, err := h.svc.ByID(ctx, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	httpx.JSON(w, http.StatusOK, wathclist)
}

func (h *Handler) CreateWatchlist(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var req CreateWatchlistRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, fmt.Sprintln("Invalid JSON: ", err.Error()), http.StatusBadRequest)
		return
	}
	watchlist, err := h.svc.Create(ctx, req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	httpx.JSON(w, http.StatusCreated, watchlist)
}

func (h *Handler) DeleteWatchlist(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id := r.PathValue("id")

	title, err := h.svc.Delete(ctx, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	httpx.JSON(w, http.StatusCreated,
		fmt.Sprintf("Anime: %s was deleted", title),
	)
}

func (h *Handler) UpdateWatchlist(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id := r.PathValue("id")
	var req UpdateWatchlistRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, fmt.Sprintln("Invalid JSON: ", err.Error()), http.StatusBadRequest)
		return
	}
	watchlist, err := h.svc.Update(ctx, id, req)

	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	httpx.JSON(w, http.StatusCreated, watchlist)
}

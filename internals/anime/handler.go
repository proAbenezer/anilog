package anime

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
	mux.HandleFunc("GET /anime", h.GetAnimeByTitle)
	mux.HandleFunc("GET /anime/{id}", h.GetAnimeByID)
	mux.HandleFunc("DELETE /anime/{id}", h.DeleteAnime)
	mux.HandleFunc("PATCH /anime/{id}", h.UpdateAnime)
	mux.HandleFunc("POST /anime/", h.CreateAnime)
}

func (h *Handler) GetAnimeByID(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "id required", http.StatusBadRequest)
		return
	}

	anime, err := h.svc.ByID(ctx, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	httpx.JSON(w, http.StatusOK, anime)
}
func (h *Handler) GetAnimeByTitle(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	title := r.URL.Query().Get("title")
	if title == "" {
		http.Error(w, "title required", http.StatusBadRequest)
		return
	}

	anime, err := h.svc.ByTitle(ctx, title)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	httpx.JSON(w, http.StatusOK, anime)
}

func (h *Handler) CreateAnime(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var req CreateAnimeRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, fmt.Sprintln("Invalid JSON: ", err.Error()), http.StatusBadRequest)
		return
	}
	anime, err := h.svc.Create(ctx, req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	httpx.JSON(w, http.StatusCreated, anime)
}

func (h *Handler) DeleteAnime(w http.ResponseWriter, r *http.Request) {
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

func (h *Handler) UpdateAnime(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var req UpdateAnimeRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, fmt.Sprintln("Invalid JSON: ", err.Error()), http.StatusBadRequest)
		return
	}
	anime, err := h.svc.Update(ctx, req)

	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	httpx.JSON(w, http.StatusCreated, anime)
}

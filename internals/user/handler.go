package user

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
	mux.HandleFunc("GET /user/{username}", h.GetUser)
	mux.HandleFunc("DELETE /user/{username}", h.DeleteUser)
	mux.HandleFunc("PATCH /user/{username}", h.UpdateUser)
	mux.HandleFunc("POST /user/", h.CreateUser)
}

func (h *Handler) GetUser(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	username := r.PathValue("username")
	user, err := h.svc.Get(ctx, username)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
	}
	httpx.JSON(w, http.StatusOK, user)
}

func (h *Handler) CreateUser(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var req CreateNewUserRquest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, fmt.Sprintln("Invalid JSON: ", err.Error()), http.StatusBadRequest)
		return
	}
	user, err := h.svc.Create(ctx, req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	httpx.JSON(w, http.StatusCreated, user)
}

func (h *Handler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	username := r.PathValue("username")

	user, err := h.svc.Delete(ctx, username)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	httpx.JSON(w, http.StatusCreated,
		fmt.Sprintf("User: %s(username: %s) was deleted", user.Name, user.Username),
	)
}

func (h *Handler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var req UpdateRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, fmt.Sprintln("Invalid JSON: ", err.Error()), http.StatusBadRequest)
		return
	}
	user, err := h.svc.Update(ctx, req)

	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	httpx.JSON(w, http.StatusCreated, user)
}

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

func NewHandler(svc *Service) *Handler{
	return &Handler{svc: svc}
}

func (h *Handler)Register(mux *http.ServeMux){
	mux.HandleFunc("GET /api/v1/user/{id}", h.GetUser)
	mux.HandleFunc("POST /api/v1/user/", h.CreateUser)


}
func (h *Handler) GetUser(w http.ResponseWriter, r *http.Request){
	ctx := r.Context()
	id := r.PathValue("id")
	user, err := h.svc.Get(ctx, id)
	if err != nil{
		http.Error(w, err.Error(), http.StatusNotFound)
	}
	httpx.JSON(w, http.StatusOK, user)
}
func (h *Handler) CreateUser(w http.ResponseWriter, r *http.Request){
	ctx := r.Context()
	var req CreateNewUserRquest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil{
		http.Error(w, fmt.Sprintln("Invalid JSON: %w", err.Error()), http.StatusBadRequest)
		return
	}
	user, err := h.svc.Create(ctx, req)
	if err != nil{
		http.Error(w, err.Error(), http.StatusBadRequest)
		return 
	}
	httpx.JSON(w, http.StatusCreated, user)
}

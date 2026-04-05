package handler

import (
	"net/http"

	"room-booking/internal/model"
)

func (h *Handler) DummyLogin(w http.ResponseWriter, r *http.Request) {
	var req model.DummyLoginRequest
	if err := decodeJSON(r, &req); err != nil {
		respondError(w, err)
		return
	}

	token, err := h.Auth.DummyLogin(req.Role)
	if err != nil {
		respondError(w, err)
		return
	}

	respondJSON(w, 200, map[string]string{"token": token})
}

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var req model.RegisterRequest
	if err := decodeJSON(r, &req); err != nil {
		respondError(w, err)
		return
	}

	if req.Email == "" || req.Password == "" {
		respondError(w, model.ErrInvalidRequest("email and password are required"))
		return
	}
	if req.Role != "admin" && req.Role != "user" {
		respondError(w, model.ErrInvalidRequest("role must be 'admin' or 'user'"))
		return
	}

	user, err := h.UserSvc.Register(r.Context(), req.Email, req.Password, req.Role)
	if err != nil {
		respondError(w, err)
		return
	}

	respondJSON(w, 201, map[string]interface{}{"user": user})
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req model.LoginRequest
	if err := decodeJSON(r, &req); err != nil {
		respondError(w, err)
		return
	}

	if req.Email == "" || req.Password == "" {
		respondError(w, model.ErrUnauthorized("email and password are required"))
		return
	}

	token, err := h.UserSvc.Login(r.Context(), req.Email, req.Password)
	if err != nil {
		respondError(w, err)
		return
	}

	respondJSON(w, 200, map[string]string{"token": token})
}

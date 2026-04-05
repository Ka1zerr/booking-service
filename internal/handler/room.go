package handler

import (
	"net/http"

	"room-booking/internal/model"
)

func (h *Handler) CreateRoom(w http.ResponseWriter, r *http.Request) {
	var req model.CreateRoomRequest
	if err := decodeJSON(r, &req); err != nil {
		respondError(w, err)
		return
	}

	room, err := h.Room.Create(r.Context(), req)
	if err != nil {
		respondError(w, err)
		return
	}

	respondJSON(w, 201, map[string]interface{}{"room": room})
}

func (h *Handler) ListRooms(w http.ResponseWriter, r *http.Request) {
	rooms, err := h.Room.List(r.Context())
	if err != nil {
		respondError(w, err)
		return
	}

	respondJSON(w, 200, map[string]interface{}{"rooms": rooms})
}

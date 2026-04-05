package handler

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"room-booking/internal/model"
)

func (h *Handler) CreateSchedule(w http.ResponseWriter, r *http.Request) {
	roomIDStr := chi.URLParam(r, "roomId")
	roomID, err := uuid.Parse(roomIDStr)
	if err != nil {
		respondError(w, model.ErrInvalidRequest("invalid roomId"))
		return
	}

	var req model.CreateScheduleRequest
	if err := decodeJSON(r, &req); err != nil {
		respondError(w, err)
		return
	}

	schedule, err := h.Schedule.Create(r.Context(), roomID, req)
	if err != nil {
		respondError(w, err)
		return
	}

	respondJSON(w, 201, map[string]interface{}{"schedule": schedule})
}

func (h *Handler) ListAvailableSlots(w http.ResponseWriter, r *http.Request) {
	roomIDStr := chi.URLParam(r, "roomId")
	roomID, err := uuid.Parse(roomIDStr)
	if err != nil {
		respondError(w, model.ErrInvalidRequest("invalid roomId"))
		return
	}

	dateStr := r.URL.Query().Get("date")
	if dateStr == "" {
		respondError(w, model.ErrInvalidRequest("date parameter is required"))
		return
	}

	date, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		respondError(w, model.ErrInvalidRequest("date must be in YYYY-MM-DD format"))
		return
	}

	slots, err := h.Slot.ListAvailable(r.Context(), roomID, date)
	if err != nil {
		respondError(w, err)
		return
	}

	respondJSON(w, 200, map[string]interface{}{"slots": slots})
}

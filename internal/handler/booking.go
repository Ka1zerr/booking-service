package handler

import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"room-booking/internal/middleware"
	"room-booking/internal/model"
)

func (h *Handler) CreateBooking(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserIDFromCtx(r.Context())
	role := middleware.RoleFromCtx(r.Context())

	var req model.CreateBookingRequest
	if err := decodeJSON(r, &req); err != nil {
		respondError(w, err)
		return
	}

	booking, err := h.Booking.Create(r.Context(), userID, role, req)
	if err != nil {
		respondError(w, err)
		return
	}

	respondJSON(w, 201, map[string]interface{}{"booking": booking})
}

func (h *Handler) CancelBooking(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserIDFromCtx(r.Context())
	role := middleware.RoleFromCtx(r.Context())

	bookingIDStr := chi.URLParam(r, "bookingId")
	bookingID, err := uuid.Parse(bookingIDStr)
	if err != nil {
		respondError(w, model.ErrInvalidRequest("invalid bookingId"))
		return
	}

	booking, err := h.Booking.Cancel(r.Context(), bookingID, userID, role)
	if err != nil {
		respondError(w, err)
		return
	}

	respondJSON(w, 200, map[string]interface{}{"booking": booking})
}

func (h *Handler) ListBookings(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	pageSize, _ := strconv.Atoi(r.URL.Query().Get("pageSize"))

	bookings, pagination, err := h.Booking.ListAll(r.Context(), page, pageSize)
	if err != nil {
		respondError(w, err)
		return
	}

	respondJSON(w, 200, map[string]interface{}{
		"bookings":   bookings,
		"pagination": pagination,
	})
}

func (h *Handler) ListMyBookings(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserIDFromCtx(r.Context())

	bookings, err := h.Booking.ListMy(r.Context(), userID)
	if err != nil {
		respondError(w, err)
		return
	}

	respondJSON(w, 200, map[string]interface{}{"bookings": bookings})
}

package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"

	"room-booking/internal/middleware"
	"room-booking/internal/service"
)

type Handler struct {
	Auth     *service.AuthService
	Room     *service.RoomService
	Schedule *service.ScheduleService
	Slot     *service.SlotService
	Booking  *service.BookingService
	UserSvc  *service.UserService
	Secret   string
}

func NewHandler(
	auth *service.AuthService,
	room *service.RoomService,
	schedule *service.ScheduleService,
	slot *service.SlotService,
	booking *service.BookingService,
	userSvc *service.UserService,
	secret string,
) *Handler {
	return &Handler{
		Auth:     auth,
		Room:     room,
		Schedule: schedule,
		Slot:     slot,
		Booking:  booking,
		UserSvc:  userSvc,
		Secret:   secret,
	}
}

func (h *Handler) Router() http.Handler {
	r := chi.NewRouter()
	r.Use(chimw.Logger)
	r.Use(chimw.Recoverer)
	r.Use(chimw.RealIP)

	// Health check
	r.Get("/_info", func(w http.ResponseWriter, r *http.Request) {
		respondJSON(w, 200, map[string]string{"status": "ok"})
	})

	// Catch-all root for CI health check
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		respondJSON(w, 200, map[string]string{"status": "ok"})
	})

	// Auth (no JWT required)
	r.Post("/dummyLogin", h.DummyLogin)
	r.Post("/register", h.Register)
	r.Post("/login", h.Login)

	// Protected routes
	r.Group(func(r chi.Router) {
		r.Use(middleware.JWTAuth(h.Secret))

		// Rooms
		r.Get("/rooms/list", h.ListRooms)
		r.With(middleware.RequireRole("admin")).Post("/rooms/create", h.CreateRoom)

		// Schedules
		r.With(middleware.RequireRole("admin")).Post("/rooms/{roomId}/schedule/create", h.CreateSchedule)

		// Slots
		r.Get("/rooms/{roomId}/slots/list", h.ListAvailableSlots)

		// Bookings
		r.With(middleware.RequireRole("user")).Post("/bookings/create", h.CreateBooking)
		r.With(middleware.RequireRole("admin")).Get("/bookings/list", h.ListBookings)
		r.With(middleware.RequireRole("user")).Get("/bookings/my", h.ListMyBookings)
		r.With(middleware.RequireRole("user")).Post("/bookings/{bookingId}/cancel", h.CancelBooking)
	})

	return r
}

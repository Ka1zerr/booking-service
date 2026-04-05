package service

import (
	"context"
	"log"
	"time"

	"github.com/google/uuid"

	"room-booking/internal/model"
	"room-booking/internal/repository"
)

type BookingService struct {
	DB          *repository.DB
	Conference  *ConferenceService
}

func NewBookingService(db *repository.DB, conf *ConferenceService) *BookingService {
	return &BookingService{DB: db, Conference: conf}
}

func (s *BookingService) Create(ctx context.Context, userID uuid.UUID, role string, req model.CreateBookingRequest) (*model.Booking, error) {
	if role != "user" {
		return nil, model.ErrForbidden("booking is available only for role 'user'")
	}

	slotID, err := uuid.Parse(req.SlotID)
	if err != nil {
		return nil, model.ErrInvalidRequest("invalid slotId format")
	}

	// Check slot exists
	slot, err := s.DB.GetSlotByID(ctx, slotID)
	if err != nil {
		return nil, err
	}
	if slot == nil {
		return nil, model.ErrNotFound(model.CodeSlotNotFound, "slot not found")
	}

	// Check slot is not in the past
	if slot.Start.Before(time.Now().UTC()) {
		return nil, model.ErrInvalidRequest("cannot book a slot in the past")
	}

	// Check slot is not already booked
	existing, err := s.DB.GetActiveBookingBySlotID(ctx, slotID)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, model.ErrConflict(model.CodeSlotBooked, "slot is already booked")
	}

	// Handle conference link
	var conferenceLink *string
	if req.CreateConferenceLink {
		link, err := s.Conference.CreateLink(ctx)
		if err != nil {
			log.Printf("WARN: conference link creation failed: %v (booking will proceed without link)", err)
		} else {
			conferenceLink = &link
		}
	}

	booking, err := s.DB.CreateBooking(ctx, slotID, userID, conferenceLink)
	if err != nil {
		return nil, err
	}

	return booking, nil
}

func (s *BookingService) Cancel(ctx context.Context, bookingID, userID uuid.UUID, role string) (*model.Booking, error) {
	if role != "user" {
		return nil, model.ErrForbidden("cancel is available only for role 'user'")
	}

	booking, err := s.DB.GetBookingByID(ctx, bookingID)
	if err != nil {
		return nil, err
	}
	if booking == nil {
		return nil, model.ErrNotFound(model.CodeBookingNotFound, "booking not found")
	}

	if booking.UserID != userID {
		return nil, model.ErrForbidden("cannot cancel another user's booking")
	}

	// Idempotent: already cancelled → return as-is
	if booking.Status == "cancelled" {
		return booking, nil
	}

	cancelled, err := s.DB.CancelBooking(ctx, bookingID)
	if err != nil {
		return nil, err
	}
	return cancelled, nil
}

func (s *BookingService) ListAll(ctx context.Context, page, pageSize int) ([]model.Booking, *model.Pagination, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}

	bookings, total, err := s.DB.ListBookings(ctx, page, pageSize)
	if err != nil {
		return nil, nil, err
	}
	if bookings == nil {
		bookings = []model.Booking{}
	}

	pagination := &model.Pagination{
		Page:     page,
		PageSize: pageSize,
		Total:    total,
	}
	return bookings, pagination, nil
}

func (s *BookingService) ListMy(ctx context.Context, userID uuid.UUID) ([]model.Booking, error) {
	bookings, err := s.DB.ListUserFutureBookings(ctx, userID)
	if err != nil {
		return nil, err
	}
	if bookings == nil {
		bookings = []model.Booking{}
	}
	return bookings, nil
}

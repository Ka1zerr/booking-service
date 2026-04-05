package service

import (
	"context"
	"time"

	"github.com/google/uuid"

	"room-booking/internal/model"
	"room-booking/internal/repository"
)

type SlotService struct {
	DB *repository.DB
}

func NewSlotService(db *repository.DB) *SlotService {
	return &SlotService{DB: db}
}

func (s *SlotService) ListAvailable(ctx context.Context, roomID uuid.UUID, date time.Time) ([]model.Slot, error) {
	// Check room exists
	room, err := s.DB.GetRoomByID(ctx, roomID)
	if err != nil {
		return nil, err
	}
	if room == nil {
		return nil, model.ErrNotFound(model.CodeRoomNotFound, "room not found")
	}

	slots, err := s.DB.ListAvailableSlots(ctx, roomID, date)
	if err != nil {
		return nil, err
	}
	if slots == nil {
		slots = []model.Slot{}
	}
	return slots, nil
}

package service

import (
	"context"
	"strings"

	"room-booking/internal/model"
	"room-booking/internal/repository"
)

type RoomService struct {
	DB *repository.DB
}

func NewRoomService(db *repository.DB) *RoomService {
	return &RoomService{DB: db}
}

func (s *RoomService) Create(ctx context.Context, req model.CreateRoomRequest) (*model.Room, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, model.ErrInvalidRequest("name is required")
	}
	return s.DB.CreateRoom(ctx, name, req.Description, req.Capacity)
}

func (s *RoomService) List(ctx context.Context) ([]model.Room, error) {
	rooms, err := s.DB.ListRooms(ctx)
	if err != nil {
		return nil, err
	}
	if rooms == nil {
		rooms = []model.Room{}
	}
	return rooms, nil
}

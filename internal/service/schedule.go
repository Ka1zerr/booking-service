package service

import (
	"context"
	"fmt"
	"log"
	"regexp"
	"time"

	"github.com/google/uuid"

	"room-booking/internal/model"
	"room-booking/internal/repository"
)

var timePattern = regexp.MustCompile(`^([01]?[0-9]|2[0-3]):[0-5][0-9]$`)

type ScheduleService struct {
	DB         *repository.DB
	SlotWindow int // days ahead
}

func NewScheduleService(db *repository.DB, slotWindow int) *ScheduleService {
	return &ScheduleService{DB: db, SlotWindow: slotWindow}
}

func (s *ScheduleService) Create(ctx context.Context, roomID uuid.UUID, req model.CreateScheduleRequest) (*model.Schedule, error) {
	// Validate room exists
	room, err := s.DB.GetRoomByID(ctx, roomID)
	if err != nil {
		return nil, err
	}
	if room == nil {
		return nil, model.ErrNotFound(model.CodeRoomNotFound, "room not found")
	}

	// Check if schedule already exists
	existing, err := s.DB.GetScheduleByRoomID(ctx, roomID)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, model.ErrConflict(model.CodeScheduleExists, "schedule for this room already exists and cannot be changed")
	}

	// Validate daysOfWeek
	if len(req.DaysOfWeek) == 0 {
		return nil, model.ErrInvalidRequest("daysOfWeek must not be empty")
	}
	for _, d := range req.DaysOfWeek {
		if d < 1 || d > 7 {
			return nil, model.ErrInvalidRequest(fmt.Sprintf("daysOfWeek values must be between 1 and 7, got %d", d))
		}
	}

	// Validate time format
	if !timePattern.MatchString(req.StartTime) {
		return nil, model.ErrInvalidRequest("startTime must be in HH:MM format")
	}
	if !timePattern.MatchString(req.EndTime) {
		return nil, model.ErrInvalidRequest("endTime must be in HH:MM format")
	}

	// Parse times and validate
	start, _ := time.Parse("15:04", req.StartTime)
	end, _ := time.Parse("15:04", req.EndTime)
	if !end.After(start) {
		return nil, model.ErrInvalidRequest("endTime must be after startTime")
	}

	// Create schedule
	schedule, err := s.DB.CreateSchedule(ctx, roomID, req.DaysOfWeek, req.StartTime, req.EndTime)
	if err != nil {
		return nil, err
	}

	// Generate slots in background
	go func() {
		bgCtx := context.Background()
		if err := s.generateSlots(bgCtx, roomID, req.DaysOfWeek, req.StartTime, req.EndTime, time.Now().UTC(), s.SlotWindow); err != nil {
			log.Printf("ERROR generating slots for room %s: %v", roomID, err)
		}
	}()

	return schedule, nil
}

// generateSlots creates 30-minute slots for the given room based on schedule rules.
func (s *ScheduleService) generateSlots(ctx context.Context, roomID uuid.UUID, daysOfWeek []int, startTime, endTime string, from time.Time, days int) error {
	start, _ := time.Parse("15:04", startTime)
	end, _ := time.Parse("15:04", endTime)

	daySet := make(map[int]bool, len(daysOfWeek))
	for _, d := range daysOfWeek {
		daySet[d] = true
	}

	var slots []model.Slot
	today := time.Date(from.Year(), from.Month(), from.Day(), 0, 0, 0, 0, time.UTC)

	for d := 0; d < days; d++ {
		date := today.AddDate(0, 0, d)
		apiWeekday := goWeekdayToAPI(date.Weekday())

		if !daySet[apiWeekday] {
			continue
		}

		slotStart := time.Date(date.Year(), date.Month(), date.Day(), start.Hour(), start.Minute(), 0, 0, time.UTC)
		slotEnd := time.Date(date.Year(), date.Month(), date.Day(), end.Hour(), end.Minute(), 0, 0, time.UTC)

		for t := slotStart; t.Add(30 * time.Minute).After(t) && !t.Add(30*time.Minute).After(slotEnd); t = t.Add(30 * time.Minute) {
			slots = append(slots, model.Slot{
				ID:     uuid.New(),
				RoomID: roomID,
				Start:  t,
				End:    t.Add(30 * time.Minute),
			})
		}
	}

	if len(slots) == 0 {
		return nil
	}

	return s.DB.CreateSlotsBatch(ctx, slots)
}

// GenerateSlotsForAllRooms extends slots for all rooms (called by background worker).
func (s *ScheduleService) GenerateSlotsForAllRooms(ctx context.Context) error {
	rooms, err := s.DB.ListRooms(ctx)
	if err != nil {
		return err
	}

	for _, room := range rooms {
		schedule, err := s.DB.GetScheduleByRoomID(ctx, room.ID)
		if err != nil || schedule == nil {
			continue
		}

		latestEnd, err := s.DB.GetLatestSlotEnd(ctx, room.ID)
		if err != nil {
			continue
		}

		from := time.Now().UTC()
		if latestEnd != nil && latestEnd.After(from) {
			from = *latestEnd
		}

		if err := s.generateSlots(ctx, room.ID, schedule.DaysOfWeek, schedule.StartTime, schedule.EndTime, from, s.SlotWindow); err != nil {
			log.Printf("ERROR extending slots for room %s: %v", room.ID, err)
		}
	}
	return nil
}

func goWeekdayToAPI(wd time.Weekday) int {
	if wd == time.Sunday {
		return 7
	}
	return int(wd)
}

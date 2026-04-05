package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"room-booking/internal/model"
)

func (db *DB) CreateSchedule(ctx context.Context, roomID uuid.UUID, daysOfWeek []int, startTime, endTime string) (*model.Schedule, error) {
	var s model.Schedule
	err := db.Pool.QueryRow(ctx,
		`INSERT INTO schedules (room_id, days_of_week, start_time, end_time) VALUES ($1, $2, $3::time, $4::time)
		 RETURNING id, room_id, days_of_week, to_char(start_time, 'HH24:MI'), to_char(end_time, 'HH24:MI')`,
		roomID, daysOfWeek, startTime, endTime,
	).Scan(&s.ID, &s.RoomID, &s.DaysOfWeek, &s.StartTime, &s.EndTime)
	return &s, err
}

func (db *DB) GetScheduleByRoomID(ctx context.Context, roomID uuid.UUID) (*model.Schedule, error) {
	var s model.Schedule
	err := db.Pool.QueryRow(ctx,
		`SELECT id, room_id, days_of_week, to_char(start_time, 'HH24:MI'), to_char(end_time, 'HH24:MI')
		 FROM schedules WHERE room_id = $1`, roomID,
	).Scan(&s.ID, &s.RoomID, &s.DaysOfWeek, &s.StartTime, &s.EndTime)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	return &s, err
}

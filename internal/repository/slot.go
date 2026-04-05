package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"room-booking/internal/model"
)

func (db *DB) CreateSlotsBatch(ctx context.Context, slots []model.Slot) error {
	if len(slots) == 0 {
		return nil
	}

	batch := &pgx.Batch{}
	for _, s := range slots {
		batch.Queue(
			`INSERT INTO slots (id, room_id, start_time, end_time) VALUES ($1, $2, $3, $4)
			 ON CONFLICT (room_id, start_time, end_time) DO NOTHING`,
			s.ID, s.RoomID, s.Start, s.End,
		)
	}

	br := db.Pool.SendBatch(ctx, batch)
	defer br.Close()

	for i := 0; i < len(slots); i++ {
		if _, err := br.Exec(); err != nil {
			return err
		}
	}
	return nil
}

func (db *DB) GetSlotByID(ctx context.Context, id uuid.UUID) (*model.Slot, error) {
	var s model.Slot
	err := db.Pool.QueryRow(ctx,
		`SELECT id, room_id, start_time, end_time FROM slots WHERE id = $1`, id,
	).Scan(&s.ID, &s.RoomID, &s.Start, &s.End)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	return &s, err
}

// ListAvailableSlots returns slots for a room on a given date that have no active booking.
func (db *DB) ListAvailableSlots(ctx context.Context, roomID uuid.UUID, date time.Time) ([]model.Slot, error) {
	dayStart := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)
	dayEnd := dayStart.Add(24 * time.Hour)

	rows, err := db.Pool.Query(ctx,
		`SELECT s.id, s.room_id, s.start_time, s.end_time
		 FROM slots s
		 LEFT JOIN bookings b ON b.slot_id = s.id AND b.status = 'active'
		 WHERE s.room_id = $1
		   AND s.start_time >= $2
		   AND s.start_time < $3
		   AND b.id IS NULL
		 ORDER BY s.start_time`,
		roomID, dayStart, dayEnd,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var slots []model.Slot
	for rows.Next() {
		var s model.Slot
		if err := rows.Scan(&s.ID, &s.RoomID, &s.Start, &s.End); err != nil {
			return nil, err
		}
		slots = append(slots, s)
	}
	return slots, rows.Err()
}

// GetLatestSlotEnd returns the latest slot end time for a room, used to extend slot generation.
func (db *DB) GetLatestSlotEnd(ctx context.Context, roomID uuid.UUID) (*time.Time, error) {
	var t time.Time
	err := db.Pool.QueryRow(ctx,
		`SELECT MAX(end_time) FROM slots WHERE room_id = $1`, roomID,
	).Scan(&t)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if t.IsZero() {
		return nil, nil
	}
	return &t, err
}

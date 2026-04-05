package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"room-booking/internal/model"
)

func (db *DB) CreateBooking(ctx context.Context, slotID, userID uuid.UUID, conferenceLink *string) (*model.Booking, error) {
	var b model.Booking
	err := db.Pool.QueryRow(ctx,
		`INSERT INTO bookings (slot_id, user_id, conference_link) VALUES ($1, $2, $3)
		 RETURNING id, slot_id, user_id, status, conference_link, created_at`,
		slotID, userID, conferenceLink,
	).Scan(&b.ID, &b.SlotID, &b.UserID, &b.Status, &b.ConferenceLink, &b.CreatedAt)
	return &b, err
}

func (db *DB) GetBookingByID(ctx context.Context, id uuid.UUID) (*model.Booking, error) {
	var b model.Booking
	err := db.Pool.QueryRow(ctx,
		`SELECT id, slot_id, user_id, status, conference_link, created_at FROM bookings WHERE id = $1`, id,
	).Scan(&b.ID, &b.SlotID, &b.UserID, &b.Status, &b.ConferenceLink, &b.CreatedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	return &b, err
}

func (db *DB) GetActiveBookingBySlotID(ctx context.Context, slotID uuid.UUID) (*model.Booking, error) {
	var b model.Booking
	err := db.Pool.QueryRow(ctx,
		`SELECT id, slot_id, user_id, status, conference_link, created_at
		 FROM bookings WHERE slot_id = $1 AND status = 'active'`, slotID,
	).Scan(&b.ID, &b.SlotID, &b.UserID, &b.Status, &b.ConferenceLink, &b.CreatedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	return &b, err
}

func (db *DB) CancelBooking(ctx context.Context, id uuid.UUID) (*model.Booking, error) {
	var b model.Booking
	err := db.Pool.QueryRow(ctx,
		`UPDATE bookings SET status = 'cancelled' WHERE id = $1
		 RETURNING id, slot_id, user_id, status, conference_link, created_at`, id,
	).Scan(&b.ID, &b.SlotID, &b.UserID, &b.Status, &b.ConferenceLink, &b.CreatedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	return &b, err
}

func (db *DB) ListBookings(ctx context.Context, page, pageSize int) ([]model.Booking, int, error) {
	var total int
	err := db.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM bookings`).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	rows, err := db.Pool.Query(ctx,
		`SELECT id, slot_id, user_id, status, conference_link, created_at
		 FROM bookings ORDER BY created_at DESC LIMIT $1 OFFSET $2`,
		pageSize, offset,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var bookings []model.Booking
	for rows.Next() {
		var b model.Booking
		if err := rows.Scan(&b.ID, &b.SlotID, &b.UserID, &b.Status, &b.ConferenceLink, &b.CreatedAt); err != nil {
			return nil, 0, err
		}
		bookings = append(bookings, b)
	}
	return bookings, total, rows.Err()
}

func (db *DB) ListUserFutureBookings(ctx context.Context, userID uuid.UUID) ([]model.Booking, error) {
	rows, err := db.Pool.Query(ctx,
		`SELECT b.id, b.slot_id, b.user_id, b.status, b.conference_link, b.created_at
		 FROM bookings b
		 JOIN slots s ON s.id = b.slot_id
		 WHERE b.user_id = $1 AND s.start_time >= NOW()
		 ORDER BY s.start_time`, userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var bookings []model.Booking
	for rows.Next() {
		var b model.Booking
		if err := rows.Scan(&b.ID, &b.SlotID, &b.UserID, &b.Status, &b.ConferenceLink, &b.CreatedAt); err != nil {
			return nil, err
		}
		bookings = append(bookings, b)
	}
	return bookings, rows.Err()
}

func (db *DB) UpdateBookingConferenceLink(ctx context.Context, id uuid.UUID, link string) error {
	_, err := db.Pool.Exec(ctx,
		`UPDATE bookings SET conference_link = $1 WHERE id = $2`, link, id,
	)
	return err
}

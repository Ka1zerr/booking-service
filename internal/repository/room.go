package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"room-booking/internal/model"
)

func (db *DB) CreateRoom(ctx context.Context, name string, description *string, capacity *int) (*model.Room, error) {
	var r model.Room
	err := db.Pool.QueryRow(ctx,
		`INSERT INTO rooms (name, description, capacity) VALUES ($1, $2, $3)
		 RETURNING id, name, description, capacity, created_at`,
		name, description, capacity,
	).Scan(&r.ID, &r.Name, &r.Description, &r.Capacity, &r.CreatedAt)
	return &r, err
}

func (db *DB) GetRoomByID(ctx context.Context, id uuid.UUID) (*model.Room, error) {
	var r model.Room
	err := db.Pool.QueryRow(ctx,
		`SELECT id, name, description, capacity, created_at FROM rooms WHERE id = $1`, id,
	).Scan(&r.ID, &r.Name, &r.Description, &r.Capacity, &r.CreatedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	return &r, err
}

func (db *DB) ListRooms(ctx context.Context) ([]model.Room, error) {
	rows, err := db.Pool.Query(ctx,
		`SELECT id, name, description, capacity, created_at FROM rooms ORDER BY created_at`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var rooms []model.Room
	for rows.Next() {
		var r model.Room
		if err := rows.Scan(&r.ID, &r.Name, &r.Description, &r.Capacity, &r.CreatedAt); err != nil {
			return nil, err
		}
		rooms = append(rooms, r)
	}
	return rooms, rows.Err()
}

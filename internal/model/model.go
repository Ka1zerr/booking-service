package model

import (
	"time"

	"github.com/google/uuid"
)

// ---------- Entities ----------

type User struct {
	ID        uuid.UUID  `json:"id"`
	Email     string     `json:"email"`
	Role      string     `json:"role"`
	CreatedAt *time.Time `json:"createdAt"`
}

type Room struct {
	ID          uuid.UUID  `json:"id"`
	Name        string     `json:"name"`
	Description *string    `json:"description"`
	Capacity    *int       `json:"capacity"`
	CreatedAt   *time.Time `json:"createdAt"`
}

type Schedule struct {
	ID         uuid.UUID `json:"id"`
	RoomID     uuid.UUID `json:"roomId"`
	DaysOfWeek []int     `json:"daysOfWeek"`
	StartTime  string    `json:"startTime"`
	EndTime    string    `json:"endTime"`
}

type Slot struct {
	ID     uuid.UUID `json:"id"`
	RoomID uuid.UUID `json:"roomId"`
	Start  time.Time `json:"start"`
	End    time.Time `json:"end"`
}

type Booking struct {
	ID             uuid.UUID  `json:"id"`
	SlotID         uuid.UUID  `json:"slotId"`
	UserID         uuid.UUID  `json:"userId"`
	Status         string     `json:"status"`
	ConferenceLink *string    `json:"conferenceLink"`
	CreatedAt      *time.Time `json:"createdAt"`
}

type Pagination struct {
	Page     int `json:"page"`
	PageSize int `json:"pageSize"`
	Total    int `json:"total"`
}

// ---------- Requests ----------

type DummyLoginRequest struct {
	Role string `json:"role"`
}

type RegisterRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Role     string `json:"role"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type CreateRoomRequest struct {
	Name        string  `json:"name"`
	Description *string `json:"description"`
	Capacity    *int    `json:"capacity"`
}

type CreateScheduleRequest struct {
	RoomID     string `json:"roomId"`
	DaysOfWeek []int  `json:"daysOfWeek"`
	StartTime  string `json:"startTime"`
	EndTime    string `json:"endTime"`
}

type CreateBookingRequest struct {
	SlotID               string `json:"slotId"`
	CreateConferenceLink bool   `json:"createConferenceLink"`
}

// ---------- Error codes ----------

const (
	CodeInvalidRequest  = "INVALID_REQUEST"
	CodeUnauthorized    = "UNAUTHORIZED"
	CodeNotFound        = "NOT_FOUND"
	CodeRoomNotFound    = "ROOM_NOT_FOUND"
	CodeSlotNotFound    = "SLOT_NOT_FOUND"
	CodeSlotBooked      = "SLOT_ALREADY_BOOKED"
	CodeBookingNotFound = "BOOKING_NOT_FOUND"
	CodeForbidden       = "FORBIDDEN"
	CodeScheduleExists  = "SCHEDULE_EXISTS"
	CodeInternalError   = "INTERNAL_ERROR"
)

// AppError represents a structured API error.
type AppError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Status  int    `json:"-"`
}

func (e *AppError) Error() string { return e.Message }

func NewAppError(status int, code, message string) *AppError {
	return &AppError{Status: status, Code: code, Message: message}
}

func ErrInvalidRequest(msg string) *AppError  { return NewAppError(400, CodeInvalidRequest, msg) }
func ErrUnauthorized(msg string) *AppError     { return NewAppError(401, CodeUnauthorized, msg) }
func ErrForbidden(msg string) *AppError        { return NewAppError(403, CodeForbidden, msg) }
func ErrNotFound(code, msg string) *AppError   { return NewAppError(404, code, msg) }
func ErrConflict(code, msg string) *AppError   { return NewAppError(409, code, msg) }
func ErrInternal(msg string) *AppError         { return NewAppError(500, CodeInternalError, msg) }

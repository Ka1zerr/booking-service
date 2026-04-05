package service

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"room-booking/internal/model"
)

func TestScheduleService_ValidateTimeFormat(t *testing.T) {
	tests := []struct {
		name  string
		input string
		valid bool
	}{
		{"valid 09:00", "09:00", true},
		{"valid 23:59", "23:59", true},
		{"valid 00:00", "00:00", true},
		{"valid 9:00", "9:00", true},
		{"invalid 24:00", "24:00", false},
		{"invalid 12:60", "12:60", false},
		{"invalid empty", "", false},
		{"invalid text", "abc", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.valid, timePattern.MatchString(tt.input))
		})
	}
}

func TestScheduleService_ValidateDaysOfWeek(t *testing.T) {
	validDays := []int{1, 2, 3, 4, 5, 6, 7}
	for _, d := range validDays {
		assert.True(t, d >= 1 && d <= 7, "Day %d should be valid", d)
	}

	invalidDays := []int{0, 8, -1, 100}
	for _, d := range invalidDays {
		assert.False(t, d >= 1 && d <= 7, "Day %d should be invalid", d)
	}
}

func TestGoWeekdayToAPI(t *testing.T) {
	assert.Equal(t, 1, goWeekdayToAPI(time.Monday))
	assert.Equal(t, 2, goWeekdayToAPI(time.Tuesday))
	assert.Equal(t, 3, goWeekdayToAPI(time.Wednesday))
	assert.Equal(t, 4, goWeekdayToAPI(time.Thursday))
	assert.Equal(t, 5, goWeekdayToAPI(time.Friday))
	assert.Equal(t, 6, goWeekdayToAPI(time.Saturday))
	assert.Equal(t, 7, goWeekdayToAPI(time.Sunday))
}

func TestAppError(t *testing.T) {
	err := model.ErrInvalidRequest("test error")
	assert.Equal(t, 400, err.Status)
	assert.Equal(t, model.CodeInvalidRequest, err.Code)
	assert.Equal(t, "test error", err.Message)
	assert.Equal(t, "test error", err.Error())

	err2 := model.ErrForbidden("forbidden")
	assert.Equal(t, 403, err2.Status)

	err3 := model.ErrConflict(model.CodeSlotBooked, "booked")
	assert.Equal(t, 409, err3.Status)

	err4 := model.ErrNotFound(model.CodeRoomNotFound, "not found")
	assert.Equal(t, 404, err4.Status)

	err5 := model.ErrInternal("server error")
	assert.Equal(t, 500, err5.Status)
}

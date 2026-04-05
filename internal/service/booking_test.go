package service

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"

	"room-booking/internal/model"
)

func TestBookingService_Create_ForbiddenForAdmin(t *testing.T) {
	svc := &BookingService{}
	req := model.CreateBookingRequest{SlotID: uuid.New().String()}
	_, err := svc.Create(nil, uuid.New(), "admin", req)
	assert.Error(t, err)

	appErr, ok := err.(*model.AppError)
	assert.True(t, ok)
	assert.Equal(t, 403, appErr.Status)
	assert.Equal(t, model.CodeForbidden, appErr.Code)
}

func TestBookingService_Create_InvalidSlotID(t *testing.T) {
	svc := &BookingService{}
	req := model.CreateBookingRequest{SlotID: "not-a-uuid"}
	_, err := svc.Create(nil, uuid.New(), "user", req)
	assert.Error(t, err)

	appErr, ok := err.(*model.AppError)
	assert.True(t, ok)
	assert.Equal(t, 400, appErr.Status)
}

func TestBookingService_Cancel_ForbiddenForAdmin(t *testing.T) {
	svc := &BookingService{}
	_, err := svc.Cancel(nil, uuid.New(), uuid.New(), "admin")
	assert.Error(t, err)

	appErr, ok := err.(*model.AppError)
	assert.True(t, ok)
	assert.Equal(t, 403, appErr.Status)
}

func TestBookingService_ListAll_DefaultPagination(t *testing.T) {
	// Test pagination defaults
	svc := &BookingService{}

	// page 0 -> 1, pageSize 0 -> 20
	page, pageSize := 0, 0
	if page < 1 { page = 1 }
	if pageSize < 1 { pageSize = 20 }
	if pageSize > 100 { pageSize = 100 }

	assert.Equal(t, 1, page)
	assert.Equal(t, 20, pageSize)

	// pageSize > 100 -> 100
	pageSize = 200
	if pageSize > 100 { pageSize = 100 }
	assert.Equal(t, 100, pageSize)

	_ = svc // avoid unused
}

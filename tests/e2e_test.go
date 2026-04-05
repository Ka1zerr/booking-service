package tests

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func baseURL() string {
	u := os.Getenv("BASE_URL")
	if u == "" {
		u = "http://localhost:8080"
	}
	return u
}

func postJSON(t *testing.T, url string, body interface{}, token string) *http.Response {
	t.Helper()
	data, err := json.Marshal(body)
	require.NoError(t, err)

	req, err := http.NewRequest("POST", url, bytes.NewReader(data))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	return resp
}

func getJSON(t *testing.T, url string, token string) *http.Response {
	t.Helper()
	req, err := http.NewRequest("GET", url, nil)
	require.NoError(t, err)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	return resp
}

func readBody(t *testing.T, resp *http.Response) map[string]interface{} {
	t.Helper()
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	require.NoError(t, err)

	var result map[string]interface{}
	err = json.Unmarshal(data, &result)
	require.NoError(t, err, "body: %s", string(data))
	return result
}

// TestE2E_CreateRoom_Schedule_Booking tests the full flow:
// create room → create schedule → get slots → create booking
func TestE2E_CreateRoom_Schedule_Booking(t *testing.T) {
	base := baseURL()

	// 1. Get admin token
	resp := postJSON(t, base+"/dummyLogin", map[string]string{"role": "admin"}, "")
	assert.Equal(t, 200, resp.StatusCode)
	body := readBody(t, resp)
	adminToken := body["token"].(string)
	require.NotEmpty(t, adminToken)

	// 2. Create room
	resp = postJSON(t, base+"/rooms/create", map[string]interface{}{
		"name":        "E2E Test Room",
		"description": "Room for e2e test",
		"capacity":    10,
	}, adminToken)
	assert.Equal(t, 201, resp.StatusCode)
	body = readBody(t, resp)
	room := body["room"].(map[string]interface{})
	roomID := room["id"].(string)
	require.NotEmpty(t, roomID)

	// 3. Create schedule (Mon-Fri 09:00-18:00)
	resp = postJSON(t, base+fmt.Sprintf("/rooms/%s/schedule/create", roomID), map[string]interface{}{
		"roomId":     roomID,
		"daysOfWeek": []int{1, 2, 3, 4, 5},
		"startTime":  "09:00",
		"endTime":    "18:00",
	}, adminToken)
	assert.Equal(t, 201, resp.StatusCode)
	body = readBody(t, resp)
	schedule := body["schedule"].(map[string]interface{})
	assert.Equal(t, roomID, schedule["roomId"])

	// Wait for slot generation
	time.Sleep(2 * time.Second)

	// 4. Get user token
	resp = postJSON(t, base+"/dummyLogin", map[string]string{"role": "user"}, "")
	assert.Equal(t, 200, resp.StatusCode)
	body = readBody(t, resp)
	userToken := body["token"].(string)

	// 5. Find a future weekday for slots
	date := findNextWeekday(time.Now().UTC())
	dateStr := date.Format("2006-01-02")

	// 6. Get available slots
	resp = getJSON(t, base+fmt.Sprintf("/rooms/%s/slots/list?date=%s", roomID, dateStr), userToken)
	assert.Equal(t, 200, resp.StatusCode)
	body = readBody(t, resp)
	slots := body["slots"].([]interface{})
	require.Greater(t, len(slots), 0, "expected at least one available slot")

	firstSlot := slots[0].(map[string]interface{})
	slotID := firstSlot["id"].(string)

	// 7. Create booking
	resp = postJSON(t, base+"/bookings/create", map[string]interface{}{
		"slotId": slotID,
	}, userToken)
	assert.Equal(t, 201, resp.StatusCode)
	body = readBody(t, resp)
	booking := body["booking"].(map[string]interface{})
	bookingID := booking["id"].(string)
	assert.Equal(t, "active", booking["status"])
	require.NotEmpty(t, bookingID)

	// 8. Verify slot is no longer available
	resp = getJSON(t, base+fmt.Sprintf("/rooms/%s/slots/list?date=%s", roomID, dateStr), userToken)
	body = readBody(t, resp)
	slotsAfter := body["slots"].([]interface{})
	for _, s := range slotsAfter {
		slot := s.(map[string]interface{})
		assert.NotEqual(t, slotID, slot["id"], "booked slot should not appear in available list")
	}

	// 9. Verify booking appears in my bookings
	resp = getJSON(t, base+"/bookings/my", userToken)
	assert.Equal(t, 200, resp.StatusCode)
	body = readBody(t, resp)
	myBookings := body["bookings"].([]interface{})
	found := false
	for _, b := range myBookings {
		bk := b.(map[string]interface{})
		if bk["id"] == bookingID {
			found = true
			break
		}
	}
	assert.True(t, found, "booking should appear in my bookings")
}

// TestE2E_CancelBooking tests booking cancellation:
// create booking → cancel → verify idempotent cancel
func TestE2E_CancelBooking(t *testing.T) {
	base := baseURL()

	// 1. Admin: create room + schedule
	resp := postJSON(t, base+"/dummyLogin", map[string]string{"role": "admin"}, "")
	adminToken := readBody(t, resp)["token"].(string)

	resp = postJSON(t, base+"/rooms/create", map[string]interface{}{
		"name": "Cancel Test Room",
	}, adminToken)
	assert.Equal(t, 201, resp.StatusCode)
	roomID := readBody(t, resp)["room"].(map[string]interface{})["id"].(string)

	resp = postJSON(t, base+fmt.Sprintf("/rooms/%s/schedule/create", roomID), map[string]interface{}{
		"roomId":     roomID,
		"daysOfWeek": []int{1, 2, 3, 4, 5, 6, 7},
		"startTime":  "00:00",
		"endTime":    "23:30",
	}, adminToken)
	assert.Equal(t, 201, resp.StatusCode)

	time.Sleep(2 * time.Second)

	// 2. User: get token and book a slot
	resp = postJSON(t, base+"/dummyLogin", map[string]string{"role": "user"}, "")
	userToken := readBody(t, resp)["token"].(string)

	tomorrow := time.Now().UTC().AddDate(0, 0, 1).Format("2006-01-02")
	resp = getJSON(t, base+fmt.Sprintf("/rooms/%s/slots/list?date=%s", roomID, tomorrow), userToken)
	assert.Equal(t, 200, resp.StatusCode)
	slots := readBody(t, resp)["slots"].([]interface{})
	require.Greater(t, len(slots), 0)

	slotID := slots[0].(map[string]interface{})["id"].(string)

	resp = postJSON(t, base+"/bookings/create", map[string]interface{}{"slotId": slotID}, userToken)
	assert.Equal(t, 201, resp.StatusCode)
	bookingID := readBody(t, resp)["booking"].(map[string]interface{})["id"].(string)

	// 3. Cancel booking
	resp = postJSON(t, base+fmt.Sprintf("/bookings/%s/cancel", bookingID), nil, userToken)
	assert.Equal(t, 200, resp.StatusCode)
	body := readBody(t, resp)
	assert.Equal(t, "cancelled", body["booking"].(map[string]interface{})["status"])

	// 4. Idempotent cancel (should still return 200)
	resp = postJSON(t, base+fmt.Sprintf("/bookings/%s/cancel", bookingID), nil, userToken)
	assert.Equal(t, 200, resp.StatusCode)
	body = readBody(t, resp)
	assert.Equal(t, "cancelled", body["booking"].(map[string]interface{})["status"])

	// 5. Slot should be available again
	resp = getJSON(t, base+fmt.Sprintf("/rooms/%s/slots/list?date=%s", roomID, tomorrow), userToken)
	assert.Equal(t, 200, resp.StatusCode)
	slotsAfter := readBody(t, resp)["slots"].([]interface{})
	found := false
	for _, s := range slotsAfter {
		if s.(map[string]interface{})["id"] == slotID {
			found = true
			break
		}
	}
	assert.True(t, found, "cancelled slot should be available again")
}

func findNextWeekday(from time.Time) time.Time {
	d := from.AddDate(0, 0, 1)
	for d.Weekday() == time.Saturday || d.Weekday() == time.Sunday {
		d = d.AddDate(0, 0, 1)
	}
	return d
}

package service

import (
	"context"
	"fmt"
	"math/rand"
	"time"
)

// ConferenceService is a mock external conference link provider.
type ConferenceService struct{}

func NewConferenceService() *ConferenceService {
	return &ConferenceService{}
}

// CreateLink simulates calling an external conference service.
// It returns a mock conference link. ~10% of calls fail to simulate real-world conditions.
func (s *ConferenceService) CreateLink(ctx context.Context) (string, error) {
	// Simulate network latency
	time.Sleep(time.Duration(50+rand.Intn(100)) * time.Millisecond)

	// Simulate ~10% failure rate
	if rand.Intn(10) == 0 {
		return "", fmt.Errorf("conference service unavailable")
	}

	meetingID := fmt.Sprintf("%08d", rand.Intn(100000000))
	return fmt.Sprintf("https://conf.example.com/meet/%s", meetingID), nil
}

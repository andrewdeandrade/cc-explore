package faketime

import (
	"time"
)

// FakeTimeProvider provides predictable time values for testing
type FakeTimeProvider struct {
	currentTime time.Time
}

// NewFakeTimeProvider creates a time provider with a fixed time
func NewFakeTimeProvider() *FakeTimeProvider {
	// Use a fixed time for predictable tests
	fixedTime, _ := time.Parse(time.RFC3339, "2024-01-01T10:00:00Z")
	return &FakeTimeProvider{currentTime: fixedTime}
}

// Now returns the current fake time
func (f *FakeTimeProvider) Now() time.Time {
	return f.currentTime
}

// SetTime sets the fake time to a specific value
func (f *FakeTimeProvider) SetTime(t time.Time) {
	f.currentTime = t
}

// AdvanceBy advances the fake time by a duration
func (f *FakeTimeProvider) AdvanceBy(d time.Duration) {
	f.currentTime = f.currentTime.Add(d)
}
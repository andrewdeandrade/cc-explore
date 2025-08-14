package fakemetrics

// FakeMetrics provides a no-op metrics implementation for testing
type FakeMetrics struct{}

func (f *FakeMetrics) RecordCounter(name string, value float64, labels ...string)   {}
func (f *FakeMetrics) RecordHistogram(name string, value float64, labels ...string) {}
func (f *FakeMetrics) RecordGauge(name string, value float64, labels ...string)     {}

// NewFakeMetrics creates a no-op metrics implementation
func NewFakeMetrics() *FakeMetrics {
	return &FakeMetrics{}
}

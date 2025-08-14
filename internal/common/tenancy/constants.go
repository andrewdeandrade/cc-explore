package tenancy

// Tenancy constants for data isolation
const (
	// ProductionTenancy is the tenancy identifier for production traffic
	ProductionTenancy = "production"

	// TestTenancyPrefix is the prefix for all test tenancies
	TestTenancyPrefix = "testing/"

	// TenancyBaggageKey is the OpenTelemetry baggage key for tenancy
	TenancyBaggageKey = "tenancy"

	// TestNameBaggageKey is the OpenTelemetry baggage key for test name
	TestNameBaggageKey = "test_name"
)

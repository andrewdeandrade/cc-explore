package tenancy

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"fmt"
	"strings"
	"time"

	"go.opentelemetry.io/otel/baggage"
)

// WithTenancy adds tenancy to context using OpenTelemetry baggage
func WithTenancy(ctx context.Context, tenancyID string) context.Context {
	// Create baggage member for tenancy
	member, err := baggage.NewMember(TenancyBaggageKey, tenancyID)
	if err != nil {
		// If baggage creation fails, return original context
		// This should not happen in practice with valid tenancy IDs
		return ctx
	}

	// Get existing baggage or create new one
	bag := baggage.FromContext(ctx)
	bag, err = bag.SetMember(member)
	if err != nil {
		// If setting member fails, return original context
		return ctx
	}

	// Return context with updated baggage
	return baggage.ContextWithBaggage(ctx, bag)
}

// GetTenancy retrieves tenancy from context, returns error if missing
func GetTenancy(ctx context.Context) (string, error) {
	bag := baggage.FromContext(ctx)
	member := bag.Member(TenancyBaggageKey)

	if member.Key() == "" {
		return "", ErrTenancyRequired
	}

	return member.Value(), nil
}

// WithTestName adds test name to context using OpenTelemetry baggage
func WithTestName(ctx context.Context, testName string) context.Context {
	// Create baggage member for test name
	member, err := baggage.NewMember(TestNameBaggageKey, testName)
	if err != nil {
		// If baggage creation fails, return original context
		return ctx
	}

	// Get existing baggage or create new one
	bag := baggage.FromContext(ctx)
	bag, err = bag.SetMember(member)
	if err != nil {
		// If setting member fails, return original context
		return ctx
	}

	// Return context with updated baggage
	return baggage.ContextWithBaggage(ctx, bag)
}

// GetTestName retrieves test name from context
func GetTestName(ctx context.Context) (string, bool) {
	bag := baggage.FromContext(ctx)
	member := bag.Member(TestNameBaggageKey)

	if member.Key() == "" {
		return "", false
	}

	return member.Value(), true
}

// GenerateTestTenancy generates a unique test tenancy ID
// Returns format: "testing/<sha256>"
func GenerateTestTenancy() string {
	// Create unique identifier using timestamp and randomness
	timestamp := time.Now().UnixNano()
	randomBytes := make([]byte, 16)
	_, err := rand.Read(randomBytes)
	if err != nil {
		// Fallback to timestamp only if random fails
		randomBytes = []byte(fmt.Sprintf("%d", timestamp))
	}

	// Create hash of timestamp + random bytes
	h := sha256.New()
	fmt.Fprintf(h, "%d", timestamp)
	h.Write(randomBytes)
	hash := fmt.Sprintf("%x", h.Sum(nil))

	return TestTenancyPrefix + hash
}

// IsProductionTenancy checks if tenancy is the production tenancy
func IsProductionTenancy(tenancyID string) bool {
	return tenancyID == ProductionTenancy
}

// IsTestTenancy checks if tenancy is a test tenancy
func IsTestTenancy(tenancyID string) bool {
	return strings.HasPrefix(tenancyID, TestTenancyPrefix)
}

// GetTenancyType returns the type of tenancy ("production" or "testing")
func GetTenancyType(tenancyID string) string {
	if IsProductionTenancy(tenancyID) {
		return "production"
	}
	if IsTestTenancy(tenancyID) {
		return "testing"
	}
	// Fallback for unknown tenancy format
	return "unknown"
}

// ValidateTenancyRequired validates that tenancy is present and has valid format
func ValidateTenancyRequired(tenancy string) error {
	if tenancy == "" {
		return ErrTenancyRequired
	}

	if tenancy == ProductionTenancy {
		return nil
	}

	if strings.HasPrefix(tenancy, TestTenancyPrefix) {
		return validateTestTenancyFormat(tenancy)
	}

	return ErrTenancyInvalid
}

// validateTestTenancyFormat validates the format of a test tenancy ID
func validateTestTenancyFormat(tenancy string) error {
	suffix := strings.TrimPrefix(tenancy, TestTenancyPrefix)
	if len(suffix) != 64 { // SHA256 hash length
		return ErrTenancyInvalid
	}

	// Check if suffix is valid hex
	return validateHexString(suffix)
}

// validateHexString validates that a string contains only hex characters
func validateHexString(s string) error {
	for _, r := range s {
		if !isHexChar(r) {
			return ErrTenancyInvalid
		}
	}
	return nil
}

// isHexChar checks if a rune is a valid hex character
func isHexChar(r rune) bool {
	return (r >= '0' && r <= '9') || (r >= 'a' && r <= 'f')
}

// RequiredTenancyFromContext extracts tenancy from context and validates it
// This function should ALWAYS be used instead of GetTenancy for production code
func RequiredTenancyFromContext(ctx context.Context) (string, error) {
	tenancy, err := GetTenancy(ctx)
	if err != nil {
		return "", err
	}

	err = ValidateTenancyRequired(tenancy)
	if err != nil {
		return "", err
	}

	return tenancy, nil
}

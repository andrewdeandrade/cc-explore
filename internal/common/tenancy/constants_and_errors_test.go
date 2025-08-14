package tenancy

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestConstants(t *testing.T) {
	tests := []struct {
		name     string
		constant string
		expected string
	}{
		{
			name:     "production tenancy constant",
			constant: ProductionTenancy,
			expected: "production",
		},
		{
			name:     "test tenancy prefix constant",
			constant: TestTenancyPrefix,
			expected: "testing/",
		},
		{
			name:     "tenancy baggage key constant",
			constant: TenancyBaggageKey,
			expected: "tenancy",
		},
		{
			name:     "test name baggage key constant",
			constant: TestNameBaggageKey,
			expected: "test_name",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, tt.constant)
			assert.NotEmpty(t, tt.constant, "constant should not be empty")
		})
	}
}

func TestTenancyErrors(t *testing.T) {
	tests := []struct {
		name            string
		error           error
		expectedMessage string
	}{
		{
			name:            "tenancy required error",
			error:           ErrTenancyRequired,
			expectedMessage: "tenancy is required for all requests",
		},
		{
			name:            "tenancy invalid error",
			error:           ErrTenancyInvalid,
			expectedMessage: "tenancy format is invalid",
		},
		{
			name:            "test name invalid error",
			error:           ErrTestNameInvalid,
			expectedMessage: "test name format is invalid",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.NotNil(t, tt.error)
			assert.Equal(t, tt.expectedMessage, tt.error.Error())
			assert.Implements(t, (*error)(nil), tt.error)
		})
	}
}

func TestErrorTypes(t *testing.T) {
	tests := []struct {
		name      string
		error     error
		checkFunc func(error) bool
	}{
		{
			name:  "tenancy required error type",
			error: ErrTenancyRequired,
			checkFunc: func(err error) bool {
				return errors.Is(err, ErrTenancyRequired)
			},
		},
		{
			name:  "tenancy invalid error type",
			error: ErrTenancyInvalid,
			checkFunc: func(err error) bool {
				return errors.Is(err, ErrTenancyInvalid)
			},
		},
		{
			name:  "test name invalid error type",
			error: ErrTestNameInvalid,
			checkFunc: func(err error) bool {
				return errors.Is(err, ErrTestNameInvalid)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.True(t, tt.checkFunc(tt.error), "error should match expected type")
		})
	}
}

func TestConstantsConsistency(t *testing.T) {
	tests := []struct {
		name string
	}{
		{
			name: "constants should be consistent with package design",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Verify production tenancy format
			assert.NotContains(t, ProductionTenancy, "/", "production tenancy should not contain slashes")
			assert.NotEmpty(t, ProductionTenancy, "production tenancy should not be empty")

			// Verify test tenancy prefix format
			assert.Contains(t, TestTenancyPrefix, "/", "test tenancy prefix should contain slash")
			assert.True(t, len(TestTenancyPrefix) > 1, "test tenancy prefix should be more than one character")

			// Verify baggage keys format
			assert.NotContains(t, TenancyBaggageKey, " ", "tenancy baggage key should not contain spaces")
			assert.NotContains(t, TestNameBaggageKey, " ", "test name baggage key should not contain spaces")
			assert.NotEmpty(t, TenancyBaggageKey, "tenancy baggage key should not be empty")
			assert.NotEmpty(t, TestNameBaggageKey, "test name baggage key should not be empty")

			// Verify uniqueness
			assert.NotEqual(t, TenancyBaggageKey, TestNameBaggageKey, "baggage keys should be different")
			assert.NotEqual(t, ProductionTenancy, TestTenancyPrefix, "production tenancy and test prefix should be different")
		})
	}
}

func TestErrorsConsistency(t *testing.T) {
	tests := []struct {
		name string
	}{
		{
			name: "errors should be consistent and unique",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Verify all errors are different
			assert.NotEqual(t, ErrTenancyRequired, ErrTenancyInvalid, "tenancy errors should be different")
			assert.NotEqual(t, ErrTenancyRequired, ErrTestNameInvalid, "tenancy and test name errors should be different")
			assert.NotEqual(t, ErrTenancyInvalid, ErrTestNameInvalid, "tenancy invalid and test name invalid errors should be different")

			// Verify all error messages are different
			assert.NotEqual(t, ErrTenancyRequired.Error(), ErrTenancyInvalid.Error(), "error messages should be different")
			assert.NotEqual(t, ErrTenancyRequired.Error(), ErrTestNameInvalid.Error(), "error messages should be different")
			assert.NotEqual(t, ErrTenancyInvalid.Error(), ErrTestNameInvalid.Error(), "error messages should be different")

			// Verify error messages are descriptive
			assert.Contains(t, ErrTenancyRequired.Error(), "tenancy", "tenancy required error should mention tenancy")
			assert.Contains(t, ErrTenancyInvalid.Error(), "tenancy", "tenancy invalid error should mention tenancy")
			assert.Contains(t, ErrTestNameInvalid.Error(), "test name", "test name invalid error should mention test name")
		})
	}
}

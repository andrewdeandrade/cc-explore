package biz

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestBusinessError_Error(t *testing.T) {
	tests := []struct {
		name     string
		bizErr   *BusinessError
		expected string
	}{
		{
			name: "validation error with code and message",
			bizErr: &BusinessError{
				Code:    "VALIDATION_ERROR",
				Message: "name is required",
				Type:    "VALIDATION",
			},
			expected: "[VALIDATION] VALIDATION_ERROR: name is required",
		},
		{
			name: "business error with code and message",
			bizErr: &BusinessError{
				Code:    "SENSOR_NOT_FOUND",
				Message: "sensor not found",
				Type:    "BUSINESS",
			},
			expected: "[BUSINESS] SENSOR_NOT_FOUND: sensor not found",
		},
		{
			name: "generic error with empty fields",
			bizErr: &BusinessError{
				Code:    "",
				Message: "",
				Type:    "",
			},
			expected: "[] : ",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.bizErr.Error()
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestNewValidationError(t *testing.T) {
	message := "invalid input provided"
	
	err := NewValidationError(message)
	
	assert.NotNil(t, err)
	assert.Equal(t, "VALIDATION_ERROR", err.Code)
	assert.Equal(t, message, err.Message)
	assert.Equal(t, "VALIDATION", err.Type)
	assert.Equal(t, "[VALIDATION] VALIDATION_ERROR: invalid input provided", err.Error())
}

func TestNewBusinessError(t *testing.T) {
	code := "CUSTOM_ERROR"
	message := "custom business logic error"
	
	err := NewBusinessError(code, message)
	
	assert.NotNil(t, err)
	assert.Equal(t, code, err.Code)
	assert.Equal(t, message, err.Message)
	assert.Equal(t, "BUSINESS", err.Type)
	assert.Equal(t, "[BUSINESS] CUSTOM_ERROR: custom business logic error", err.Error())
}

func TestNewGenericError(t *testing.T) {
	code := "SYSTEM_ERROR"
	message := "system level error"
	
	err := NewGenericError(code, message)
	
	assert.NotNil(t, err)
	assert.Equal(t, code, err.Code)
	assert.Equal(t, message, err.Message)
	assert.Equal(t, "GENERIC", err.Type)
	assert.Equal(t, "[GENERIC] SYSTEM_ERROR: system level error", err.Error())
}

func TestPredefinedErrors(t *testing.T) {
	tests := []struct {
		name         string
		err          *BusinessError
		expectedCode string
		expectedType string
	}{
		{"ErrSensorNotFound", ErrSensorNotFound, "SENSOR_NOT_FOUND", "BUSINESS"},
		{"ErrSensorAlreadyExists", ErrSensorAlreadyExists, "SENSOR_ALREADY_EXISTS", "BUSINESS"},
		{"ErrSensorInactive", ErrSensorInactive, "SENSOR_INACTIVE", "BUSINESS"},
		{"ErrSensorPermissionDenied", ErrSensorPermissionDenied, "SENSOR_PERMISSION_DENIED", "BUSINESS"},
		{"ErrLocationOutOfBounds", ErrLocationOutOfBounds, "LOCATION_OUT_OF_BOUNDS", "BUSINESS"},
		{"ErrConcurrentModification", ErrConcurrentModification, "CONCURRENT_MODIFICATION", "BUSINESS"},
		{"ErrQuotaExceeded", ErrQuotaExceeded, "QUOTA_EXCEEDED", "BUSINESS"},
		{"ErrOperationNotAllowed", ErrOperationNotAllowed, "OPERATION_NOT_ALLOWED", "BUSINESS"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.NotNil(t, tt.err)
			assert.Equal(t, tt.expectedCode, tt.err.Code)
			assert.Equal(t, tt.expectedType, tt.err.Type)
			assert.NotEmpty(t, tt.err.Message)
			
			// Test that error message is properly formatted
			errorStr := tt.err.Error()
			assert.Contains(t, errorStr, tt.expectedType)
			assert.Contains(t, errorStr, tt.expectedCode)
		})
	}
}

func TestBusinessError_AsError(t *testing.T) {
	// Test that BusinessError implements the error interface
	var err error = NewValidationError("test validation error")
	
	assert.NotNil(t, err)
	assert.Equal(t, "[VALIDATION] VALIDATION_ERROR: test validation error", err.Error())
}

func TestErrorMessageConsistency(t *testing.T) {
	// Test that all predefined errors have consistent formatting
	predefinedErrors := []*BusinessError{
		ErrSensorNotFound,
		ErrSensorAlreadyExists,
		ErrSensorInactive,
		ErrSensorPermissionDenied,
		ErrLocationOutOfBounds,
		ErrConcurrentModification,
		ErrQuotaExceeded,
		ErrOperationNotAllowed,
	}

	for _, err := range predefinedErrors {
		t.Run("consistency_"+err.Code, func(t *testing.T) {
			// All predefined errors should be BUSINESS type
			assert.Equal(t, "BUSINESS", err.Type)
			
			// Error message should be non-empty and lowercase
			assert.NotEmpty(t, err.Message)
			assert.Equal(t, err.Message, strings.ToLower(err.Message))
			
			// Code should be non-empty and uppercase
			assert.NotEmpty(t, err.Code)
			assert.Equal(t, err.Code, strings.ToUpper(err.Code))
		})
	}
}
package errors

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestBusinessError_Error(t *testing.T) {
	tests := []struct {
		name     string
		error    *BusinessError
		expected string
	}{
		{
			name: "validation error formatting",
			error: &BusinessError{
				Code:    "INVALID_INPUT",
				Message: "field is required",
				Type:    "VALIDATION",
			},
			expected: "[VALIDATION] INVALID_INPUT: field is required",
		},
		{
			name: "business error formatting",
			error: &BusinessError{
				Code:    "SENSOR_NOT_FOUND",
				Message: "sensor not found",
				Type:    "BUSINESS",
			},
			expected: "[BUSINESS] SENSOR_NOT_FOUND: sensor not found",
		},
		{
			name: "generic error formatting",
			error: &BusinessError{
				Code:    "INTERNAL_ERROR",
				Message: "unexpected system error",
				Type:    "GENERIC",
			},
			expected: "[GENERIC] INTERNAL_ERROR: unexpected system error",
		},
		{
			name: "empty fields formatting",
			error: &BusinessError{
				Code:    "",
				Message: "",
				Type:    "",
			},
			expected: "[] : ",
		},
		{
			name: "special characters in message",
			error: &BusinessError{
				Code:    "SPECIAL_CHARS",
				Message: "error with: quotes, [brackets], and {braces}",
				Type:    "BUSINESS",
			},
			expected: "[BUSINESS] SPECIAL_CHARS: error with: quotes, [brackets], and {braces}",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.error.Error()
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestNewValidationError(t *testing.T) {
	tests := []struct {
		name            string
		message         string
		expectedCode    string
		expectedMessage string
		expectedType    string
	}{
		{
			name:            "simple validation message",
			message:         "field is required",
			expectedCode:    "VALIDATION_ERROR",
			expectedMessage: "field is required",
			expectedType:    "VALIDATION",
		},
		{
			name:            "empty message",
			message:         "",
			expectedCode:    "VALIDATION_ERROR",
			expectedMessage: "",
			expectedType:    "VALIDATION",
		},
		{
			name:            "complex validation message",
			message:         "field must be between 1 and 100 characters",
			expectedCode:    "VALIDATION_ERROR",
			expectedMessage: "field must be between 1 and 100 characters",
			expectedType:    "VALIDATION",
		},
		{
			name:            "message with special characters",
			message:         "invalid JSON: {\"error\": \"malformed\"}",
			expectedCode:    "VALIDATION_ERROR",
			expectedMessage: "invalid JSON: {\"error\": \"malformed\"}",
			expectedType:    "VALIDATION",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := NewValidationError(tt.message)
			
			assert.NotNil(t, err)
			assert.Equal(t, tt.expectedCode, err.Code)
			assert.Equal(t, tt.expectedMessage, err.Message)
			assert.Equal(t, tt.expectedType, err.Type)
			
			// Verify it implements error interface properly
			errorString := err.Error()
			assert.Contains(t, errorString, tt.expectedType)
			assert.Contains(t, errorString, tt.expectedCode)
			assert.Contains(t, errorString, tt.expectedMessage)
		})
	}
}

func TestNewBusinessError(t *testing.T) {
	tests := []struct {
		name            string
		code            string
		message         string
		expectedCode    string
		expectedMessage string
		expectedType    string
	}{
		{
			name:            "standard business error",
			code:            "SENSOR_NOT_FOUND",
			message:         "sensor not found",
			expectedCode:    "SENSOR_NOT_FOUND",
			expectedMessage: "sensor not found",
			expectedType:    "BUSINESS",
		},
		{
			name:            "empty code and message",
			code:            "",
			message:         "",
			expectedCode:    "",
			expectedMessage: "",
			expectedType:    "BUSINESS",
		},
		{
			name:            "code with underscores",
			code:            "PERMISSION_DENIED_FOR_RESOURCE",
			message:         "access denied",
			expectedCode:    "PERMISSION_DENIED_FOR_RESOURCE",
			expectedMessage: "access denied",
			expectedType:    "BUSINESS",
		},
		{
			name:            "long descriptive message",
			code:            "QUOTA_EXCEEDED",
			message:         "user has exceeded the maximum allowed sensor count of 1000",
			expectedCode:    "QUOTA_EXCEEDED",
			expectedMessage: "user has exceeded the maximum allowed sensor count of 1000",
			expectedType:    "BUSINESS",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := NewBusinessError(tt.code, tt.message)
			
			assert.NotNil(t, err)
			assert.Equal(t, tt.expectedCode, err.Code)
			assert.Equal(t, tt.expectedMessage, err.Message)
			assert.Equal(t, tt.expectedType, err.Type)
			
			// Verify error formatting
			errorString := err.Error()
			assert.Contains(t, errorString, tt.expectedType)
			assert.Contains(t, errorString, tt.expectedCode)
			assert.Contains(t, errorString, tt.expectedMessage)
		})
	}
}

func TestNewGenericError(t *testing.T) {
	tests := []struct {
		name            string
		code            string
		message         string
		expectedCode    string
		expectedMessage string
		expectedType    string
	}{
		{
			name:            "internal system error",
			code:            "INTERNAL_ERROR",
			message:         "unexpected system error",
			expectedCode:    "INTERNAL_ERROR",
			expectedMessage: "unexpected system error",
			expectedType:    "GENERIC",
		},
		{
			name:            "database connection error",
			code:            "DB_CONNECTION_FAILED",
			message:         "failed to connect to database",
			expectedCode:    "DB_CONNECTION_FAILED",
			expectedMessage: "failed to connect to database",
			expectedType:    "GENERIC",
		},
		{
			name:            "external service error",
			code:            "EXTERNAL_SERVICE_UNAVAILABLE",
			message:         "third-party service is temporarily unavailable",
			expectedCode:    "EXTERNAL_SERVICE_UNAVAILABLE",
			expectedMessage: "third-party service is temporarily unavailable",
			expectedType:    "GENERIC",
		},
		{
			name:            "empty parameters",
			code:            "",
			message:         "",
			expectedCode:    "",
			expectedMessage: "",
			expectedType:    "GENERIC",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := NewGenericError(tt.code, tt.message)
			
			assert.NotNil(t, err)
			assert.Equal(t, tt.expectedCode, err.Code)
			assert.Equal(t, tt.expectedMessage, err.Message)
			assert.Equal(t, tt.expectedType, err.Type)
			
			// Verify error formatting
			errorString := err.Error()
			assert.Contains(t, errorString, tt.expectedType)
			assert.Contains(t, errorString, tt.expectedCode)
			assert.Contains(t, errorString, tt.expectedMessage)
		})
	}
}

// TestPredefinedSensorErrors tests the predefined sensor error variables
func TestPredefinedSensorErrors(t *testing.T) {
	tests := []struct {
		name     string
		error    *BusinessError
		code     string
		message  string
	}{
		{
			name:    "ErrSensorNotFound",
			error:   ErrSensorNotFound,
			code:    "SENSOR_NOT_FOUND",
			message: "sensor not found",
		},
		{
			name:    "ErrSensorAlreadyExists",
			error:   ErrSensorAlreadyExists,
			code:    "SENSOR_ALREADY_EXISTS",
			message: "sensor already exists",
		},
		{
			name:    "ErrSensorInactive",
			error:   ErrSensorInactive,
			code:    "SENSOR_INACTIVE",
			message: "sensor is inactive",
		},
		{
			name:    "ErrSensorPermissionDenied",
			error:   ErrSensorPermissionDenied,
			code:    "SENSOR_PERMISSION_DENIED",
			message: "permission denied to access sensor",
		},
		{
			name:    "ErrLocationOutOfBounds",
			error:   ErrLocationOutOfBounds,
			code:    "LOCATION_OUT_OF_BOUNDS",
			message: "location is out of allowed bounds",
		},
		{
			name:    "ErrConcurrentModification",
			error:   ErrConcurrentModification,
			code:    "CONCURRENT_MODIFICATION",
			message: "sensor was modified by another request",
		},
		{
			name:    "ErrQuotaExceeded",
			error:   ErrQuotaExceeded,
			code:    "QUOTA_EXCEEDED",
			message: "sensor quota exceeded for owner",
		},
		{
			name:    "ErrOperationNotAllowed",
			error:   ErrOperationNotAllowed,
			code:    "OPERATION_NOT_ALLOWED",
			message: "operation not allowed for current sensor state",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.NotNil(t, tt.error)
			assert.Equal(t, tt.code, tt.error.Code)
			assert.Equal(t, tt.message, tt.error.Message)
			assert.Equal(t, "BUSINESS", tt.error.Type)
			
			// Verify the error implements the error interface properly
			errorString := tt.error.Error()
			assert.Contains(t, errorString, "BUSINESS")
			assert.Contains(t, errorString, tt.code)
			assert.Contains(t, errorString, tt.message)
		})
	}
}

// TestBusinessErrorImplementsError verifies BusinessError implements error interface
func TestBusinessErrorImplementsError(t *testing.T) {
	tests := []struct {
		name  string
		error *BusinessError
	}{
		{
			name:  "validation error implements error",
			error: NewValidationError("test validation"),
		},
		{
			name:  "business error implements error",
			error: NewBusinessError("TEST_CODE", "test message"),
		},
		{
			name:  "generic error implements error",
			error: NewGenericError("GENERIC_CODE", "generic message"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Verify it can be used as error interface
			var err error = tt.error
			assert.NotNil(t, err)
			
			// Verify Error() method returns non-empty string
			errorString := err.Error()
			assert.NotEmpty(t, errorString)
			assert.True(t, len(errorString) > 0)
		})
	}
}

// TestErrorFormatConsistency verifies all error types follow consistent formatting
func TestErrorFormatConsistency(t *testing.T) {
	tests := []struct {
		name     string
		error    *BusinessError
		hasType  string
		hasCode  string
		hasMsg   string
	}{
		{
			name:    "validation error format",
			error:   NewValidationError("test message"),
			hasType: "VALIDATION",
			hasCode: "VALIDATION_ERROR", 
			hasMsg:  "test message",
		},
		{
			name:    "business error format",
			error:   NewBusinessError("TEST_BUSINESS", "business message"),
			hasType: "BUSINESS",
			hasCode: "TEST_BUSINESS",
			hasMsg:  "business message",
		},
		{
			name:    "generic error format",
			error:   NewGenericError("TEST_GENERIC", "generic message"),
			hasType: "GENERIC",
			hasCode: "TEST_GENERIC",
			hasMsg:  "generic message",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			errorString := tt.error.Error()
			
			// Verify format: [TYPE] CODE: MESSAGE
			assert.True(t, strings.HasPrefix(errorString, "["+tt.hasType+"]"))
			assert.Contains(t, errorString, tt.hasCode)
			assert.Contains(t, errorString, tt.hasMsg)
			
			// Verify structure with regex-like checks
			parts := strings.Split(errorString, ": ")
			assert.GreaterOrEqual(t, len(parts), 2, "Error should have TYPE] CODE: MESSAGE format")
		})
	}
}
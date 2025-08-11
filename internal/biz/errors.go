package biz

import "fmt"

// BusinessError represents domain-specific business logic errors
type BusinessError struct {
	Code    string
	Message string
	Type    string
}

func (e *BusinessError) Error() string {
	return fmt.Sprintf("[%s] %s: %s", e.Type, e.Code, e.Message)
}

// NewValidationError creates a new validation error
func NewValidationError(message string) *BusinessError {
	return &BusinessError{
		Code:    "VALIDATION_ERROR",
		Message: message,
		Type:    "VALIDATION",
	}
}

// NewBusinessError creates a new business logic error
func NewBusinessError(code, message string) *BusinessError {
	return &BusinessError{
		Code:    code,
		Message: message,
		Type:    "BUSINESS",
	}
}

// NewGenericError creates a new generic system error
func NewGenericError(code, message string) *BusinessError {
	return &BusinessError{
		Code:    code,
		Message: message,
		Type:    "GENERIC",
	}
}

// Common business errors
var (
	ErrSensorNotFound          = NewBusinessError("SENSOR_NOT_FOUND", "sensor not found")
	ErrSensorAlreadyExists     = NewBusinessError("SENSOR_ALREADY_EXISTS", "sensor already exists")
	ErrSensorInactive          = NewBusinessError("SENSOR_INACTIVE", "sensor is inactive")
	ErrSensorPermissionDenied  = NewBusinessError("SENSOR_PERMISSION_DENIED", "permission denied to access sensor")
	ErrLocationOutOfBounds     = NewBusinessError("LOCATION_OUT_OF_BOUNDS", "location is out of allowed bounds")
	ErrConcurrentModification  = NewBusinessError("CONCURRENT_MODIFICATION", "sensor was modified by another request")
	ErrQuotaExceeded          = NewBusinessError("QUOTA_EXCEEDED", "sensor quota exceeded for owner")
	ErrOperationNotAllowed    = NewBusinessError("OPERATION_NOT_ALLOWED", "operation not allowed for current sensor state")
)
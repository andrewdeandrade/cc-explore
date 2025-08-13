package errors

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

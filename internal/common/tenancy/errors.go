package tenancy

import "errors"

// Tenancy-related errors
var (
	// ErrTenancyRequired is returned when tenancy is missing from context
	ErrTenancyRequired = errors.New("tenancy is required for all requests")

	// ErrTenancyInvalid is returned when tenancy format is invalid
	ErrTenancyInvalid = errors.New("tenancy format is invalid")

	// ErrTestNameInvalid is returned when test name format is invalid
	ErrTestNameInvalid = errors.New("test name format is invalid")
)

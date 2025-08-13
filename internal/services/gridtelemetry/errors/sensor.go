package errors

// Common business errors for sensor operations
var (
	ErrSensorNotFound         = NewBusinessError("SENSOR_NOT_FOUND", "sensor not found")
	ErrSensorAlreadyExists    = NewBusinessError("SENSOR_ALREADY_EXISTS", "sensor already exists")
	ErrSensorInactive         = NewBusinessError("SENSOR_INACTIVE", "sensor is inactive")
	ErrSensorPermissionDenied = NewBusinessError("SENSOR_PERMISSION_DENIED", "permission denied to access sensor")
	ErrLocationOutOfBounds    = NewBusinessError("LOCATION_OUT_OF_BOUNDS", "location is out of allowed bounds")
	ErrConcurrentModification = NewBusinessError("CONCURRENT_MODIFICATION", "sensor was modified by another request")
	ErrQuotaExceeded          = NewBusinessError("QUOTA_EXCEEDED", "sensor quota exceeded for owner")
	ErrOperationNotAllowed    = NewBusinessError("OPERATION_NOT_ALLOWED", "operation not allowed for current sensor state")
)

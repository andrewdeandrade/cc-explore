package shared

import (
	"context"
	"errors"
	"strings"

	"github.com/jonboulle/clockwork"
	"google.golang.org/protobuf/types/known/timestamppb"

	pb "github.com/andrewdeandrade/gridtelemetry/api/v1/proto"
	"github.com/andrewdeandrade/gridtelemetry/internal/services/gridtelemetry/entities/sensor"
	griderrors "github.com/andrewdeandrade/gridtelemetry/internal/services/gridtelemetry/errors"
)

// contextKey is a custom type for context keys to avoid collisions
type contextKey string

// requestIDContextKey is the key for request ID in context
const requestIDContextKey contextKey = "request_id"

// convertSensorToProto converts business sensor to protobuf sensor
func convertSensorToProto(sensorEntity *sensor.Sensor) *pb.Sensor {
	pbSensor := &pb.Sensor{
		Id:              sensorEntity.ID,
		Name:            sensorEntity.Name,
		Description:     sensorEntity.Description,
		Type:            pb.SensorType(sensorEntity.Type),
		Status:          pb.SensorStatus(sensorEntity.Status),
		CreatedAt:       timestamppb.New(sensorEntity.CreatedAt),
		UpdatedAt:       timestamppb.New(sensorEntity.UpdatedAt),
		LastSeen:        timestamppb.New(sensorEntity.LastSeen),
		Metadata:        sensorEntity.Metadata,
		BatteryLevel:    sensorEntity.BatteryLevel,
		FirmwareVersion: sensorEntity.FirmwareVersion,
		OwnerId:         sensorEntity.OwnerID,
	}

	if sensorEntity.Location != nil {
		pbSensor.Location = &pb.Coordinates{
			Latitude:  sensorEntity.Location.Latitude,
			Longitude: sensorEntity.Location.Longitude,
			Altitude:  sensorEntity.Location.Altitude,
		}
	}

	return pbSensor
}

// ConvertErrorToResponse converts business error to protobuf error response
func ConvertErrorToResponse(err error, clock clockwork.Clock) *pb.ErrorResponse {
	return convertErrorToResponseWithContext(context.Background(), err, clock)
}

// convertErrorToResponseWithContext converts business error to protobuf error response with context
func convertErrorToResponseWithContext(ctx context.Context, err error, clock clockwork.Clock) *pb.ErrorResponse {
	if err == nil {
		return nil
	}

	// Extract request ID from context if available
	requestID := extractRequestID(ctx)

	// Determine error type and code based on error
	errorType, errorCode := classifyError(err)

	return &pb.ErrorResponse{
		Errors: []*pb.ErrorDetail{
			{
				Type:    errorType,
				Code:    errorCode,
				Message: err.Error(),
			},
		},
		RequestId: requestID,
		Timestamp: clock.Now().Unix(),
	}
}

// extractRequestID extracts request ID from context
func extractRequestID(ctx context.Context) string {
	// Try to get request ID from context using typed key
	if requestID, ok := ctx.Value(requestIDContextKey).(string); ok {
		return requestID
	}

	// Generate a basic request ID if not found
	return generateBasicRequestID()
}

// generateBasicRequestID generates a simple request ID
func generateBasicRequestID() string {
	// Simple timestamp-based ID (in production, use proper UUID)
	return "req-" + clockwork.NewRealClock().Now().Format("20060102150405")
}

// classifyError determines the error type and code based on the error
func classifyError(err error) (pb.ErrorType, string) {
	if err == nil {
		return pb.ErrorType_ERROR_TYPE_GENERIC, "UNKNOWN"
	}

	// Check for specific business errors
	var bizErr *griderrors.BusinessError
	if errors.As(err, &bizErr) {
		switch bizErr.Type {
		case "VALIDATION":
			return pb.ErrorType_ERROR_TYPE_VALIDATION, bizErr.Code
		case "BUSINESS":
			return pb.ErrorType_ERROR_TYPE_BUSINESS, bizErr.Code
		case "GENERIC":
			return pb.ErrorType_ERROR_TYPE_GENERIC, bizErr.Code
		default:
			return pb.ErrorType_ERROR_TYPE_GENERIC, bizErr.Code
		}
	}

	// Check error message for common patterns as fallback
	errMsg := err.Error()
	switch {
	case contains(errMsg, "not found", "does not exist"):
		return pb.ErrorType_ERROR_TYPE_BUSINESS, "NOT_FOUND"
	case contains(errMsg, "already exists", "duplicate", "conflict"):
		return pb.ErrorType_ERROR_TYPE_BUSINESS, "RESOURCE_CONFLICT"
	case contains(errMsg, "invalid", "validation", "format"):
		return pb.ErrorType_ERROR_TYPE_VALIDATION, "VALIDATION_FAILED"
	case contains(errMsg, "permission", "unauthorized", "forbidden"):
		return pb.ErrorType_ERROR_TYPE_BUSINESS, "ACCESS_DENIED"
	default:
		return pb.ErrorType_ERROR_TYPE_GENERIC, "INTERNAL_ERROR"
	}
}

// contains checks if any of the substrings are contained in the main string (case insensitive)
func contains(str string, substrings ...string) bool {
	lowerStr := strings.ToLower(str)
	for _, sub := range substrings {
		if strings.Contains(lowerStr, strings.ToLower(sub)) {
			return true
		}
	}
	return false
}

// convertStatusesToBiz converts protobuf statuses to business statuses
func convertStatusesToBiz(statuses []pb.SensorStatus) []sensor.SensorStatus {
	if len(statuses) == 0 {
		return nil
	}

	result := make([]sensor.SensorStatus, len(statuses))
	for i, status := range statuses {
		result[i] = sensor.SensorStatus(status)
	}
	return result
}

// convertTypesToBiz converts protobuf types to business types
func convertTypesToBiz(sensorTypes []pb.SensorType) []sensor.SensorType {
	if len(sensorTypes) == 0 {
		return nil
	}

	result := make([]sensor.SensorType, len(sensorTypes))
	for i, sensorType := range sensorTypes {
		result[i] = sensor.SensorType(sensorType)
	}
	return result
}

// Helper functions for pointer conversion
func stringPointer(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func float64Pointer(f float64) *float64 {
	if f == 0 {
		return nil
	}
	return &f
}

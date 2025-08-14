package shared

import (
	"errors"
	"testing"
	"time"

	"github.com/jonboulle/clockwork"
	"github.com/stretchr/testify/assert"

	pb "github.com/andrewdeandrade/gridtelemetry/api/v1/proto"
	griderrors "github.com/andrewdeandrade/gridtelemetry/internal/services/gridtelemetry/errors"
)

func TestConvertErrorToResponse(t *testing.T) {
	fixedTime := time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC)
	mockClock := clockwork.NewFakeClockAt(fixedTime)

	tests := []struct {
		name     string
		err      error
		expected *pb.ErrorResponse
	}{
		{
			name:     "nil error",
			err:      nil,
			expected: nil,
		},
		{
			name: "business validation error",
			err:  griderrors.NewValidationError("INVALID_INPUT"),
			expected: &pb.ErrorResponse{
				Errors: []*pb.ErrorDetail{
					{
						Type:    pb.ErrorType_ERROR_TYPE_VALIDATION,
						Code:    "VALIDATION_ERROR",
						Message: "[VALIDATION] VALIDATION_ERROR: INVALID_INPUT",
					},
				},
				Timestamp: fixedTime.Unix(),
			},
		},
		{
			name: "business error",
			err:  griderrors.NewBusinessError("SENSOR_NOT_FOUND", "sensor not found"),
			expected: &pb.ErrorResponse{
				Errors: []*pb.ErrorDetail{
					{
						Type:    pb.ErrorType_ERROR_TYPE_BUSINESS,
						Code:    "SENSOR_NOT_FOUND",
						Message: "[BUSINESS] SENSOR_NOT_FOUND: sensor not found",
					},
				},
				Timestamp: fixedTime.Unix(),
			},
		},
		{
			name: "generic error",
			err:  griderrors.NewGenericError("INTERNAL_ERROR", "internal server error"),
			expected: &pb.ErrorResponse{
				Errors: []*pb.ErrorDetail{
					{
						Type:    pb.ErrorType_ERROR_TYPE_GENERIC,
						Code:    "INTERNAL_ERROR",
						Message: "[GENERIC] INTERNAL_ERROR: internal server error",
					},
				},
				Timestamp: fixedTime.Unix(),
			},
		},
		{
			name: "standard error - not found pattern",
			err:  errors.New("resource not found"),
			expected: &pb.ErrorResponse{
				Errors: []*pb.ErrorDetail{
					{
						Type:    pb.ErrorType_ERROR_TYPE_BUSINESS,
						Code:    "NOT_FOUND",
						Message: "resource not found",
					},
				},
				Timestamp: fixedTime.Unix(),
			},
		},
		{
			name: "standard error - does not exist pattern",
			err:  errors.New("user does not exist"),
			expected: &pb.ErrorResponse{
				Errors: []*pb.ErrorDetail{
					{
						Type:    pb.ErrorType_ERROR_TYPE_BUSINESS,
						Code:    "NOT_FOUND",
						Message: "user does not exist",
					},
				},
				Timestamp: fixedTime.Unix(),
			},
		},
		{
			name: "standard error - already exists pattern",
			err:  errors.New("resource already exists"),
			expected: &pb.ErrorResponse{
				Errors: []*pb.ErrorDetail{
					{
						Type:    pb.ErrorType_ERROR_TYPE_BUSINESS,
						Code:    "RESOURCE_CONFLICT",
						Message: "resource already exists",
					},
				},
				Timestamp: fixedTime.Unix(),
			},
		},
		{
			name: "standard error - duplicate pattern",
			err:  errors.New("duplicate entry found"),
			expected: &pb.ErrorResponse{
				Errors: []*pb.ErrorDetail{
					{
						Type:    pb.ErrorType_ERROR_TYPE_BUSINESS,
						Code:    "RESOURCE_CONFLICT",
						Message: "duplicate entry found",
					},
				},
				Timestamp: fixedTime.Unix(),
			},
		},
		{
			name: "standard error - conflict pattern",
			err:  errors.New("resource conflict detected"),
			expected: &pb.ErrorResponse{
				Errors: []*pb.ErrorDetail{
					{
						Type:    pb.ErrorType_ERROR_TYPE_BUSINESS,
						Code:    "RESOURCE_CONFLICT",
						Message: "resource conflict detected",
					},
				},
				Timestamp: fixedTime.Unix(),
			},
		},
		{
			name: "standard error - invalid pattern",
			err:  errors.New("invalid input provided"),
			expected: &pb.ErrorResponse{
				Errors: []*pb.ErrorDetail{
					{
						Type:    pb.ErrorType_ERROR_TYPE_VALIDATION,
						Code:    "VALIDATION_FAILED",
						Message: "invalid input provided",
					},
				},
				Timestamp: fixedTime.Unix(),
			},
		},
		{
			name: "standard error - validation pattern",
			err:  errors.New("validation failed for field"),
			expected: &pb.ErrorResponse{
				Errors: []*pb.ErrorDetail{
					{
						Type:    pb.ErrorType_ERROR_TYPE_VALIDATION,
						Code:    "VALIDATION_FAILED",
						Message: "validation failed for field",
					},
				},
				Timestamp: fixedTime.Unix(),
			},
		},
		{
			name: "standard error - format pattern",
			err:  errors.New("invalid format specified"),
			expected: &pb.ErrorResponse{
				Errors: []*pb.ErrorDetail{
					{
						Type:    pb.ErrorType_ERROR_TYPE_VALIDATION,
						Code:    "VALIDATION_FAILED",
						Message: "invalid format specified",
					},
				},
				Timestamp: fixedTime.Unix(),
			},
		},
		{
			name: "standard error - permission pattern",
			err:  errors.New("permission denied"),
			expected: &pb.ErrorResponse{
				Errors: []*pb.ErrorDetail{
					{
						Type:    pb.ErrorType_ERROR_TYPE_BUSINESS,
						Code:    "ACCESS_DENIED",
						Message: "permission denied",
					},
				},
				Timestamp: fixedTime.Unix(),
			},
		},
		{
			name: "standard error - unauthorized pattern",
			err:  errors.New("unauthorized access attempt"),
			expected: &pb.ErrorResponse{
				Errors: []*pb.ErrorDetail{
					{
						Type:    pb.ErrorType_ERROR_TYPE_BUSINESS,
						Code:    "ACCESS_DENIED",
						Message: "unauthorized access attempt",
					},
				},
				Timestamp: fixedTime.Unix(),
			},
		},
		{
			name: "standard error - forbidden pattern",
			err:  errors.New("forbidden operation"),
			expected: &pb.ErrorResponse{
				Errors: []*pb.ErrorDetail{
					{
						Type:    pb.ErrorType_ERROR_TYPE_BUSINESS,
						Code:    "ACCESS_DENIED",
						Message: "forbidden operation",
					},
				},
				Timestamp: fixedTime.Unix(),
			},
		},
		{
			name: "standard error - generic fallback",
			err:  errors.New("unexpected system failure"),
			expected: &pb.ErrorResponse{
				Errors: []*pb.ErrorDetail{
					{
						Type:    pb.ErrorType_ERROR_TYPE_GENERIC,
						Code:    "INTERNAL_ERROR",
						Message: "unexpected system failure",
					},
				},
				Timestamp: fixedTime.Unix(),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ConvertErrorToResponse(tt.err, mockClock)

			if tt.expected == nil {
				assert.Nil(t, result)
				return
			}

			assert.NotNil(t, result)
			assert.Len(t, result.Errors, 1)
			assert.Equal(t, tt.expected.Errors[0].Type, result.Errors[0].Type)
			assert.Equal(t, tt.expected.Errors[0].Code, result.Errors[0].Code)
			assert.Equal(t, tt.expected.Errors[0].Message, result.Errors[0].Message)
			assert.Equal(t, tt.expected.Timestamp, result.Timestamp)
			// Request ID will be generated by generateBasicRequestID, so just check it's not empty and has correct format
			assert.NotEmpty(t, result.RequestId)
			assert.Contains(t, result.RequestId, "req-")
		})
	}
}

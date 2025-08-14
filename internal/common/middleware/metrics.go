// Package middleware provides common middleware implementations for GridTelemetry services.
// It includes metrics collection middleware for HTTP and gRPC transport layers.
package middleware

import (
	"context"
	"errors"
	"strconv"
	"time"

	kratoserrors "github.com/go-kratos/kratos/v2/errors"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/middleware"
	"github.com/go-kratos/kratos/v2/transport"
	kratoshttp "github.com/go-kratos/kratos/v2/transport/http"

	"github.com/andrewdeandrade/gridtelemetry/internal/common/metrics"
	businesserrors "github.com/andrewdeandrade/gridtelemetry/internal/services/gridtelemetry/errors"
)

const (
	unknownValue = "unknown"
)

// MetricsMiddleware creates middleware for collecting HTTP and gRPC metrics
type MetricsMiddleware struct {
	metrics metrics.Metrics
	logger  *log.Helper
}

// NewMetricsMiddleware creates a new metrics middleware instance
func NewMetricsMiddleware(m metrics.Metrics, logger log.Logger) *MetricsMiddleware {
	return &MetricsMiddleware{
		metrics: m,
		logger:  log.NewHelper(logger),
	}
}

// Server returns middleware function for collecting server-side metrics
func (mm *MetricsMiddleware) Server() middleware.Middleware {
	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req interface{}) (interface{}, error) {
			var (
				method   string
				endpoint string
			)

			startTime := time.Now()

			// Extract transport information
			if info, ok := transport.FromServerContext(ctx); ok {
				switch info.Kind() {
				case transport.KindHTTP:
					// For HTTP requests, extract method and route
					if httpInfo, ok := info.(kratoshttp.Transporter); ok {
						method = httpInfo.Request().Method
						endpoint = httpInfo.Request().URL.Path

						// Try to get the route pattern if available
						if route := extractHTTPRoute(ctx); route != "" {
							endpoint = route
						}
					}
				case transport.KindGRPC:
					// For gRPC requests, extract service and method
					method = "POST" // gRPC always uses POST
					endpoint = info.Operation()

					// Convert /package.Service/Method to service.method format
					if service, methodName := metrics.ExtractGRPCMethod(endpoint); service != unknownValue {
						endpoint = service + "." + methodName
					}
				}
			}

			// Default values if extraction fails
			if method == "" {
				method = "UNKNOWN"
			}
			if endpoint == "" {
				endpoint = "unknown"
			}

			// Execute the handler
			reply, err := handler(ctx, req)

			// Calculate duration
			duration := time.Since(startTime).Seconds()

			// Collect metrics
			statusCode := getStatusCode(err)
			mm.metrics.IncrementRequests(method, endpoint, statusCode)

			if err != nil {
				// Error occurred
				errorType := getErrorType(err)
				mm.metrics.IncrementErrors(method, endpoint, errorType)
			}

			// Always record duration
			mm.metrics.ObserveRequestDuration(method, endpoint, duration)

			return reply, err
		}
	}
}

// extractHTTPRoute attempts to extract the route template from HTTP context
func extractHTTPRoute(ctx context.Context) string {
	// This is a placeholder - Kratos may provide route info in context
	// For now, we'll use the URL path as-is
	return ""
}

// getStatusCode extracts HTTP status code from error
func getStatusCode(err error) string {
	if err == nil {
		return "200"
	}

	// Check if it's a Kratos error with HTTP status code
	if se := kratoserrors.FromError(err); se != nil {
		return strconv.Itoa(int(se.Code))
	}

	// Check if it's a business error
	var be *businesserrors.BusinessError
	if errors.As(err, &be) {
		switch be.Type {
		case "VALIDATION":
			return "400" // Bad Request
		case "BUSINESS":
			return "422" // Unprocessable Entity
		default:
			return "500" // Internal Server Error
		}
	}

	// Default to internal server error
	return "500"
}

// getErrorType categorizes the error type for metrics
func getErrorType(err error) string {
	if err == nil {
		return ""
	}

	// Check if it's a Kratos error
	if se := kratoserrors.FromError(err); se != nil {
		code := int(se.Code)
		return metrics.GetHTTPErrorType(code)
	}

	// Check if it's a business error
	var be *businesserrors.BusinessError
	if errors.As(err, &be) {
		switch be.Type {
		case "VALIDATION":
			return "validation_error"
		case "BUSINESS":
			return "business_error"
		default:
			return "server_error"
		}
	}

	// Default classification
	return "server_error"
}

// Client returns middleware function for collecting client-side metrics
func (mm *MetricsMiddleware) Client() middleware.Middleware {
	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req interface{}) (interface{}, error) {
			var (
				method   string
				endpoint string
			)

			startTime := time.Now()

			// Extract transport information for outgoing requests
			if info, ok := transport.FromClientContext(ctx); ok {
				switch info.Kind() {
				case transport.KindHTTP:
					if httpInfo, ok := info.(kratoshttp.Transporter); ok {
						method = httpInfo.Request().Method
						endpoint = httpInfo.Request().URL.Path
					}
				case transport.KindGRPC:
					method = "POST"
					endpoint = info.Operation()

					if service, methodName := metrics.ExtractGRPCMethod(endpoint); service != unknownValue {
						endpoint = service + "." + methodName
					}
				}
			}

			if method == "" {
				method = "UNKNOWN"
			}
			if endpoint == "" {
				endpoint = "unknown"
			}

			// Execute the handler
			reply, err := handler(ctx, req)

			// Calculate duration
			duration := time.Since(startTime).Seconds()

			// Collect client metrics (prefix with 'client_' to distinguish)
			clientEndpoint := "client_" + endpoint

			statusCode := getStatusCode(err)
			mm.metrics.IncrementRequests(method, clientEndpoint, statusCode)

			if err != nil {
				errorType := getErrorType(err)
				mm.metrics.IncrementErrors(method, clientEndpoint, errorType)
			}

			mm.metrics.ObserveRequestDuration(method, clientEndpoint, duration)

			return reply, err
		}
	}
}

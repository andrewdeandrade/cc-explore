// Package middleware provides common middleware implementations for GridTelemetry services.
// It includes metrics collection middleware for HTTP and gRPC transport layers.
package middleware

import (
	"context"
	"errors"
	"net/http"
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
	unknownValue  = "unknown"
	unknownMethod = "UNKNOWN"
	grpcMethod    = "POST"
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
			startTime := time.Now()

			method, endpoint := mm.extractServerTransportInfo(ctx)

			// Execute the handler
			reply, err := handler(ctx, req)

			// Record metrics
			mm.recordServerMetrics(method, endpoint, time.Since(startTime).Seconds(), err)

			return reply, err
		}
	}
}

// extractServerTransportInfo extracts method and endpoint from server context
func (mm *MetricsMiddleware) extractServerTransportInfo(ctx context.Context) (string, string) {
	info, ok := transport.FromServerContext(ctx)
	if !ok {
		return unknownMethod, unknownValue
	}

	switch info.Kind() {
	case transport.KindHTTP:
		return mm.extractHTTPInfo(ctx, info)
	case transport.KindGRPC:
		return mm.extractGRPCInfo(info)
	default:
		return unknownMethod, unknownValue
	}
}

// extractHTTPInfo extracts HTTP method and endpoint
func (mm *MetricsMiddleware) extractHTTPInfo(ctx context.Context, info transport.Transporter) (string, string) {
	httpInfo, ok := info.(kratoshttp.Transporter)
	if !ok {
		return unknownMethod, unknownValue
	}

	method := httpInfo.Request().Method
	endpoint := httpInfo.Request().URL.Path

	// Try to get the route pattern if available
	if route := extractHTTPRoute(ctx); route != "" {
		endpoint = route
	}

	return method, endpoint
}

// extractGRPCInfo extracts gRPC method and endpoint
func (mm *MetricsMiddleware) extractGRPCInfo(info transport.Transporter) (string, string) {
	endpoint := info.Operation()

	// Convert /package.Service/Method to service.method format
	if service, methodName := metrics.ExtractGRPCMethod(endpoint); service != unknownValue {
		endpoint = service + "." + methodName
	}

	return grpcMethod, endpoint
}

// recordServerMetrics records all server-side metrics
func (mm *MetricsMiddleware) recordServerMetrics(method, endpoint string, duration float64, err error) {
	statusCode := getStatusCode(err)
	mm.metrics.IncrementRequests(method, endpoint, statusCode)

	if err != nil {
		errorType := getErrorType(err)
		mm.metrics.IncrementErrors(method, endpoint, errorType)
	}

	mm.metrics.ObserveRequestDuration(method, endpoint, duration)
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
		return strconv.Itoa(http.StatusOK)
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
			return strconv.Itoa(http.StatusBadRequest)
		case "BUSINESS":
			return strconv.Itoa(http.StatusUnprocessableEntity)
		default:
			return strconv.Itoa(http.StatusInternalServerError)
		}
	}

	// Default to internal server error
	return strconv.Itoa(http.StatusInternalServerError)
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
			startTime := time.Now()

			method, endpoint := mm.extractClientTransportInfo(ctx)

			// Execute the handler
			reply, err := handler(ctx, req)

			// Record client metrics with prefix
			clientEndpoint := "client_" + endpoint
			mm.recordServerMetrics(method, clientEndpoint, time.Since(startTime).Seconds(), err)

			return reply, err
		}
	}
}

// extractClientTransportInfo extracts method and endpoint from client context
func (mm *MetricsMiddleware) extractClientTransportInfo(ctx context.Context) (string, string) {
	info, ok := transport.FromClientContext(ctx)
	if !ok {
		return unknownMethod, unknownValue
	}

	switch info.Kind() {
	case transport.KindHTTP:
		return mm.extractClientHTTPInfo(info)
	case transport.KindGRPC:
		return mm.extractGRPCInfo(info)
	default:
		return unknownMethod, unknownValue
	}
}

// extractClientHTTPInfo extracts HTTP method and endpoint for client requests
func (mm *MetricsMiddleware) extractClientHTTPInfo(info transport.Transporter) (string, string) {
	httpInfo, ok := info.(kratoshttp.Transporter)
	if !ok {
		return unknownMethod, unknownValue
	}

	method := httpInfo.Request().Method
	endpoint := httpInfo.Request().URL.Path

	return method, endpoint
}

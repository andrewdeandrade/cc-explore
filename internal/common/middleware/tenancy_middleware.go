package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/andrewdeandrade/gridtelemetry/internal/common/tenancy"
	kratoserrors "github.com/go-kratos/kratos/v2/errors"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/middleware"
	"github.com/go-kratos/kratos/v2/transport"
)

// TenancyMiddleware ensures all requests have valid tenancy context
func TenancyMiddleware(logger log.Logger) middleware.Middleware {
	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req interface{}) (interface{}, error) {
			// Skip tenancy validation for health checks and system endpoints
			if isSystemEndpoint(ctx) {
				return handler(ctx, req)
			}

			// Extract and validate tenancy from context
			ctx, err := extractAndValidateTenancy(ctx, logger)
			if err != nil {
				log.Context(ctx).Errorw(
					"tenancy_validation_failed",
					"error", err,
					"endpoint", getEndpointInfo(ctx),
				)
				return nil, err
			}

			return handler(ctx, req)
		}
	}
}

// extractAndValidateTenancy extracts tenancy from transport context and validates it
func extractAndValidateTenancy(ctx context.Context, logger log.Logger) (context.Context, error) {
	// Get transport info
	tr, ok := transport.FromServerContext(ctx)
	if !ok {
		return ctx, kratoserrors.InternalServer("TRANSPORT_ERROR", "Transport context not found")
	}

	var extractedCtx context.Context
	var err error

	// Handle different transport types
	switch tr.Kind() {
	case transport.KindHTTP:
		// Extract from HTTP headers
		if httpTransport, ok := tr.(interface {
			RequestHeader() http.Header
		}); ok {
			header := httpTransport.RequestHeader()
			extractedCtx, err = extractTenancyFromHTTP(ctx, header)
		} else {
			return ctx, kratoserrors.InternalServer("HTTP_TRANSPORT_ERROR", "Failed to get HTTP headers")
		}
	case transport.KindGRPC:
		// Extract from gRPC metadata
		extractedCtx, err = extractTenancyFromGRPC(ctx)
	default:
		return ctx, kratoserrors.BadRequest("UNSUPPORTED_TRANSPORT", "Unsupported transport type")
	}

	if err != nil {
		return ctx, err
	}

	// Validate that tenancy is present and valid
	tenancyID, err := tenancy.RequiredTenancyFromContext(extractedCtx)
	if err != nil {
		// Return a proper HTTP 400 BadRequest error with descriptive message
		return ctx, kratoserrors.BadRequest("TENANCY_REQUIRED", "Tenancy context is required for this endpoint. Please provide valid tenancy information in the request headers.")
	}

	// Log tenancy information for observability
	log.Context(extractedCtx).Infow(
		"request_tenancy_validated",
		"tenancy", tenancyID,
		"tenancy_type", tenancy.GetTenancyType(tenancyID),
		"transport", tr.Kind().String(),
		"endpoint", getEndpointInfo(extractedCtx),
	)

	return extractedCtx, nil
}

// extractTenancyFromHTTP extracts tenancy context from HTTP headers using W3C Baggage
func extractTenancyFromHTTP(ctx context.Context, header http.Header) (context.Context, error) {
	propagator := tenancy.NewTenancyPropagator()
	return propagator.ExtractHTTP(ctx, header), nil
}

// extractTenancyFromGRPC extracts tenancy context from gRPC metadata
func extractTenancyFromGRPC(ctx context.Context) (context.Context, error) {
	propagator := tenancy.NewTenancyPropagator()
	return propagator.ExtractGRPC(ctx), nil
}

// isSystemEndpoint checks if the request is for a system endpoint that doesn't require tenancy
func isSystemEndpoint(ctx context.Context) bool {
	endpoint := getEndpointInfo(ctx)

	systemEndpoints := []string{
		"/health",
		"/readiness",
		"/liveness",
		"/metrics",
		"/debug",
		"/status",
	}

	for _, sysEndpoint := range systemEndpoints {
		if strings.HasPrefix(endpoint, sysEndpoint) {
			return true
		}
	}

	return false
}

// getEndpointInfo gets endpoint information from context for logging
func getEndpointInfo(ctx context.Context) string {
	if tr, ok := transport.FromServerContext(ctx); ok {
		switch tr.Kind() {
		case transport.KindHTTP:
			if httpTransport, ok := tr.(interface {
				Request() *http.Request
			}); ok {
				req := httpTransport.Request()
				return req.Method + " " + req.URL.Path
			}
		case transport.KindGRPC:
			// For gRPC, we can try to get operation from context
			if operation := getOperationFromContext(ctx); operation != "" {
				return "gRPC " + operation
			}
		}
	}
	return "unknown"
}

// getOperationFromContext attempts to get the gRPC operation name from context
func getOperationFromContext(ctx context.Context) string {
	// This is a helper that would need to be implemented based on how
	// your gRPC server sets operation names in context
	// For now, return empty string
	return ""
}

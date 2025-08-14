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
			log.Context(ctx).Infow("tenancy_middleware_started")

			// Skip tenancy validation for health checks and system endpoints
			if isSystemEndpoint(ctx) {
				log.Context(ctx).Infow("system_endpoint_skipped", "endpoint", getEndpointInfo(ctx))
				return handler(ctx, req)
			}

			// Extract and validate tenancy from context
			ctx, err := extractAndValidateTenancy(ctx)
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
func extractAndValidateTenancy(ctx context.Context) (context.Context, error) {
	// Get transport info
	tr, ok := transport.FromServerContext(ctx)
	if !ok {
		log.Context(ctx).Errorw("transport_context_missing")
		return ctx, kratoserrors.InternalServer("TRANSPORT_ERROR", "Transport context not found")
	}

	log.Context(ctx).Infow("tenancy_middleware_processing",
		"transport_kind", tr.Kind().String(),
		"endpoint", getEndpointInfo(ctx))

	var extractedCtx context.Context

	// Handle different transport types
	switch tr.Kind() {
	case transport.KindHTTP:
		// Extract HTTP headers from transport and use them for tenancy extraction
		headers := getHTTPHeadersFromTransport(tr)
		log.Context(ctx).Infow("http_headers_extracted",
			"baggage_header", headers.Get("baggage"),
			"headers_count", len(headers))
		extractedCtx = extractTenancyFromHTTP(ctx, headers)
	case transport.KindGRPC:
		// Extract from gRPC metadata
		extractedCtx = extractTenancyFromGRPC(ctx)
	default:
		return ctx, kratoserrors.BadRequest("UNSUPPORTED_TRANSPORT", "Unsupported transport type")
	}

	// Validate that tenancy is present and valid
	tenancyID, err := tenancy.RequiredTenancyFromContext(extractedCtx)
	if err != nil {
		log.Context(ctx).Errorw("tenancy_validation_failed",
			"error", err.Error(),
			"transport_kind", tr.Kind().String(),
			"endpoint", getEndpointInfo(ctx))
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
func extractTenancyFromHTTP(ctx context.Context, header http.Header) context.Context {
	propagator := tenancy.NewTenancyPropagator()
	return propagator.ExtractHTTP(ctx, header)
}

// extractTenancyFromGRPC extracts tenancy context from gRPC metadata
func extractTenancyFromGRPC(ctx context.Context) context.Context {
	propagator := tenancy.NewTenancyPropagator()
	return propagator.ExtractGRPC(ctx)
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
	tr, ok := transport.FromServerContext(ctx)
	if !ok {
		return "unknown"
	}

	switch tr.Kind() {
	case transport.KindHTTP:
		return getHTTPEndpointInfo(tr)
	case transport.KindGRPC:
		return getGRPCEndpointInfo(ctx)
	default:
		return "unknown"
	}
}

// getHTTPEndpointInfo extracts HTTP endpoint information
func getHTTPEndpointInfo(tr transport.Transporter) string {
	httpTransport, ok := tr.(interface {
		Request() *http.Request
	})
	if !ok {
		return "HTTP unknown"
	}

	req := httpTransport.Request()
	return req.Method + " " + req.URL.Path
}

// getGRPCEndpointInfo extracts gRPC endpoint information
func getGRPCEndpointInfo(ctx context.Context) string {
	if operation := getOperationFromContext(ctx); operation != "" {
		return "gRPC " + operation
	}
	return "gRPC unknown"
}

// getOperationFromContext attempts to get the gRPC operation name from context
func getOperationFromContext(ctx context.Context) string {
	info, ok := transport.FromServerContext(ctx)
	if !ok {
		return ""
	}
	return info.Operation()
}

// getHTTPHeadersFromTransport extracts HTTP headers from the Kratos HTTP transport
func getHTTPHeadersFromTransport(tr transport.Transporter) http.Header {
	// Use type assertion to get the HTTP request from the transport
	httpTransport, ok := tr.(interface {
		Request() *http.Request
	})
	if !ok {
		// Return empty headers if we can't access the request
		return http.Header{}
	}

	req := httpTransport.Request()
	if req == nil {
		return http.Header{}
	}

	return req.Header
}

// TenancyHTTPFilter creates an HTTP filter for tenancy validation with system endpoint exemption
// This is designed to work with Kratos HTTP server filters
func TenancyHTTPFilter(logger log.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(writer http.ResponseWriter, req *http.Request) {
			log.Context(req.Context()).Infow("tenancy_http_filter_started",
				"method", req.Method,
				"path", req.URL.Path)

			// Check if this is a system endpoint that doesn't require tenancy
			if isSystemEndpointHTTP(req.URL.Path) {
				log.Context(req.Context()).Infow("system_endpoint_skipped_http", "path", req.URL.Path)
				next.ServeHTTP(writer, req)
				return
			}

			// Extract tenancy from HTTP headers using our propagator
			propagator := tenancy.NewTenancyPropagator()
			ctx := propagator.ExtractHTTP(req.Context(), req.Header)

			// Validate tenancy
			tenancyID, err := tenancy.RequiredTenancyFromContext(ctx)
			if err != nil {
				log.Context(ctx).Errorw("tenancy_http_filter_validation_failed",
					"error", err.Error(),
					"method", req.Method,
					"path", req.URL.Path,
					"baggage_header", req.Header.Get("baggage"))

				// Return HTTP 400 error
				writer.Header().Set("Content-Type", "application/json")
				writer.WriteHeader(http.StatusBadRequest)
				_, _ = writer.Write([]byte(`{"error":"Tenancy context is required for this endpoint. Please provide valid tenancy information in the request headers."}`))
				return
			}

			// Log successful validation
			log.Context(ctx).Infow("tenancy_http_filter_validated",
				"tenancy", tenancyID,
				"tenancy_type", tenancy.GetTenancyType(tenancyID),
				"method", req.Method,
				"path", req.URL.Path)

			// Continue with the updated context
			next.ServeHTTP(writer, req.WithContext(ctx))
		})
	}
}

// isSystemEndpointHTTP checks if the HTTP path is for a system endpoint that doesn't require tenancy
func isSystemEndpointHTTP(path string) bool {
	systemEndpoints := []string{
		"/health",
		"/readiness",
		"/liveness",
		"/metrics",
		"/debug",
		"/status",
	}

	for _, sysEndpoint := range systemEndpoints {
		if strings.HasPrefix(path, sysEndpoint) {
			return true
		}
	}

	return false
}

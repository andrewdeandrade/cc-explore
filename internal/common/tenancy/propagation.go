package tenancy

import (
	"context"
	"net/http"

	"go.opentelemetry.io/otel/propagation"
	"google.golang.org/grpc/metadata"
)

// TenancyPropagator wraps OpenTelemetry propagation for tenancy context
type TenancyPropagator struct {
	propagator propagation.TextMapPropagator
}

// NewTenancyPropagator creates a new tenancy propagator using W3C Baggage
func NewTenancyPropagator() *TenancyPropagator {
	return &TenancyPropagator{
		propagator: propagation.NewCompositeTextMapPropagator(
			propagation.TraceContext{},
			propagation.Baggage{},
		),
	}
}

// InjectHTTP injects tenancy context into HTTP headers using W3C Baggage format
func (tp *TenancyPropagator) InjectHTTP(ctx context.Context, header http.Header) {
	tp.propagator.Inject(ctx, propagation.HeaderCarrier(header))
}

// ExtractHTTP extracts tenancy context from HTTP headers
func (tp *TenancyPropagator) ExtractHTTP(ctx context.Context, header http.Header) context.Context {
	return tp.propagator.Extract(ctx, propagation.HeaderCarrier(header))
}

// InjectGRPC injects tenancy context into gRPC metadata
func (tp *TenancyPropagator) InjectGRPC(ctx context.Context) context.Context {
	md := metadata.MD{}
	tp.propagator.Inject(ctx, MetadataCarrier(md))
	return metadata.NewOutgoingContext(ctx, md)
}

// ExtractGRPC extracts tenancy context from gRPC metadata
func (tp *TenancyPropagator) ExtractGRPC(ctx context.Context) context.Context {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return ctx
	}
	return tp.propagator.Extract(ctx, MetadataCarrier(md))
}

// MetadataCarrier implements TextMapCarrier for gRPC metadata
type MetadataCarrier metadata.MD

// Get retrieves a value from metadata
func (mc MetadataCarrier) Get(key string) string {
	values := metadata.MD(mc).Get(key)
	if len(values) == 0 {
		return ""
	}
	return values[0]
}

// Set sets a value in metadata
func (mc MetadataCarrier) Set(key, value string) {
	metadata.MD(mc).Set(key, value)
}

// Keys returns all keys in metadata
func (mc MetadataCarrier) Keys() []string {
	keys := make([]string, 0, len(mc))
	for key := range mc {
		keys = append(keys, key)
	}
	return keys
}

// ExtractTenancyFromRequest extracts tenancy from HTTP request using W3C Baggage
func ExtractTenancyFromRequest(r *http.Request) (string, error) {
	propagator := NewTenancyPropagator()
	ctx := propagator.ExtractHTTP(r.Context(), r.Header)
	return GetTenancy(ctx)
}

// ExtractTestNameFromRequest extracts test name from HTTP request using W3C Baggage
func ExtractTestNameFromRequest(r *http.Request) string {
	propagator := NewTenancyPropagator()
	ctx := propagator.ExtractHTTP(r.Context(), r.Header)
	testName, _ := GetTestName(ctx)
	return testName
}

// ExtractTenancyFromMetadata extracts tenancy from gRPC metadata
func ExtractTenancyFromMetadata(ctx context.Context) (string, error) {
	propagator := NewTenancyPropagator()
	extractedCtx := propagator.ExtractGRPC(ctx)
	return GetTenancy(extractedCtx)
}

// ExtractTestNameFromMetadata extracts test name from gRPC metadata
func ExtractTestNameFromMetadata(ctx context.Context) string {
	propagator := NewTenancyPropagator()
	extractedCtx := propagator.ExtractGRPC(ctx)
	testName, _ := GetTestName(extractedCtx)
	return testName
}

// CreateTenancyContext creates a context with both tenancy and test name
func CreateTenancyContext(ctx context.Context, tenancy, testName string) context.Context {
	// Add tenancy to context if provided
	if tenancy != "" {
		ctx = WithTenancy(ctx, tenancy)
	}

	// Add test name if provided
	if testName != "" {
		ctx = WithTestName(ctx, testName)
	}

	return ctx
}

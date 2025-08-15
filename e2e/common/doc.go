// Package common provides the end-to-end testing framework for GridTelemetry.
//
// This package implements a comprehensive testing infrastructure that validates
// the complete GridTelemetry system behavior using realistic sensor simulations
// and robust test doubles.
//
// # Testing Philosophy
//
// The E2E testing framework follows these principles:
//
//   - **Real Service Testing**: Tests run against the actual GridTelemetry service
//   - **Robust Fakes**: Complete sensor implementations, not simple mocks
//   - **Test Isolation**: Each test runs in isolated tenancy with fuzzing
//   - **Protocol Coverage**: Both gRPC and HTTP REST API validation
//   - **Realistic Scenarios**: Sensor behaviors mirror real-world usage patterns
//
// # Framework Architecture
//
//	┌──────────────────┐
//	│   Test Suites    │  ← Individual test packages
//	├──────────────────┤
//	│  Common Setup    │  ← Shared test infrastructure
//	├──────────────────┤
//	│ FakeSensor Client│  ← Realistic sensor simulation
//	├──────────────────┤
//	│ Config & Tenancy │  ← Test environment management
//	└──────────────────┘
//
// # Key Components
//
//   - setup.go: Common test setup and teardown infrastructure
//   - config/: Test environment configuration and endpoint management
//   - fake_sensor_client/: Complete sensor simulation framework
//
// # Test Environment Management
//
// The framework provides seamless test environment setup:
//
//   - **Service Discovery**: Automatic endpoint detection and configuration
//
//   - **Tenancy Isolation**: Each test runs in a unique tenant context
//
//   - **Resource Management**: Automatic cleanup of test resources
//
//   - **Timeout Handling**: Configurable timeouts for long-running operations
//
//     import "github.com/andrewdeandrade/gridtelemetry/e2e/common"
//
//     setup := common.NewTestSetup(t, 60*time.Second)
//     defer setup.Cleanup()
//
// # FakeSensor Testing Framework
//
// The FakeSensor framework provides complete sensor implementations:
//
//   - **Realistic Behavior**: Animal-based naming, realistic coordinates
//
//   - **Protocol Support**: Both HTTP REST and gRPC operations
//
//   - **State Management**: Thread-safe state tracking and history
//
//   - **Lifecycle Management**: Complete sensor lifecycle simulation
//
//   - **Audit Trail**: Detailed operation history for validation
//
//     sensor := fake_sensor_client.NewRandomFakeSensor(logger, client)
//     err := sensor.SelfRegisterGRPC(ctx)
//     err = sensor.VerifyData(ctx)
//
// # Test Isolation Mechanisms
//
//   - **Tenancy Isolation**: Each test runs in a unique tenant namespace
//   - **Fuzzing**: All test data is generated using fuzzing functions
//   - **Resource Cleanup**: Automatic cleanup prevents test interference
//   - **Parallel Execution**: Tests can run safely in parallel
//
// # Test Data Generation
//
// The framework uses comprehensive fuzzing for test data:
//
//   - **Sensor Names**: Realistic animal-based sensor names
//   - **Coordinates**: Valid geographic coordinates within realistic bounds
//   - **Metadata**: Randomized but valid sensor metadata
//   - **Tags**: Dynamic tag generation for categorization testing
//   - **UUIDs**: Proper UUIDv7 generation for time-ordered identifiers
//
// # Protocol-Aware Testing
//
// The framework handles protocol-specific behaviors:
//
//   - **gRPC Protocol**: High-performance binary protocol, ignores tags during registration
//   - **HTTP Protocol**: Web-friendly JSON protocol, preserves all data
//   - **Cross-Protocol Validation**: Ensures consistency across protocols
//   - **Error Handling**: Protocol-specific error response validation
//
// # Test Suite Organization
//
// Tests are organized by functional area:
//
//   - **sensor_lifecycle_grpc/**: gRPC protocol sensor management tests
//   - **sensor_lifecycle_http/**: HTTP REST API sensor management tests
//   - **spatial_queries/**: Geographic search and spatial query tests
//   - **error_scenarios/**: Error handling and edge case tests
//
// # Usage Examples
//
// Basic test setup:
//
//	func TestSensorOperations(t *testing.T) {
//	  setup := common.NewTestSetup(t, 60*time.Second)
//	  defer setup.Cleanup()
//
//	  sensor := fake_sensor_client.NewRandomFakeSensor(setup.Logger, setup.Client)
//	  err := sensor.SelfRegisterHTTP(setup.Ctx)
//	  require.NoError(t, err)
//	}
//
// Parallel sensor testing:
//
//	func TestMultipleSensors(t *testing.T) {
//	  setup := common.NewTestSetup(t, 120*time.Second)
//	  defer setup.Cleanup()
//
//	  sensors := make([]*fake_sensor_client.FakeSensor, 5)
//	  for i := range sensors {
//	    sensors[i] = fake_sensor_client.NewRandomFakeSensor(setup.Logger, setup.Client)
//	  }
//
//	  // Register all sensors in parallel
//	  var wg sync.WaitGroup
//	  for _, sensor := range sensors {
//	    wg.Add(1)
//	    go func(s *fake_sensor_client.FakeSensor) {
//	      defer wg.Done()
//	      err := s.SelfRegisterGRPC(setup.Ctx)
//	      require.NoError(t, err)
//	    }(sensor)
//	  }
//	  wg.Wait()
//	}
//
// # Configuration and Environment
//
// The framework automatically configures itself for different environments:
//
//   - **Development**: Uses localhost endpoints with default ports
//   - **CI/CD**: Detects containerized environments and adjusts accordingly
//   - **Docker Compose**: Integrates with the development Docker stack
//   - **Kubernetes**: Supports service discovery in cluster environments
//
// # Running E2E Tests
//
//	# Run all E2E tests
//	./build.sh test-e2e
//
//	# Run specific test suite
//	./e2e/run_tests.sh lifecycle
//
//	# Fast iteration (services already running)
//	./e2e/run_tests.sh test-only
//
// # Debugging and Troubleshooting
//
// The framework provides comprehensive debugging support:
//
//   - **Verbose Logging**: Detailed test execution logs
//
//   - **State Inspection**: Sensor state and history examination
//
//   - **Network Tracing**: Request/response logging for debugging
//
//   - **Real-time Monitoring**: Integration with Grafana dashboards
//
//     # Enable verbose debugging
//     ./e2e/run_tests.sh run --verbose
//
//     # Monitor tests in real-time
//     ./e2e/run_tests.sh logs-follow --service=gridtelemetry
//
// For complete examples and test implementations, see the individual test
// packages in the e2e/tests/ directory and the detailed README documentation.
package common

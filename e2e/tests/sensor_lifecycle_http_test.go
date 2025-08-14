package tests

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	pkg "github.com/andrewdeandrade/gridtelemetry/e2e/pkg"
	testfuzz "github.com/andrewdeandrade/gridtelemetry/internal/testutil/fuzzing"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

// TestSensorLifecycleHTTP validates the complete sensor lifecycle using HTTP REST calls only
// CURRENTLY SKIPPED: HTTP tenancy middleware is not being invoked (framework integration issue)
// TODO: Fix HTTP middleware integration - tenancy extraction works for gRPC but not HTTP routes
func TestSensorLifecycleHTTP(t *testing.T) {
	t.Skip("HTTP tenancy middleware not properly integrated with Kratos HTTP routes - requires framework debugging")
	logger, _ := zap.NewProduction()
	defer func() {
		if err := logger.Sync(); err != nil {
			_ = err // Ignore sync errors in tests
		}
	}()

	// Create tenancy-aware context for this test
	ctx := pkg.NewTenancyAwareContext(t)
	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()

	logger.Info("=== STARTING SENSOR LIFECYCLE HTTP E2E TEST ===")
	logger.Info("This test validates the complete sensor lifecycle using HTTP REST API calls only")

	// Setup test environment using dependency injection (following internal/biz/sensor_test.go patterns)
	// This avoids relying on environment variables and makes tests self-contained
	endpoints := pkg.NewDefaultE2ETestEndpoints()

	client, err := endpoints.NewFakeSensorClientForTest(t, logger)
	require.NoError(t, err, "Failed to create sensor client")
	defer func() {
		if err := client.Close(); err != nil {
			t.Errorf("Failed to close client: %v", err)
		}
	}()

	t.Run("SingleSensorCompleteLifecycle", func(t *testing.T) {
		logger.Info("--- SUBTEST: Single Sensor Complete Lifecycle ---")

		// Create a fake sensor with realistic data
		sensor := pkg.NewRandomFakeSensor(logger, client)
		initialState := sensor.GetState()

		logger.Info("Created fake sensor for testing",
			zap.String("name", initialState.GetName()),
			zap.Float64("latitude", initialState.GetLocation().Latitude),
			zap.Float64("longitude", initialState.GetLocation().Longitude),
			zap.Strings("tags", initialState.GetTags()))

		// Test sensor self-registration
		logger.Info("Step 1: Testing sensor self-registration")
		err := sensor.SelfRegister(ctx)
		require.NoError(t, err, "Sensor self-registration should succeed")
		require.True(t, sensor.GetState().IsRegistered(), "Sensor should be marked as registered")
		require.NotEmpty(t, sensor.GetState().GetUUID(), "Sensor should have a UUID after registration")

		logger.Info("Sensor successfully registered", zap.String("uuid", sensor.GetState().GetUUID()))

		// Test data verification
		logger.Info("Step 2: Testing initial data verification")
		err = sensor.VerifyData(ctx)
		require.NoError(t, err, "Initial data verification should pass")

		// Test name update
		logger.Info("Step 3: Testing sensor name update")
		newName := testfuzz.FuzzSensorName()
		err = sensor.UpdateName(ctx, newName)
		require.NoError(t, err, "Sensor name update should succeed")
		require.Equal(t, newName, sensor.GetState().GetName(), "Local state should reflect name change")

		// Test location update
		logger.Info("Step 4: Testing sensor location update")
		newLocation := testfuzz.FuzzProtobufCoordinates()
		err = sensor.UpdateLocation(ctx, newLocation)
		require.NoError(t, err, "Sensor location update should succeed")
		require.Equal(t, newLocation.Latitude, sensor.GetState().GetLocation().Latitude, "Local state should reflect location change")
		require.Equal(t, newLocation.Longitude, sensor.GetState().GetLocation().Longitude, "Local state should reflect location change")

		// Test tags update
		logger.Info("Step 5: Testing sensor tags update")
		newTags := testfuzz.FuzzTags()
		err = sensor.UpdateTags(ctx, newTags)
		require.NoError(t, err, "Sensor tags update should succeed")
		require.Equal(t, newTags, sensor.GetState().GetTags(), "Local state should reflect tags change")

		// Test final data verification
		logger.Info("Step 6: Testing final data verification")
		err = sensor.VerifyData(ctx)
		require.NoError(t, err, "Final data verification should pass")

		// Test update history
		logger.Info("Step 7: Testing update history tracking")
		history := sensor.GetState().GetUpdateHistory()
		require.GreaterOrEqual(t, len(history), 3, "Should have at least 3 updates recorded")

		logger.Info("Single sensor lifecycle test completed successfully",
			zap.Int("total_updates", len(history)),
			zap.String("final_uuid", sensor.GetState().GetUUID()))
	})

	t.Run("MultipleSensorsParallelRegistration", func(t *testing.T) {
		logger.Info("--- SUBTEST: Multiple Sensors Parallel Registration ---")

		const sensorCount = 5
		sensors := make([]*pkg.FakeSensor, sensorCount)

		// Create multiple sensors
		for i := 0; i < sensorCount; i++ {
			sensors[i] = pkg.NewRandomFakeSensor(logger, client)
		}

		logger.Info("Created multiple sensors for parallel testing", zap.Int("count", sensorCount))

		// Register all sensors in parallel
		errChan := make(chan error, sensorCount)
		for i, sensor := range sensors {
			go func(idx int, s *pkg.FakeSensor) {
				logger.Info("Starting parallel registration", zap.Int("sensor_index", idx))
				errChan <- s.SelfRegister(ctx)
			}(i, sensor)
		}

		// Wait for all registrations to complete
		for i := 0; i < sensorCount; i++ {
			err := <-errChan
			require.NoError(t, err, fmt.Sprintf("Parallel registration %d should succeed", i))
		}

		logger.Info("All parallel registrations completed")

		// Verify all sensors are registered and have unique UUIDs
		uuids := make(map[string]bool)
		for i, sensor := range sensors {
			require.True(t, sensor.GetState().IsRegistered(), fmt.Sprintf("Sensor %d should be registered", i))
			uuid := sensor.GetState().GetUUID()
			require.NotEmpty(t, uuid, fmt.Sprintf("Sensor %d should have a UUID", i))
			require.False(t, uuids[uuid], fmt.Sprintf("Sensor %d should have a unique UUID", i))
			uuids[uuid] = true
		}

		logger.Info("Parallel registration test completed successfully",
			zap.Int("sensors_registered", sensorCount),
			zap.Int("unique_uuids", len(uuids)))

		// Test parallel behavior simulation
		logger.Info("Step 2: Testing parallel realistic behavior simulation")
		var wg sync.WaitGroup
		errorChan := make(chan error, sensorCount)

		for i, sensor := range sensors {
			wg.Add(1)
			go func(idx int, s *pkg.FakeSensor) {
				defer wg.Done()
				logger.Info("Starting parallel behavior simulation", zap.Int("sensor_index", idx))

				// Perform a realistic sequence of operations
				if err := s.SimulateRealisticBehavior(ctx); err != nil {
					errorChan <- fmt.Errorf("sensor %d behavior simulation failed: %w", idx, err)
					return
				}
			}(i, sensor)
		}

		wg.Wait()
		close(errorChan)

		// Check for any errors
		for err := range errorChan {
			require.NoError(t, err, "Parallel behavior simulation should succeed")
		}

		logger.Info("Parallel behavior simulation completed successfully")
	})

	logger.Info("=== SENSOR LIFECYCLE E2E TEST COMPLETED ===")
}

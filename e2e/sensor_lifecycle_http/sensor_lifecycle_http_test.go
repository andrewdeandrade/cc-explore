package sensor_lifecycle_http_test

import (
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/andrewdeandrade/gridtelemetry/e2e/common"
	"github.com/andrewdeandrade/gridtelemetry/e2e/common/fake_sensor_client"
	testfuzz "github.com/andrewdeandrade/gridtelemetry/internal/testutil/fuzzing"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

// TestSensorLifecycleHTTP validates the complete sensor lifecycle using HTTP REST calls only
func TestSensorLifecycleHTTP(t *testing.T) {
	setup := common.NewTestSetup(t, 60*time.Second)
	defer setup.Cleanup()

	setup.Logger.Info("=== STARTING SENSOR LIFECYCLE HTTP E2E TEST ===")
	setup.Logger.Info("This test validates the complete sensor lifecycle using HTTP REST API calls only")

	t.Run("SingleSensorCompleteLifecycle", func(t *testing.T) {
		setup.Logger.Info("--- SUBTEST: Single Sensor Complete Lifecycle ---")

		// Create a fake sensor with realistic data
		sensor := fake_sensor_client.NewRandomFakeSensor(setup.Logger, setup.Client)
		initialState := sensor.GetState()

		setup.Logger.Info("Created fake sensor for testing",
			zap.String("name", initialState.GetName()),
			zap.Float64("latitude", initialState.GetLocation().Latitude),
			zap.Float64("longitude", initialState.GetLocation().Longitude),
			zap.Strings("tags", initialState.GetTags()))

		// Test sensor self-registration
		setup.Logger.Info("Step 1: Testing sensor self-registration")
		err := sensor.SelfRegister(setup.Ctx)
		require.NoError(t, err, "Sensor self-registration should succeed")
		require.True(t, sensor.GetState().IsRegistered(), "Sensor should be marked as registered")
		require.NotEmpty(t, sensor.GetState().GetUUID(), "Sensor should have a UUID after registration")

		setup.Logger.Info("Sensor successfully registered", zap.String("uuid", sensor.GetState().GetUUID()))

		// Test data verification
		setup.Logger.Info("Step 2: Testing initial data verification")
		err = sensor.VerifyData(setup.Ctx)
		require.NoError(t, err, "Initial data verification should pass")

		// Test name update
		setup.Logger.Info("Step 3: Testing sensor name update")
		newName := testfuzz.FuzzSensorName()
		err = sensor.UpdateName(setup.Ctx, newName)
		require.NoError(t, err, "Sensor name update should succeed")
		require.Equal(t, newName, sensor.GetState().GetName(), "Local state should reflect name change")

		// Test location update
		setup.Logger.Info("Step 4: Testing sensor location update")
		newLocation := testfuzz.FuzzProtobufCoordinates()
		err = sensor.UpdateLocation(setup.Ctx, newLocation)
		require.NoError(t, err, "Sensor location update should succeed")
		require.Equal(t, newLocation.Latitude, sensor.GetState().GetLocation().Latitude, "Local state should reflect location change")
		require.Equal(t, newLocation.Longitude, sensor.GetState().GetLocation().Longitude, "Local state should reflect location change")

		// Test tags update
		setup.Logger.Info("Step 5: Testing sensor tags update")
		newTags := testfuzz.FuzzTags()
		err = sensor.UpdateTags(setup.Ctx, newTags)
		require.NoError(t, err, "Sensor tags update should succeed")
		require.Equal(t, newTags, sensor.GetState().GetTags(), "Local state should reflect tags change")

		// Test final data verification
		setup.Logger.Info("Step 6: Testing final data verification")
		err = sensor.VerifyData(setup.Ctx)
		require.NoError(t, err, "Final data verification should pass")

		// Test update history
		setup.Logger.Info("Step 7: Testing update history tracking")
		history := sensor.GetState().GetUpdateHistory()
		require.GreaterOrEqual(t, len(history), 3, "Should have at least 3 updates recorded")

		setup.Logger.Info("Single sensor lifecycle test completed successfully",
			zap.Int("total_updates", len(history)),
			zap.String("final_uuid", sensor.GetState().GetUUID()))
	})

	t.Run("MultipleSensorsParallelRegistration", func(t *testing.T) {
		setup.Logger.Info("--- SUBTEST: Multiple Sensors Parallel Registration ---")

		const sensorCount = 5
		sensors := make([]*fake_sensor_client.FakeSensor, sensorCount)

		// Create multiple sensors
		for i := 0; i < sensorCount; i++ {
			sensors[i] = fake_sensor_client.NewRandomFakeSensor(setup.Logger, setup.Client)
		}

		setup.Logger.Info("Created multiple sensors for parallel testing", zap.Int("count", sensorCount))

		// Register all sensors in parallel
		errChan := make(chan error, sensorCount)
		for i, sensor := range sensors {
			go func(idx int, s *fake_sensor_client.FakeSensor) {
				setup.Logger.Info("Starting parallel registration", zap.Int("sensor_index", idx))
				errChan <- s.SelfRegister(setup.Ctx)
			}(i, sensor)
		}

		// Wait for all registrations to complete
		for i := 0; i < sensorCount; i++ {
			err := <-errChan
			require.NoError(t, err, fmt.Sprintf("Parallel registration %d should succeed", i))
		}

		setup.Logger.Info("All parallel registrations completed")

		// Verify all sensors are registered and have unique UUIDs
		uuids := make(map[string]bool)
		for i, sensor := range sensors {
			require.True(t, sensor.GetState().IsRegistered(), fmt.Sprintf("Sensor %d should be registered", i))
			uuid := sensor.GetState().GetUUID()
			require.NotEmpty(t, uuid, fmt.Sprintf("Sensor %d should have a UUID", i))
			require.False(t, uuids[uuid], fmt.Sprintf("Sensor %d should have a unique UUID", i))
			uuids[uuid] = true
		}

		setup.Logger.Info("Parallel registration test completed successfully",
			zap.Int("sensors_registered", sensorCount),
			zap.Int("unique_uuids", len(uuids)))

		// Test parallel behavior simulation
		setup.Logger.Info("Step 2: Testing parallel realistic behavior simulation")
		var wg sync.WaitGroup
		errorChan := make(chan error, sensorCount)

		for i, sensor := range sensors {
			wg.Add(1)
			go func(idx int, s *fake_sensor_client.FakeSensor) {
				defer wg.Done()
				setup.Logger.Info("Starting parallel behavior simulation", zap.Int("sensor_index", idx))

				// Perform a realistic sequence of operations
				if err := s.SimulateRealisticBehavior(setup.Ctx); err != nil {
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

		setup.Logger.Info("Parallel behavior simulation completed successfully")
	})

	setup.Logger.Info("=== SENSOR LIFECYCLE E2E TEST COMPLETED ===")
}

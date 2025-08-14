package tests

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	pb "github.com/andrewdeandrade/gridtelemetry/api/v1/proto"
	pkg "github.com/andrewdeandrade/gridtelemetry/e2e/pkg"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

// TestSensorLifecycleGRPC validates the complete sensor lifecycle using gRPC calls only
func TestSensorLifecycleGRPC(t *testing.T) {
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

	logger.Info("=== STARTING SENSOR LIFECYCLE GRPC E2E TEST ===")
	logger.Info("This test validates the complete sensor lifecycle using gRPC protocol only")

	// Setup test environment
	endpoints := pkg.NewDefaultE2ETestEndpoints()

	client, err := endpoints.NewFakeSensorClientForTest(t, logger)
	require.NoError(t, err, "Failed to create sensor client")
	defer func() {
		if err := client.Close(); err != nil {
			t.Errorf("Failed to close client: %v", err)
		}
	}()

	t.Run("SingleSensorCompleteLifecycleGRPC", func(t *testing.T) {
		logger.Info("--- SUBTEST: Single Sensor Complete Lifecycle (gRPC) ---")

		// Step 1: Create sensor via gRPC
		createReq := &pb.CreateSensorRequest{
			Name:        "TestSensorGRPC",
			Description: "Test sensor for gRPC lifecycle testing",
			Type:        pb.SensorType_SENSOR_TYPE_GPS_TRACKER,
			Location: &pb.Coordinates{
				Latitude:  37.7749,
				Longitude: -122.4194,
				Altitude:  0.0,
			},
			OwnerId: "test-user-grpc",
			Metadata: map[string]string{
				"test_type": "grpc_lifecycle",
				"protocol":  "grpc",
			},
		}

		logger.Info("Step 1: Creating sensor via gRPC")
		createResp, err := client.CreateSensorGRPC(ctx, createReq)
		require.NoError(t, err, "Sensor creation should succeed")
		require.NotNil(t, createResp, "Create response should not be nil")

		// Check response type
		switch result := createResp.Result.(type) {
		case *pb.CreateSensorResponse_Sensor:
			require.NotEmpty(t, result.Sensor.Id, "Sensor ID should not be empty")
			require.Equal(t, "TestSensorGRPC", result.Sensor.Name, "Sensor name should match")
			logger.Info("Sensor created successfully via gRPC",
				zap.String("sensor_id", result.Sensor.Id),
				zap.String("sensor_name", result.Sensor.Name))

			// Step 2: Get sensor via gRPC to verify data persistence
			logger.Info("Step 2: Retrieving sensor via gRPC")
			getReq := &pb.GetSensorRequest{
				Id: result.Sensor.Id,
			}

			getResp, err := client.GetSensorGRPC(ctx, getReq)
			require.NoError(t, err, "Sensor retrieval should succeed")
			require.NotNil(t, getResp, "Get response should not be nil")

			switch getResult := getResp.Result.(type) {
			case *pb.GetSensorResponse_Sensor:
				require.Equal(t, result.Sensor.Id, getResult.Sensor.Id, "Retrieved sensor ID should match")
				require.Equal(t, "TestSensorGRPC", getResult.Sensor.Name, "Retrieved sensor name should match")
				require.Equal(t, pb.SensorType_SENSOR_TYPE_GPS_TRACKER, getResult.Sensor.Type, "Sensor type should match")
				logger.Info("Sensor retrieved successfully via gRPC")

				// Step 3: Update sensor via gRPC
				logger.Info("Step 3: Updating sensor via gRPC")
				updateReq := &pb.UpdateSensorRequest{
					Id:   result.Sensor.Id,
					Name: "UpdatedTestSensorGRPC",
					Location: &pb.Coordinates{
						Latitude:  37.7849, // Slightly different location
						Longitude: -122.4094,
						Altitude:  10.0,
					},
					Metadata: map[string]string{
						"test_type": "grpc_lifecycle",
						"protocol":  "grpc",
						"updated":   "true",
					},
				}

				updateResp, err := client.UpdateSensorGRPC(ctx, updateReq)
				require.NoError(t, err, "Sensor update should succeed")
				require.NotNil(t, updateResp, "Update response should not be nil")

				switch updateResult := updateResp.Result.(type) {
				case *pb.UpdateSensorResponse_Sensor:
					require.Equal(t, result.Sensor.Id, updateResult.Sensor.Id, "Updated sensor ID should match")
					require.Equal(t, "UpdatedTestSensorGRPC", updateResult.Sensor.Name, "Updated sensor name should match")
					require.Equal(t, 37.7849, updateResult.Sensor.Location.Latitude, "Updated location should match")
					logger.Info("Sensor updated successfully via gRPC")

				case *pb.UpdateSensorResponse_Error:
					require.Fail(t, "Sensor update failed", "Error: %v", updateResult.Error)
				default:
					require.Fail(t, "Unexpected update response type")
				}

			case *pb.GetSensorResponse_Error:
				require.Fail(t, "Sensor retrieval failed", "Error: %v", getResult.Error)
			default:
				require.Fail(t, "Unexpected get response type")
			}

		case *pb.CreateSensorResponse_Error:
			require.Fail(t, "Sensor creation failed", "Error: %v", result.Error)
		default:
			require.Fail(t, "Unexpected response type")
		}
	})

	t.Run("MultipleSensorsParallelRegistrationGRPC", func(t *testing.T) {
		logger.Info("--- SUBTEST: Multiple Sensors Parallel Registration (gRPC) ---")

		numSensors := 5
		var wg sync.WaitGroup
		results := make([]*pb.CreateSensorResponse, numSensors)
		errors := make([]error, numSensors)

		for i := range numSensors {
			wg.Add(1)
			go func(index int) {
				defer wg.Done()

				createReq := &pb.CreateSensorRequest{
					Name:        fmt.Sprintf("ParallelSensorGRPC_%d", index),
					Description: fmt.Sprintf("Parallel test sensor %d via gRPC", index),
					Type:        pb.SensorType_SENSOR_TYPE_GPS_TRACKER,
					Location: &pb.Coordinates{
						Latitude:  37.7749 + float64(index)*0.001, // Slightly different locations
						Longitude: -122.4194 + float64(index)*0.001,
						Altitude:  float64(index * 10),
					},
					OwnerId: "test-user-parallel-grpc",
					Metadata: map[string]string{
						"test_type": "parallel_grpc",
						"index":     fmt.Sprintf("%d", index),
						"protocol":  "grpc",
					},
				}

				results[index], errors[index] = client.CreateSensorGRPC(ctx, createReq)
			}(i)
		}

		// Wait for all goroutines to complete
		wg.Wait()

		// Verify all sensors were created successfully
		successCount := 0
		for i := range numSensors {
			if errors[i] != nil {
				logger.Error("Parallel sensor creation failed",
					zap.Int("sensor_index", i),
					zap.Error(errors[i]))
				continue
			}

			require.NotNil(t, results[i], "Create response should not be nil")

			switch result := results[i].Result.(type) {
			case *pb.CreateSensorResponse_Sensor:
				require.NotEmpty(t, result.Sensor.Id, "Sensor ID should not be empty")
				require.Contains(t, result.Sensor.Name, fmt.Sprintf("ParallelSensorGRPC_%d", i), "Sensor name should match")
				successCount++
				logger.Info("Parallel sensor created successfully via gRPC",
					zap.Int("sensor_index", i),
					zap.String("sensor_id", result.Sensor.Id),
					zap.String("sensor_name", result.Sensor.Name))
			case *pb.CreateSensorResponse_Error:
				t.Errorf("Sensor %d creation failed: %v", i, result.Error)
			}
		}

		require.Equal(t, numSensors, successCount, "All parallel sensors should be created successfully")
		logger.Info("All parallel sensors created successfully via gRPC", zap.Int("count", successCount))
	})

	t.Run("FakeSensorWithTagsGRPC", func(t *testing.T) {
		logger.Info("--- SUBTEST: FakeSensor with Tags via gRPC ---")

		// Create a FakeSensor with tags to test that gRPC properly ignores tags
		sensor := pkg.NewRandomFakeSensor(logger, client)
		initialState := sensor.GetState()

		logger.Info("Created fake sensor with tags for gRPC testing",
			zap.String("name", initialState.GetName()),
			zap.Strings("tags", initialState.GetTags()))

		// Test gRPC registration (should ignore tags)
		err := sensor.SelfRegisterGRPC(ctx)
		require.NoError(t, err, "gRPC registration should succeed even with tags")
		require.True(t, sensor.GetState().IsRegistered(), "Sensor should be registered")
		require.NotEmpty(t, sensor.GetState().GetUUID(), "Sensor should have UUID after registration")

		logger.Info("FakeSensor with tags successfully registered via gRPC, tags ignored as expected",
			zap.String("uuid", sensor.GetState().GetUUID()))
	})

	logger.Info("=== SENSOR LIFECYCLE GRPC E2E TEST COMPLETED ===")
}

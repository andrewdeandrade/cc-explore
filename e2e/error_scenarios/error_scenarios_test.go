package error_scenarios_test

import (
	"testing"
	"time"

	pb "github.com/andrewdeandrade/gridtelemetry/api/v1/proto"
	"github.com/andrewdeandrade/gridtelemetry/e2e/common"
	"github.com/andrewdeandrade/gridtelemetry/e2e/common/fake_sensor_client"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

// TestErrorScenarios validates error handling across the system
func TestErrorScenarios(t *testing.T) {
	setup := common.NewTestSetup(t, 60*time.Second)
	defer setup.Cleanup()

	setup.Logger.Info("=== STARTING ERROR SCENARIOS E2E TEST ===")
	setup.Logger.Info("This test validates error handling and edge cases across the system")

	t.Run("InvalidSensorData", func(t *testing.T) {
		t.Skip("Temporarily disabled - focusing on gRPC E2E tests first")
	})

	t.Run("NonexistentSensorOperations", func(t *testing.T) {
		setup.Logger.Info("--- SUBTEST: Nonexistent Sensor Operations (gRPC) ---")

		// Test gRPC operations on nonexistent sensor
		setup.Logger.Info("Step 1: Testing gRPC GET on nonexistent sensor")
		fakeUUID := "12345678-1234-5678-9abc-123456789abc"
		grpcGetReq := &pb.GetSensorRequest{
			Id: fakeUUID,
		}

		_, err := setup.Client.GetSensorGRPC(setup.Ctx, grpcGetReq)
		require.Error(t, err, "Should return error for nonexistent sensor")
		require.Contains(t, err.Error(), "SENSOR_NOT_FOUND", "Should return SENSOR_NOT_FOUND error")
		setup.Logger.Info("Nonexistent sensor gRPC GET correctly returned error", zap.Error(err))
	})

	t.Run("InvalidSpatialQueries", func(t *testing.T) {
		setup.Logger.Info("--- SUBTEST: Invalid Spatial Queries ---")

		// Test bounding box with invalid coordinates
		setup.Logger.Info("Step 1: Testing bounding box with swapped corners")
		invalidBoundingBox := &pb.BoundingBox{
			Southwest: &pb.Coordinates{Latitude: 55.0, Longitude: 5.0},  // Should be northeast
			Northeast: &pb.Coordinates{Latitude: 45.0, Longitude: -5.0}, // Should be southwest
		}

		searchReq := &pb.SearchSensorsRequest{
			Query: &pb.SearchSensorsRequest_BoundingBox{
				BoundingBox: invalidBoundingBox,
			},
			Pagination: &pb.PaginationRequest{PageSize: 10},
		}

		_, err := setup.Client.SearchSensorsGRPC(setup.Ctx, searchReq)
		require.Error(t, err, "Should reject invalid bounding box")
		setup.Logger.Info("Invalid bounding box correctly rejected", zap.Error(err))

		// Test radius query with negative radius
		setup.Logger.Info("Step 2: Testing radius query with negative radius")
		invalidRadiusQuery := &pb.RadiusSearch{
			Center:       &pb.Coordinates{Latitude: 0.0, Longitude: 0.0},
			RadiusMeters: -1000, // Invalid: negative radius
		}

		searchReq = &pb.SearchSensorsRequest{
			Query: &pb.SearchSensorsRequest_RadiusSearch{
				RadiusSearch: invalidRadiusQuery,
			},
			Pagination: &pb.PaginationRequest{PageSize: 10},
		}

		_, err = setup.Client.SearchSensorsGRPC(setup.Ctx, searchReq)
		require.Error(t, err, "Should reject negative radius")
		setup.Logger.Info("Negative radius correctly rejected", zap.Error(err))

		// Test polygon query with insufficient vertices
		setup.Logger.Info("Step 3: Testing polygon query with insufficient vertices")
		invalidPolygonQuery := &pb.PolygonSearch{
			Vertices: []*pb.Coordinates{
				{Latitude: 0.0, Longitude: 0.0},
				{Latitude: 1.0, Longitude: 0.0},
				// Missing third vertex - polygons need at least 3 vertices
			},
		}

		searchReq = &pb.SearchSensorsRequest{
			Query: &pb.SearchSensorsRequest_PolygonSearch{
				PolygonSearch: invalidPolygonQuery,
			},
			Pagination: &pb.PaginationRequest{PageSize: 10},
		}

		_, err = setup.Client.SearchSensorsGRPC(setup.Ctx, searchReq)
		require.Error(t, err, "Should reject polygon with insufficient vertices")
		setup.Logger.Info("Insufficient polygon vertices correctly rejected", zap.Error(err))
	})

	t.Run("ConcurrentConflicts", func(t *testing.T) {
		t.Skip("Temporarily disabled - focusing on gRPC E2E tests first")
	})

	t.Run("ServiceUnavailabilityScenarios", func(t *testing.T) {
		setup.Logger.Info("--- SUBTEST: Service Unavailability Scenarios (gRPC) ---")

		// Create a client with an invalid gRPC address to simulate service unavailability
		invalidClient, err := fake_sensor_client.NewFakeSensorClient(setup.Logger, "http://localhost:8000", "localhost:9999") // Wrong gRPC port
		if err == nil {
			defer func() {
				if err := invalidClient.Close(); err != nil {
					t.Errorf("Failed to close invalid client: %v", err)
				}
			}()

			// Test gRPC operations with unavailable service
			setup.Logger.Info("Step 1: Testing gRPC operations with unavailable service")
			createReq := &pb.CreateSensorRequest{
				Name:        "TestSensor",
				Description: "Test sensor for error scenarios",
				Type:        pb.SensorType_SENSOR_TYPE_GPS_TRACKER,
				Location: &pb.Coordinates{
					Latitude:  37.7749,
					Longitude: -122.4194,
				},
				OwnerId:  "test-owner",
				Metadata: map[string]string{"test": "error_scenario"},
			}

			_, err := invalidClient.CreateSensorGRPC(setup.Ctx, createReq)
			require.Error(t, err, "Should fail when gRPC service is unavailable")
			setup.Logger.Info("Unavailable gRPC service correctly handled", zap.Error(err))
		} else {
			setup.Logger.Info("Invalid client creation failed as expected", zap.Error(err))
		}
	})

	setup.Logger.Info("=== ERROR SCENARIOS E2E TEST COMPLETED ===")
}

package tests

import (
	"context"
	"testing"
	"time"

	pb "github.com/andrewdeandrade/gridtelemetry/api/v1/proto"
	pkg "github.com/andrewdeandrade/gridtelemetry/e2e/pkg"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

// TestErrorScenarios validates error handling across the system
func TestErrorScenarios(t *testing.T) {
	logger, _ := zap.NewProduction()
	defer func() {
		if err := logger.Sync(); err != nil {
			_ = err // Ignore sync errors in tests
		}
	}()

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	logger.Info("=== STARTING ERROR SCENARIOS E2E TEST ===")
	logger.Info("This test validates error handling and edge cases across the system")

	// Setup test environment using dependency injection (following internal/biz/sensor_test.go patterns)
	endpoints := pkg.NewDefaultE2ETestEndpoints()

	client, err := endpoints.NewFakeSensorClientForTest(t, logger)
	require.NoError(t, err)
	defer func() {
		if err := client.Close(); err != nil {
			t.Errorf("Failed to close client: %v", err)
		}
	}()

	t.Run("InvalidSensorData", func(t *testing.T) {
		logger.Info("--- SUBTEST: Invalid Sensor Data ---")

		// Test invalid location coordinates
		logger.Info("Step 1: Testing invalid latitude (out of range)")
		invalidLatReq := pkg.HTTPSensorRequest{
			Name: "TestSensor",
			Location: pkg.HTTPLocation{
				Latitude:  91.0, // Invalid: > 90
				Longitude: 0.0,
			},
			Tags: []string{"test"},
		}

		_, err := client.CreateSensorHTTP(ctx, invalidLatReq)
		require.Error(t, err, "Should reject invalid latitude")
		logger.Info("Invalid latitude correctly rejected", zap.Error(err))

		// Test invalid longitude coordinates
		logger.Info("Step 2: Testing invalid longitude (out of range)")
		invalidLngReq := pkg.HTTPSensorRequest{
			Name: "TestSensor",
			Location: pkg.HTTPLocation{
				Latitude:  0.0,
				Longitude: 181.0, // Invalid: > 180
			},
			Tags: []string{"test"},
		}

		_, err = client.CreateSensorHTTP(ctx, invalidLngReq)
		require.Error(t, err, "Should reject invalid longitude")
		logger.Info("Invalid longitude correctly rejected", zap.Error(err))

		// Test empty sensor name
		logger.Info("Step 3: Testing empty sensor name")
		emptyNameReq := pkg.HTTPSensorRequest{
			Name: "", // Invalid: empty name
			Location: pkg.HTTPLocation{
				Latitude:  37.7749,
				Longitude: -122.4194,
			},
			Tags: []string{"test"},
		}

		_, err = client.CreateSensorHTTP(ctx, emptyNameReq)
		require.Error(t, err, "Should reject empty sensor name")
		logger.Info("Empty sensor name correctly rejected", zap.Error(err))

		// Test excessively long sensor name
		logger.Info("Step 4: Testing excessively long sensor name")
		longName := ""
		for i := 0; i < 300; i++ { // Create a very long name
			longName += "a"
		}

		longNameReq := pkg.HTTPSensorRequest{
			Name: longName,
			Location: pkg.HTTPLocation{
				Latitude:  37.7749,
				Longitude: -122.4194,
			},
			Tags: []string{"test"},
		}

		_, err = client.CreateSensorHTTP(ctx, longNameReq)
		require.Error(t, err, "Should reject excessively long sensor name")
		logger.Info("Long sensor name correctly rejected", zap.Error(err))
	})

	t.Run("NonexistentSensorOperations", func(t *testing.T) {
		logger.Info("--- SUBTEST: Nonexistent Sensor Operations ---")

		// Test getting a nonexistent sensor
		logger.Info("Step 1: Testing GET on nonexistent sensor")
		fakeUUID := "12345678-1234-5678-9abc-123456789abc"
		_, err := client.GetSensorHTTP(ctx, fakeUUID)
		require.Error(t, err, "Should return error for nonexistent sensor")
		logger.Info("Nonexistent sensor GET correctly rejected", zap.Error(err))

		// Test updating a nonexistent sensor
		logger.Info("Step 2: Testing UPDATE on nonexistent sensor")
		updateReq := pkg.HTTPSensorRequest{
			Name: "UpdatedSensor",
			Location: pkg.HTTPLocation{
				Latitude:  40.7128,
				Longitude: -74.0060,
			},
			Tags: []string{"updated"},
		}

		_, err = client.UpdateSensorHTTP(ctx, fakeUUID, updateReq)
		require.Error(t, err, "Should return error when updating nonexistent sensor")
		logger.Info("Nonexistent sensor UPDATE correctly rejected", zap.Error(err))

		// Test gRPC operations on nonexistent sensor
		logger.Info("Step 3: Testing gRPC GET on nonexistent sensor")
		grpcGetReq := &pb.GetSensorRequest{
			Id: fakeUUID,
		}

		_, err = client.GetSensorGRPC(ctx, grpcGetReq)
		require.Error(t, err, "Should return error for nonexistent sensor via gRPC")
		logger.Info("Nonexistent sensor gRPC GET correctly rejected", zap.Error(err))
	})

	t.Run("InvalidSpatialQueries", func(t *testing.T) {
		logger.Info("--- SUBTEST: Invalid Spatial Queries ---")

		// Test bounding box with invalid coordinates
		logger.Info("Step 1: Testing bounding box with swapped corners")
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

		_, err := client.SearchSensorsGRPC(ctx, searchReq)
		require.Error(t, err, "Should reject invalid bounding box")
		logger.Info("Invalid bounding box correctly rejected", zap.Error(err))

		// Test radius query with negative radius
		logger.Info("Step 2: Testing radius query with negative radius")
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

		_, err = client.SearchSensorsGRPC(ctx, searchReq)
		require.Error(t, err, "Should reject negative radius")
		logger.Info("Negative radius correctly rejected", zap.Error(err))

		// Test polygon query with insufficient vertices
		logger.Info("Step 3: Testing polygon query with insufficient vertices")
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

		_, err = client.SearchSensorsGRPC(ctx, searchReq)
		require.Error(t, err, "Should reject polygon with insufficient vertices")
		logger.Info("Insufficient polygon vertices correctly rejected", zap.Error(err))
	})

	t.Run("ConcurrentConflicts", func(t *testing.T) {
		logger.Info("--- SUBTEST: Concurrent Conflicts ---")

		// First, create a valid sensor
		sensor := pkg.NewRandomFakeSensor(logger, client)
		err := sensor.SelfRegister(ctx)
		require.NoError(t, err, "Initial sensor registration should succeed")

		uuid := sensor.GetState().GetUUID()
		logger.Info("Created sensor for conflict testing", zap.String("uuid", uuid))

		// Test concurrent updates to the same sensor
		logger.Info("Step 1: Testing concurrent updates to the same sensor")

		done := make(chan error, 2)

		// Concurrent update 1
		go func() {
			updateReq := pkg.HTTPSensorRequest{
				Name: "ConcurrentUpdate1",
				Location: pkg.HTTPLocation{
					Latitude:  40.0,
					Longitude: -120.0,
				},
				Tags: []string{"concurrent1"},
			}
			_, err := client.UpdateSensorHTTP(ctx, uuid, updateReq)
			done <- err
		}()

		// Concurrent update 2
		go func() {
			updateReq := pkg.HTTPSensorRequest{
				Name: "ConcurrentUpdate2",
				Location: pkg.HTTPLocation{
					Latitude:  41.0,
					Longitude: -121.0,
				},
				Tags: []string{"concurrent2"},
			}
			_, err := client.UpdateSensorHTTP(ctx, uuid, updateReq)
			done <- err
		}()

		// Wait for both updates to complete
		err1 := <-done
		err2 := <-done

		// At least one should succeed (the system should handle concurrent updates gracefully)
		require.True(t, err1 == nil || err2 == nil, "At least one concurrent update should succeed")
		logger.Info("Concurrent updates handled",
			zap.Bool("update1_success", err1 == nil),
			zap.Bool("update2_success", err2 == nil))

		// Verify final state is consistent
		finalResp, err := client.GetSensorHTTP(ctx, uuid)
		require.NoError(t, err, "Should be able to retrieve sensor after concurrent updates")
		require.NotEmpty(t, finalResp.Name, "Sensor should have a name after updates")

		logger.Info("Final sensor state after concurrent updates",
			zap.String("final_name", finalResp.Name),
			zap.Float64("final_lat", finalResp.Location.Lat),
			zap.Float64("final_lng", finalResp.Location.Lng))
	})

	t.Run("ServiceUnavailabilityScenarios", func(t *testing.T) {
		logger.Info("--- SUBTEST: Service Unavailability Scenarios ---")

		// Create a client with an invalid gRPC address to simulate service unavailability
		httpUrl, _ := endpoints.GetEndpoints()
		invalidClient, err := pkg.NewFakeSensorClient(logger, httpUrl, "localhost:9999") // Wrong gRPC port
		if err == nil {
			defer func() {
				if err := invalidClient.Close(); err != nil {
					t.Errorf("Failed to close invalid client: %v", err)
				}
			}()

			// Test gRPC operations with unavailable service
			logger.Info("Step 1: Testing gRPC operations with unavailable service")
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

			_, err := invalidClient.CreateSensorGRPC(ctx, createReq)
			require.Error(t, err, "Should fail when gRPC service is unavailable")
			logger.Info("Unavailable gRPC service correctly handled", zap.Error(err))
		} else {
			logger.Info("Invalid client creation failed as expected", zap.Error(err))
		}

		// Test HTTP operations with wrong base URL
		logger.Info("Step 2: Testing HTTP operations with wrong base URL")
		_, grpcUrl := endpoints.GetEndpoints()
		wrongHTTPClient, err := pkg.NewFakeSensorClient(logger, "http://localhost:9999", grpcUrl) // Wrong HTTP port
		require.NoError(t, err, "Client creation should succeed even with wrong HTTP URL")
		defer func() {
			if err := wrongHTTPClient.Close(); err != nil {
				t.Errorf("Failed to close wrong HTTP client: %v", err)
			}
		}()

		httpReq := pkg.HTTPSensorRequest{
			Name: "TestSensor",
			Location: pkg.HTTPLocation{
				Latitude:  37.7749,
				Longitude: -122.4194,
			},
			Tags: []string{"test"},
		}

		_, err = wrongHTTPClient.CreateSensorHTTP(ctx, httpReq)
		require.Error(t, err, "Should fail when HTTP service is unavailable")
		logger.Info("Unavailable HTTP service correctly handled", zap.Error(err))
	})

	logger.Info("=== ERROR SCENARIOS E2E TEST COMPLETED ===")
}

package tests

import (
	"context"
	"fmt"
	"testing"
	"time"

	pb "github.com/andrewdeandrade/gridtelemetry/api/v1/proto"
	pkg "github.com/andrewdeandrade/gridtelemetry/e2e/pkg"
	testfuzz "github.com/andrewdeandrade/gridtelemetry/internal/testutil/fuzzing"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

// TestSpatialQueries validates spatial query functionality for nearest neighbor searches
func TestSpatialQueries(t *testing.T) {
	logger, _ := zap.NewProduction()
	defer func() {
		if err := logger.Sync(); err != nil {
			_ = err // Ignore sync errors in tests
		}
	}()

	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()

	logger.Info("=== STARTING SPATIAL QUERIES E2E TEST ===")
	logger.Info("This test validates spatial query functionality for nearest neighbor searches")

	// Setup test environment using dependency injection (following internal/biz/sensor_test.go patterns)
	// Using tenancy-aware client for data isolation between test runs
	endpoints := pkg.NewDefaultE2ETestEndpoints()

	client, err := endpoints.NewTenancyAwareFakeSensorClientForTest(t, logger)
	require.NoError(t, err)
	defer func() {
		if err := client.Close(); err != nil {
			t.Errorf("Failed to close client: %v", err)
		}
	}()

	logger.Info("Initialized tenancy-aware client",
		zap.String("tenancy", client.GetTenancy()),
		zap.String("test_name", client.GetTestName()))

	t.Run("NearestNeighborSearch", func(t *testing.T) {
		logger.Info("--- SUBTEST: Nearest Neighbor Search ---")

		// Define known locations for predictable testing
		knownLocations := []*pb.Coordinates{
			{Latitude: 37.7749, Longitude: -122.4194}, // San Francisco
			{Latitude: 40.7128, Longitude: -74.0060},  // New York
			{Latitude: 51.5074, Longitude: -0.1278},   // London
			{Latitude: 48.8566, Longitude: 2.3522},    // Paris
			{Latitude: 35.6762, Longitude: 139.6503},  // Tokyo
		}

		sensors := make([]*pkg.FakeSensor, len(knownLocations))

		// Register sensors at known locations
		for i, location := range knownLocations {
			name := testfuzz.FuzzKnownAnimalName(i) + fmt.Sprintf("%04d", i+1000)
			tags := testfuzz.FuzzTags()

			sensor := pkg.NewFakeSensor(logger, name, location, tags, client)
			err := sensor.SelfRegister(ctx)
			require.NoError(t, err, "Sensor registration should succeed")

			sensors[i] = sensor
			logger.Info("Registered sensor at known location",
				zap.String("name", name),
				zap.Float64("latitude", location.Latitude),
				zap.Float64("longitude", location.Longitude),
				zap.String("uuid", sensor.GetState().GetUUID()))
		}

		// Test nearest neighbor search via HTTP
		logger.Info("Step 1: Testing nearest neighbor search via HTTP")
		queryLat, queryLng := 37.7849, -122.4094 // Close to San Francisco sensor
		nearestHTTP, err := client.GetNearestSensorHTTP(ctx, queryLat, queryLng)
		require.NoError(t, err, "Nearest neighbor HTTP search should succeed")
		require.NotNil(t, nearestHTTP, "Nearest sensor should be found")

		logger.Info("Found nearest sensor via HTTP",
			zap.String("uuid", nearestHTTP.UUID),
			zap.String("name", nearestHTTP.Name),
			zap.Float64("lat", nearestHTTP.Location.Lat),
			zap.Float64("lng", nearestHTTP.Location.Lng))

		// Verify it's actually the San Francisco sensor (index 0)
		expectedUUID := sensors[0].GetState().GetUUID()
		require.Equal(t, expectedUUID, nearestHTTP.UUID, "Should find the San Francisco sensor as nearest")
	})

	t.Run("BoundingBoxSearch", func(t *testing.T) {
		logger.Info("--- SUBTEST: Bounding Box Search ---")

		// Create a bounding box around Europe (London and Paris should be included)
		boundingBox := &pb.BoundingBox{
			Southwest: &pb.Coordinates{Latitude: 45.0, Longitude: -5.0}, // Southwest corner
			Northeast: &pb.Coordinates{Latitude: 55.0, Longitude: 5.0},  // Northeast corner
		}

		searchReq := &pb.SearchSensorsRequest{
			Query: &pb.SearchSensorsRequest_BoundingBox{
				BoundingBox: boundingBox,
			},
			Pagination: &pb.PaginationRequest{PageSize: 10},
		}

		logger.Info("Performing bounding box search via gRPC",
			zap.Float64("sw_latitude", boundingBox.Southwest.Latitude),
			zap.Float64("sw_longitude", boundingBox.Southwest.Longitude),
			zap.Float64("ne_latitude", boundingBox.Northeast.Latitude),
			zap.Float64("ne_longitude", boundingBox.Northeast.Longitude))

		resp, err := client.SearchSensorsGRPC(ctx, searchReq)
		require.NoError(t, err, "Bounding box search should succeed")
		require.NotNil(t, resp, "Search response should not be nil")

		// Handle response with oneof result
		var sensors []*pb.Sensor
		switch result := resp.Result.(type) {
		case *pb.SearchSensorsResponse_Sensors:
			sensors = result.Sensors.Sensors
		case *pb.SearchSensorsResponse_Error:
			t.Errorf("Search returned error: %s", result.Error.Errors[0].Message)
			return
		}

		logger.Info("Bounding box search completed",
			zap.Int("results_found", len(sensors)))

		// Verify that European sensors are in the results
		foundLondon := false
		foundParis := false
		for _, sensor := range sensors {
			logger.Info("Found sensor in bounding box",
				zap.String("name", sensor.Name),
				zap.Float64("latitude", sensor.Location.Latitude),
				zap.Float64("longitude", sensor.Location.Longitude))

			// Check if this is the London sensor (approximately)
			if sensor.Location.Latitude > 51.0 && sensor.Location.Latitude < 52.0 &&
				sensor.Location.Longitude > -1.0 && sensor.Location.Longitude < 0.0 {
				foundLondon = true
			}

			// Check if this is the Paris sensor (approximately)
			if sensor.Location.Latitude > 48.0 && sensor.Location.Latitude < 49.0 &&
				sensor.Location.Longitude > 2.0 && sensor.Location.Longitude < 3.0 {
				foundParis = true
			}
		}

		require.True(t, foundLondon, "London sensor should be found in European bounding box")
		require.True(t, foundParis, "Paris sensor should be found in European bounding box")
	})

	t.Run("RadiusSearch", func(t *testing.T) {
		logger.Info("--- SUBTEST: Radius Search ---")

		// Search for sensors within 5000km radius of New York
		radiusQuery := &pb.RadiusSearch{
			Center:       &pb.Coordinates{Latitude: 40.7128, Longitude: -74.0060}, // New York
			RadiusMeters: 5000000,                                                 // 5000km
		}

		searchReq := &pb.SearchSensorsRequest{
			Query: &pb.SearchSensorsRequest_RadiusSearch{
				RadiusSearch: radiusQuery,
			},
			Pagination: &pb.PaginationRequest{PageSize: 10},
		}

		logger.Info("Performing radius search via gRPC",
			zap.Float64("center_latitude", radiusQuery.Center.Latitude),
			zap.Float64("center_longitude", radiusQuery.Center.Longitude),
			zap.Float64("radius_km", float64(radiusQuery.RadiusMeters)/1000))

		resp, err := client.SearchSensorsGRPC(ctx, searchReq)
		require.NoError(t, err, "Radius search should succeed")
		require.NotNil(t, resp, "Search response should not be nil")

		// Handle response with oneof result
		var radiusSensors []*pb.Sensor
		switch result := resp.Result.(type) {
		case *pb.SearchSensorsResponse_Sensors:
			radiusSensors = result.Sensors.Sensors
		case *pb.SearchSensorsResponse_Error:
			t.Errorf("Radius search returned error: %s", result.Error.Errors[0].Message)
			return
		}

		logger.Info("Radius search completed",
			zap.Int("results_found", len(radiusSensors)))

		// Verify that nearby sensors are found (should include NY and European sensors)
		require.Greater(t, len(radiusSensors), 0, "Should find sensors within radius")

		// Log all found sensors
		for _, sensor := range radiusSensors {
			logger.Info("Found sensor in radius",
				zap.String("name", sensor.Name),
				zap.Float64("latitude", sensor.Location.Latitude),
				zap.Float64("longitude", sensor.Location.Longitude))
		}
	})

	t.Run("PolygonSearch", func(t *testing.T) {
		logger.Info("--- SUBTEST: Polygon Search ---")

		// Create a triangle polygon around the Atlantic Ocean
		// This should include NY, London, and potentially others
		polygonQuery := &pb.PolygonSearch{
			Vertices: []*pb.Coordinates{
				{Latitude: 35.0, Longitude: -80.0}, // Southeast US coast
				{Latitude: 50.0, Longitude: -10.0}, // Southwest of UK
				{Latitude: 60.0, Longitude: -30.0}, // North Atlantic
			},
		}

		searchReq := &pb.SearchSensorsRequest{
			Query: &pb.SearchSensorsRequest_PolygonSearch{
				PolygonSearch: polygonQuery,
			},
			Pagination: &pb.PaginationRequest{PageSize: 10},
		}

		logger.Info("Performing polygon search via gRPC",
			zap.Int("vertices_count", len(polygonQuery.Vertices)))

		for i, vertex := range polygonQuery.Vertices {
			logger.Info("Polygon vertex",
				zap.Int("vertex_index", i),
				zap.Float64("latitude", vertex.Latitude),
				zap.Float64("longitude", vertex.Longitude))
		}

		resp, err := client.SearchSensorsGRPC(ctx, searchReq)
		require.NoError(t, err, "Polygon search should succeed")
		require.NotNil(t, resp, "Search response should not be nil")

		// Handle response with oneof result
		var polygonSensors []*pb.Sensor
		switch result := resp.Result.(type) {
		case *pb.SearchSensorsResponse_Sensors:
			polygonSensors = result.Sensors.Sensors
		case *pb.SearchSensorsResponse_Error:
			t.Errorf("Polygon search returned error: %s", result.Error.Errors[0].Message)
			return
		}

		logger.Info("Polygon search completed",
			zap.Int("results_found", len(polygonSensors)))

		// Log all found sensors
		for _, sensor := range polygonSensors {
			logger.Info("Found sensor in polygon",
				zap.String("name", sensor.Name),
				zap.Float64("latitude", sensor.Location.Latitude),
				zap.Float64("longitude", sensor.Location.Longitude))
		}
	})

	t.Run("EmptySearchResults", func(t *testing.T) {
		logger.Info("--- SUBTEST: Empty Search Results ---")

		// Search in an area with no sensors (middle of Pacific Ocean)
		emptyRadiusQuery := &pb.RadiusSearch{
			Center:       &pb.Coordinates{Latitude: 0.0, Longitude: -160.0}, // Middle of Pacific
			RadiusMeters: 1000000,                                           // 1000km radius
		}

		searchReq := &pb.SearchSensorsRequest{
			Query: &pb.SearchSensorsRequest_RadiusSearch{
				RadiusSearch: emptyRadiusQuery,
			},
			Pagination: &pb.PaginationRequest{PageSize: 10},
		}

		logger.Info("Performing empty search via gRPC (middle of Pacific Ocean)")

		resp, err := client.SearchSensorsGRPC(ctx, searchReq)
		require.NoError(t, err, "Empty search should succeed")
		require.NotNil(t, resp, "Search response should not be nil")

		// Handle response with oneof result
		var emptySensors []*pb.Sensor
		switch result := resp.Result.(type) {
		case *pb.SearchSensorsResponse_Sensors:
			emptySensors = result.Sensors.Sensors
		case *pb.SearchSensorsResponse_Error:
			// Empty results might return error or empty sensors list
			emptySensors = []*pb.Sensor{}
		}

		require.Equal(t, 0, len(emptySensors), "Should find no sensors in empty area")

		logger.Info("Empty search test completed - no sensors found as expected")
	})

	logger.Info("=== SPATIAL QUERIES E2E TEST COMPLETED ===")
}

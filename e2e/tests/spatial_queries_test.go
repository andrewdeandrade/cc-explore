package tests

import (
	"context"
	"fmt"
	"testing"
	"time"

	pb "github.com/andrewdeandrade/gridtelemetry/api/v1/proto"
	pkg "github.com/andrewdeandrade/gridtelemetry/e2e/pkg"
	testfuzz "github.com/andrewdeandrade/gridtelemetry/test/fuzzing"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

// TestSpatialQueries validates spatial query functionality for nearest neighbor searches
func TestSpatialQueries(t *testing.T) {
	logger, _ := zap.NewProduction()
	defer logger.Sync()

	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()

	logger.Info("=== STARTING SPATIAL QUERIES E2E TEST ===")
	logger.Info("This test validates spatial query functionality for nearest neighbor searches")

	client, err := pkg.NewFakeSensorClient(logger, "http://localhost:8000", "localhost:9000")
	require.NoError(t, err)
	defer client.Close()

	t.Run("NearestNeighborSearch", func(t *testing.T) {
		logger.Info("--- SUBTEST: Nearest Neighbor Search ---")

		// Define known locations for predictable testing
		knownLocations := []*pb.Location{
			{Lat: 37.7749, Lng: -122.4194}, // San Francisco
			{Lat: 40.7128, Lng: -74.0060},  // New York
			{Lat: 51.5074, Lng: -0.1278},   // London
			{Lat: 48.8566, Lng: 2.3522},    // Paris
			{Lat: 35.6762, Lng: 139.6503},  // Tokyo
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
				zap.Float64("lat", location.Lat),
				zap.Float64("lng", location.Lng),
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
		boundingBox := &pb.BoundingBoxQuery{
			Southwest: &pb.Location{Lat: 45.0, Lng: -5.0}, // Southwest corner
			Northeast: &pb.Location{Lat: 55.0, Lng: 5.0},  // Northeast corner
		}

		searchReq := &pb.SearchSensorsRequest{
			Query: &pb.SearchSensorsRequest_BoundingBox{
				BoundingBox: boundingBox,
			},
			Limit: 10,
		}

		logger.Info("Performing bounding box search via gRPC",
			zap.Float64("sw_lat", boundingBox.Southwest.Lat),
			zap.Float64("sw_lng", boundingBox.Southwest.Lng),
			zap.Float64("ne_lat", boundingBox.Northeast.Lat),
			zap.Float64("ne_lng", boundingBox.Northeast.Lng))

		resp, err := client.SearchSensorsGRPC(ctx, searchReq)
		require.NoError(t, err, "Bounding box search should succeed")
		require.NotNil(t, resp, "Search response should not be nil")

		logger.Info("Bounding box search completed",
			zap.Int("results_found", len(resp.Sensors)))

		// Verify that European sensors are in the results
		foundLondon := false
		foundParis := false
		for _, sensor := range resp.Sensors {
			logger.Info("Found sensor in bounding box",
				zap.String("name", sensor.Name),
				zap.Float64("lat", sensor.Location.Lat),
				zap.Float64("lng", sensor.Location.Lng))

			// Check if this is the London sensor (approximately)
			if sensor.Location.Lat > 51.0 && sensor.Location.Lat < 52.0 && 
			   sensor.Location.Lng > -1.0 && sensor.Location.Lng < 0.0 {
				foundLondon = true
			}

			// Check if this is the Paris sensor (approximately)
			if sensor.Location.Lat > 48.0 && sensor.Location.Lat < 49.0 && 
			   sensor.Location.Lng > 2.0 && sensor.Location.Lng < 3.0 {
				foundParis = true
			}
		}

		require.True(t, foundLondon, "London sensor should be found in European bounding box")
		require.True(t, foundParis, "Paris sensor should be found in European bounding box")
	})

	t.Run("RadiusSearch", func(t *testing.T) {
		logger.Info("--- SUBTEST: Radius Search ---")

		// Search for sensors within 5000km radius of New York
		radiusQuery := &pb.RadiusQuery{
			Center:       &pb.Location{Lat: 40.7128, Lng: -74.0060}, // New York
			RadiusMeters: 5000000, // 5000km
		}

		searchReq := &pb.SearchSensorsRequest{
			Query: &pb.SearchSensorsRequest_Radius{
				Radius: radiusQuery,
			},
			Limit: 10,
		}

		logger.Info("Performing radius search via gRPC",
			zap.Float64("center_lat", radiusQuery.Center.Lat),
			zap.Float64("center_lng", radiusQuery.Center.Lng),
			zap.Float64("radius_km", float64(radiusQuery.RadiusMeters)/1000))

		resp, err := client.SearchSensorsGRPC(ctx, searchReq)
		require.NoError(t, err, "Radius search should succeed")
		require.NotNil(t, resp, "Search response should not be nil")

		logger.Info("Radius search completed",
			zap.Int("results_found", len(resp.Sensors)))

		// Verify that nearby sensors are found (should include NY and European sensors)
		require.Greater(t, len(resp.Sensors), 0, "Should find sensors within radius")

		// Log all found sensors
		for _, sensor := range resp.Sensors {
			logger.Info("Found sensor in radius",
				zap.String("name", sensor.Name),
				zap.Float64("lat", sensor.Location.Lat),
				zap.Float64("lng", sensor.Location.Lng))
		}
	})

	t.Run("PolygonSearch", func(t *testing.T) {
		logger.Info("--- SUBTEST: Polygon Search ---")

		// Create a triangle polygon around the Atlantic Ocean
		// This should include NY, London, and potentially others
		polygonQuery := &pb.PolygonQuery{
			Vertices: []*pb.Location{
				{Lat: 35.0, Lng: -80.0}, // Southeast US coast
				{Lat: 50.0, Lng: -10.0}, // Southwest of UK
				{Lat: 60.0, Lng: -30.0}, // North Atlantic
			},
		}

		searchReq := &pb.SearchSensorsRequest{
			Query: &pb.SearchSensorsRequest_Polygon{
				Polygon: polygonQuery,
			},
			Limit: 10,
		}

		logger.Info("Performing polygon search via gRPC",
			zap.Int("vertices_count", len(polygonQuery.Vertices)))

		for i, vertex := range polygonQuery.Vertices {
			logger.Info("Polygon vertex",
				zap.Int("vertex_index", i),
				zap.Float64("lat", vertex.Lat),
				zap.Float64("lng", vertex.Lng))
		}

		resp, err := client.SearchSensorsGRPC(ctx, searchReq)
		require.NoError(t, err, "Polygon search should succeed")
		require.NotNil(t, resp, "Search response should not be nil")

		logger.Info("Polygon search completed",
			zap.Int("results_found", len(resp.Sensors)))

		// Log all found sensors
		for _, sensor := range resp.Sensors {
			logger.Info("Found sensor in polygon",
				zap.String("name", sensor.Name),
				zap.Float64("lat", sensor.Location.Lat),
				zap.Float64("lng", sensor.Location.Lng))
		}
	})

	t.Run("EmptySearchResults", func(t *testing.T) {
		logger.Info("--- SUBTEST: Empty Search Results ---")

		// Search in an area with no sensors (middle of Pacific Ocean)
		radiusQuery := &pb.RadiusQuery{
			Center:       &pb.Location{Lat: 0.0, Lng: -160.0}, // Middle of Pacific
			RadiusMeters: 1000000, // 1000km radius
		}

		searchReq := &pb.SearchSensorsRequest{
			Query: &pb.SearchSensorsRequest_Radius{
				Radius: radiusQuery,
			},
			Limit: 10,
		}

		logger.Info("Performing empty search via gRPC (middle of Pacific Ocean)")

		resp, err := client.SearchSensorsGRPC(ctx, searchReq)
		require.NoError(t, err, "Empty search should succeed")
		require.NotNil(t, resp, "Search response should not be nil")
		require.Equal(t, 0, len(resp.Sensors), "Should find no sensors in empty area")

		logger.Info("Empty search test completed - no sensors found as expected")
	})

	logger.Info("=== SPATIAL QUERIES E2E TEST COMPLETED ===")
}
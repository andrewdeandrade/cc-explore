package fuzzing

import (
	"fmt"
	"math"
	"math/rand"
	"time"

	pb "github.com/andrewdeandrade/gridtelemetry/api/v1/proto"
)

// safeIntToInt32 safely converts an int to int32, ensuring no overflow
func safeIntToInt32(value int) int32 {
	if value > math.MaxInt32 {
		return math.MaxInt32
	}
	if value < math.MinInt32 {
		return math.MinInt32
	}
	return int32(value)
}

// FuzzSensorName generates a valid random sensor name using animal names
func FuzzSensorName() string {
	animal := AnimalNames[fuzzRand.Intn(len(AnimalNames))]
	suffix := fuzzRand.Intn(10000000000) // 10-digit number to reduce collisions
	return fmt.Sprintf("%s_%d", animal, suffix)
}

// FuzzKnownAnimalName returns a specific animal name by index (for predictable testing)
func FuzzKnownAnimalName(index int) string {
	return AnimalNames[index%len(AnimalNames)]
}

// FuzzProtobufCoordinates generates a valid random coordinates for protobuf
func FuzzProtobufCoordinates() *pb.Coordinates {
	return &pb.Coordinates{
		Latitude:  -90.0 + fuzzRand.Float64()*180.0,  // -90 to 90
		Longitude: -180.0 + fuzzRand.Float64()*360.0, // -180 to 180
		Altitude:  fuzzRand.Float64() * 8848.86,      // 0 to Mount Everest height
	}
}

// FuzzTags generates a random set of tags for sensors
func FuzzTags() []string {
	tagOptions := []string{
		"outdoor", "indoor", "mobile", "stationary", "critical", "monitoring",
		"production", "testing", "development", "staging", "backup", "primary",
		"sensor", "tracker", "device", "iot", "gps", "weather", "temperature",
		"humidity", "pressure", "location", "vehicle", "fleet", "asset",
	}

	// Generate 1-5 random tags
	numTags := 1 + fuzzRand.Intn(5)
	selectedTags := make(map[string]bool)
	tags := make([]string, 0, numTags)

	for len(tags) < numTags {
		tag := tagOptions[fuzzRand.Intn(len(tagOptions))]
		if !selectedTags[tag] {
			selectedTags[tag] = true
			tags = append(tags, tag)
		}
	}

	return tags
}

// FuzzBoundingBox generates a valid bounding box for spatial queries
func FuzzBoundingBox() *pb.BoundingBox {
	// Generate two points ensuring southwest is actually southwest of northeast
	lat1 := -89.0 + fuzzRand.Float64()*178.0 // Leave some margin
	lng1 := -179.0 + fuzzRand.Float64()*358.0

	lat2 := lat1 + fuzzRand.Float64()*(89.0-lat1)
	lng2 := lng1 + fuzzRand.Float64()*(179.0-lng1)

	return &pb.BoundingBox{
		Southwest: &pb.Coordinates{Latitude: lat1, Longitude: lng1},
		Northeast: &pb.Coordinates{Latitude: lat2, Longitude: lng2},
	}
}

// FuzzRadiusSearch generates a valid radius search for spatial searches
func FuzzRadiusSearch() *pb.RadiusSearch {
	return &pb.RadiusSearch{
		Center:       FuzzProtobufCoordinates(),
		RadiusMeters: 1000.0 + fuzzRand.Float64()*99000.0, // 1km to 100km
	}
}

// FuzzPolygonSearch generates a valid polygon search for spatial searches
func FuzzPolygonSearch() *pb.PolygonSearch {
	numVertices := 3 + fuzzRand.Intn(4)
	vertices := make([]*pb.Coordinates, numVertices)

	polygonCenter := generatePolygonCenter()
	radius := 0.5 + fuzzRand.Float64()*5.0

	for i := 0; i < numVertices; i++ {
		vertex := generatePolygonVertex(i, numVertices, polygonCenter, radius)
		vertices[i] = vertex
	}

	return &pb.PolygonSearch{Vertices: vertices}
}

// polygonCenter represents the center point of a polygon
type polygonCenter struct {
	lat, lng float64
}

// generatePolygonCenter creates a random center point for the polygon
func generatePolygonCenter() polygonCenter {
	return polygonCenter{
		lat: -45.0 + fuzzRand.Float64()*90.0,
		lng: -90.0 + fuzzRand.Float64()*180.0,
	}
}

// generatePolygonVertex generates a single vertex for the polygon
func generatePolygonVertex(index, totalVertices int, center polygonCenter, radius float64) *pb.Coordinates {
	angle := float64(index) * 2.0 * math.Pi / float64(totalVertices)

	lat := center.lat + radius*0.8*fuzzRand.Float64()*0.5 + 0.1*radius*math.Cos(angle)
	lng := center.lng + radius*0.8*fuzzRand.Float64()*0.5 + 0.1*radius*math.Sin(angle)

	return &pb.Coordinates{
		Latitude:  clampLatitude(lat),
		Longitude: clampLongitude(lng),
	}
}

// clampLatitude ensures latitude stays within valid bounds [-89, 89]
func clampLatitude(lat float64) float64 {
	if lat > 89.0 {
		return 89.0
	}
	if lat < -89.0 {
		return -89.0
	}
	return lat
}

// clampLongitude ensures longitude stays within valid bounds [-179, 179]
func clampLongitude(lng float64) float64 {
	if lng > 179.0 {
		return 179.0
	}
	if lng < -179.0 {
		return -179.0
	}
	return lng
}

// FuzzCreateSensorRequest generates a complete CreateSensorRequest for testing
func FuzzCreateSensorRequest() *pb.CreateSensorRequest {
	return &pb.CreateSensorRequest{
		Name:        FuzzSensorName(),
		Description: "Test sensor created by fuzzing",
		Type:        pb.SensorType_SENSOR_TYPE_GPS_TRACKER,
		Location:    FuzzProtobufCoordinates(),
		OwnerId:     "test-owner-1",
		Metadata:    map[string]string{"environment": "test", "generated": "fuzzing"},
	}
}

// FuzzUpdateSensorRequest generates a complete UpdateSensorRequest for testing
func FuzzUpdateSensorRequest(id string) *pb.UpdateSensorRequest {
	return &pb.UpdateSensorRequest{
		Id:          id,
		Name:        FuzzSensorName(),
		Description: "Updated test sensor",
		Status:      pb.SensorStatus_SENSOR_STATUS_ACTIVE,
		Location:    FuzzProtobufCoordinates(),
		Metadata:    map[string]string{"environment": "test", "updated": "fuzzing"},
	}
}

// FuzzSearchSensorsRequest generates a random SearchSensorsRequest
func FuzzSearchSensorsRequest() *pb.SearchSensorsRequest {
	// Randomly choose the type of spatial query
	queryType := fuzzRand.Intn(3)

	req := &pb.SearchSensorsRequest{
		Pagination: &pb.PaginationRequest{
			PageSize: safeIntToInt32(1 + fuzzRand.Intn(50)), // 1-50 results, safe conversion
		},
		OwnerId: "test-owner-1",
	}

	switch queryType {
	case 0: // Bounding box
		req.Query = &pb.SearchSensorsRequest_BoundingBox{
			BoundingBox: FuzzBoundingBox(),
		}
	case 1: // Radius
		req.Query = &pb.SearchSensorsRequest_RadiusSearch{
			RadiusSearch: FuzzRadiusSearch(),
		}
	case 2: // Polygon
		req.Query = &pb.SearchSensorsRequest_PolygonSearch{
			PolygonSearch: FuzzPolygonSearch(),
		}
	}

	return req
}

// FuzzKnownCoordinates returns a specific well-known coordinates by index
func FuzzKnownCoordinates(index int) *pb.Coordinates {
	knownLocations := []*pb.Coordinates{
		{Latitude: 37.7749, Longitude: -122.4194}, // San Francisco
		{Latitude: 40.7128, Longitude: -74.0060},  // New York
		{Latitude: 51.5074, Longitude: -0.1278},   // London
		{Latitude: 48.8566, Longitude: 2.3522},    // Paris
		{Latitude: 35.6762, Longitude: 139.6503},  // Tokyo
		{Latitude: -33.8688, Longitude: 151.2093}, // Sydney
		{Latitude: 55.7558, Longitude: 37.6176},   // Moscow
		{Latitude: -23.5505, Longitude: -46.6333}, // São Paulo
	}

	return knownLocations[index%len(knownLocations)]
}

// FuzzInvalidProtobufCoordinates generates an invalid coordinates for protobuf error testing
func FuzzInvalidProtobufCoordinates(invalidType InvalidCoordinatesType) *pb.Coordinates {
	switch invalidType {
	case InvalidCoordinatesLatitudeTooHigh:
		return &pb.Coordinates{Latitude: 90.1, Longitude: 0.0}
	case InvalidCoordinatesLatitudeTooLow:
		return &pb.Coordinates{Latitude: -90.1, Longitude: 0.0}
	case InvalidCoordinatesLongitudeTooHigh:
		return &pb.Coordinates{Latitude: 0.0, Longitude: 180.1}
	case InvalidCoordinatesLongitudeTooLow:
		return &pb.Coordinates{Latitude: 0.0, Longitude: -180.1}
	default:
		return &pb.Coordinates{Latitude: 91.0, Longitude: 181.0} // Both invalid
	}
}

// FuzzPredictableCoordinates generates predictable coordinates for deterministic testing
func FuzzPredictableCoordinates(seed int) *pb.Coordinates {
	// Use seed to generate predictable but varied locations
	lat := -90.0 + float64(seed%180)
	lng := -180.0 + float64((seed*2)%360)

	return &pb.Coordinates{Latitude: lat, Longitude: lng}
}

// Random generator for protobuf fuzzing
var fuzzRand = rand.New(rand.NewSource(time.Now().UnixNano()))

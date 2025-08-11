package fuzzing

import (
	"fmt"
	"math/rand"
	"time"

	pb "github.com/andrewdeandrade/gridtelemetry/api/v1/proto"
)

// FuzzSensorName generates a valid random sensor name using animal names
func FuzzSensorName() string {
	animal := AnimalNames[rand.Intn(len(AnimalNames))]
	suffix := rand.Intn(1000)
	return fmt.Sprintf("%s_%d", animal, suffix)
}

// FuzzKnownAnimalName returns a specific animal name by index (for predictable testing)
func FuzzKnownAnimalName(index int) string {
	return AnimalNames[index%len(AnimalNames)]
}

// FuzzProtobufLocation generates a valid random location for protobuf
func FuzzProtobufLocation() *pb.Location {
	return &pb.Location{
		Lat: -90.0 + rand.Float64()*180.0, // -90 to 90
		Lng: -180.0 + rand.Float64()*360.0, // -180 to 180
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
	numTags := 1 + rand.Intn(5)
	selectedTags := make(map[string]bool)
	tags := make([]string, 0, numTags)

	for len(tags) < numTags {
		tag := tagOptions[rand.Intn(len(tagOptions))]
		if !selectedTags[tag] {
			selectedTags[tag] = true
			tags = append(tags, tag)
		}
	}

	return tags
}

// FuzzBoundingBox generates a valid bounding box for spatial queries
func FuzzBoundingBox() *pb.BoundingBoxQuery {
	// Generate two points ensuring southwest is actually southwest of northeast
	lat1 := -89.0 + rand.Float64()*178.0 // Leave some margin
	lng1 := -179.0 + rand.Float64()*358.0

	lat2 := lat1 + rand.Float64()*(89.0-lat1)
	lng2 := lng1 + rand.Float64()*(179.0-lng1)

	return &pb.BoundingBoxQuery{
		Southwest: &pb.Location{Lat: lat1, Lng: lng1},
		Northeast: &pb.Location{Lat: lat2, Lng: lng2},
	}
}

// FuzzRadiusQuery generates a valid radius query for spatial searches
func FuzzRadiusQuery() *pb.RadiusQuery {
	return &pb.RadiusQuery{
		Center:       FuzzProtobufLocation(),
		RadiusMeters: 1000.0 + rand.Float64()*99000.0, // 1km to 100km
	}
}

// FuzzPolygonQuery generates a valid polygon query for spatial searches
func FuzzPolygonQuery() *pb.PolygonQuery {
	// Generate 3-6 vertices for a simple polygon
	numVertices := 3 + rand.Intn(4)
	vertices := make([]*pb.Location, numVertices)

	// Generate vertices roughly in a circle to ensure valid polygon
	centerLat := -45.0 + rand.Float64()*90.0
	centerLng := -90.0 + rand.Float64()*180.0
	radius := 0.5 + rand.Float64()*5.0 // Small radius to keep it valid

	for i := 0; i < numVertices; i++ {
		angle := float64(i) * 2.0 * 3.14159 / float64(numVertices)
		lat := centerLat + radius*0.8*rand.Float64()*0.5 // Add some controlled randomness
		lng := centerLng + radius*0.8*rand.Float64()*0.5
		
		// Ensure we stay within valid bounds
		if lat > 89.0 {
			lat = 89.0
		}
		if lat < -89.0 {
			lat = -89.0
		}
		if lng > 179.0 {
			lng = 179.0
		}
		if lng < -179.0 {
			lng = -179.0
		}
		
		vertices[i] = &pb.Location{Lat: lat, Lng: lng}
	}

	return &pb.PolygonQuery{Vertices: vertices}
}

// FuzzCreateSensorRequest generates a complete CreateSensorRequest for testing
func FuzzCreateSensorRequest() *pb.CreateSensorRequest {
	return &pb.CreateSensorRequest{
		Name:     FuzzSensorName(),
		Location: FuzzProtobufLocation(),
		Tags:     FuzzTags(),
	}
}

// FuzzUpdateSensorRequest generates a complete UpdateSensorRequest for testing
func FuzzUpdateSensorRequest(uuid string) *pb.UpdateSensorRequest {
	return &pb.UpdateSensorRequest{
		Uuid:     uuid,
		Name:     FuzzSensorName(),
		Location: FuzzProtobufLocation(),
		Tags:     FuzzTags(),
	}
}

// FuzzSearchSensorsRequest generates a random SearchSensorsRequest
func FuzzSearchSensorsRequest() *pb.SearchSensorsRequest {
	// Randomly choose the type of spatial query
	queryType := rand.Intn(3)
	
	req := &pb.SearchSensorsRequest{
		Limit:  int32(1 + rand.Intn(50)), // 1-50 results
		Offset: int32(rand.Intn(10)),     // 0-9 offset
	}

	switch queryType {
	case 0: // Bounding box
		req.Query = &pb.SearchSensorsRequest_BoundingBox{
			BoundingBox: FuzzBoundingBox(),
		}
	case 1: // Radius
		req.Query = &pb.SearchSensorsRequest_Radius{
			Radius: FuzzRadiusQuery(),
		}
	case 2: // Polygon
		req.Query = &pb.SearchSensorsRequest_Polygon{
			Polygon: FuzzPolygonQuery(),
		}
	}

	return req
}

// FuzzKnownLocation returns a specific well-known location by index
func FuzzKnownLocation(index int) *pb.Location {
	knownLocations := []*pb.Location{
		{Lat: 37.7749, Lng: -122.4194}, // San Francisco
		{Lat: 40.7128, Lng: -74.0060},  // New York
		{Lat: 51.5074, Lng: -0.1278},   // London
		{Lat: 48.8566, Lng: 2.3522},    // Paris
		{Lat: 35.6762, Lng: 139.6503},  // Tokyo
		{Lat: -33.8688, Lng: 151.2093}, // Sydney
		{Lat: 55.7558, Lng: 37.6176},   // Moscow
		{Lat: -23.5505, Lng: -46.6333}, // São Paulo
	}

	return knownLocations[index%len(knownLocations)]
}

// FuzzInvalidLocation generates an invalid location for error testing
func FuzzInvalidLocation(invalidType InvalidCoordinatesType) *pb.Location {
	switch invalidType {
	case InvalidCoordinatesLatitudeTooHigh:
		return &pb.Location{Lat: 90.1, Lng: 0.0}
	case InvalidCoordinatesLatitudeTooLow:
		return &pb.Location{Lat: -90.1, Lng: 0.0}
	case InvalidCoordinatesLongitudeTooHigh:
		return &pb.Location{Lat: 0.0, Lng: 180.1}
	case InvalidCoordinatesLongitudeTooLow:
		return &pb.Location{Lat: 0.0, Lng: -180.1}
	default:
		return &pb.Location{Lat: 91.0, Lng: 181.0} // Both invalid
	}
}

// FuzzPredictableLocation generates predictable locations for deterministic testing
func FuzzPredictableLocation(seed int) *pb.Location {
	// Use seed to generate predictable but varied locations
	lat := -90.0 + float64(seed%180)
	lng := -180.0 + float64((seed*2)%360)
	
	return &pb.Location{Lat: lat, Lng: lng}
}

// Initialize random seed for protobuf fuzzing
func init() {
	if rand.Seed == nil { // Only seed if not already seeded
		rand.Seed(time.Now().UnixNano())
	}
}
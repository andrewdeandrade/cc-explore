package fuzzing

import (
	"fmt"
	"math"
	"math/rand"
	"strings"
	"time"

	"github.com/google/uuid"
	
	"github.com/andrewdeandrade/gridtelemetry/internal/biz"
)

// AnimalNames provides a list of animal names for sensor naming
var AnimalNames = []string{
	"Elephant", "Tiger", "Penguin", "Dolphin", "Eagle",
	"Wolf", "Kangaroo", "Panda", "Giraffe", "Octopus",
	"Falcon", "Whale", "Fox", "Bear", "Cheetah",
	"Owl", "Shark", "Rabbit", "Turtle", "Hawk",
	"Lion", "Zebra", "Hippo", "Rhino", "Jaguar",
}

// SensorTypes provides valid sensor types
var SensorTypes = []biz.SensorType{
	biz.SensorTypeGPSTracker,
	biz.SensorTypeWeatherStation,
	biz.SensorTypeVehicleTracker,
	biz.SensorTypeIOTDevice,
}

// SensorStatuses provides valid sensor statuses
var SensorStatuses = []biz.SensorStatus{
	biz.SensorStatusActive,
	biz.SensorStatusInactive,
	biz.SensorStatusMaintenance,
	biz.SensorStatusError,
}

// InvalidSensorNameType represents different types of invalid names
type InvalidSensorNameType int

const (
	InvalidSensorNameEmpty InvalidSensorNameType = iota
	InvalidSensorNameTooLong
	InvalidSensorNameWhitespace
	InvalidSensorNameSpecialChars
)

// InvalidCoordinatesType represents different types of invalid coordinates
type InvalidCoordinatesType int

const (
	InvalidCoordinatesLatitudeTooHigh InvalidCoordinatesType = iota
	InvalidCoordinatesLatitudeTooLow
	InvalidCoordinatesLongitudeTooHigh
	InvalidCoordinatesLongitudeTooLow
	InvalidCoordinatesNil
)

// InvalidSensorTypeType represents different types of invalid sensor types
type InvalidSensorTypeType int

const (
	InvalidSensorTypeUnspecified InvalidSensorTypeType = iota
	InvalidSensorTypeNegative
	InvalidSensorTypeOutOfRange
)

// FuzzValidSensorName generates a valid random sensor name
func FuzzValidSensorName() string {
	animal := AnimalNames[rand.Intn(len(AnimalNames))]
	suffix := rand.Intn(1000)
	return fmt.Sprintf("%s-%d", animal, suffix)
}

// FuzzInvalidSensorName generates an invalid sensor name based on type
func FuzzInvalidSensorName(invalidType InvalidSensorNameType) string {
	switch invalidType {
	case InvalidSensorNameEmpty:
		return ""
	case InvalidSensorNameTooLong:
		return strings.Repeat("x", 101) // Max is 100 characters
	case InvalidSensorNameWhitespace:
		return "   "
	case InvalidSensorNameSpecialChars:
		return "invalid\x00name"
	default:
		return ""
	}
}

// FuzzValidDescription generates a valid sensor description
func FuzzValidDescription() string {
	descriptions := []string{
		"GPS tracking sensor for fleet management",
		"Weather monitoring station for agricultural use",
		"Vehicle tracker with real-time location updates",
		"IoT device for environmental monitoring",
		"Asset tracker for supply chain visibility",
	}
	return descriptions[rand.Intn(len(descriptions))]
}

// FuzzValidSensorType generates a valid random sensor type
func FuzzValidSensorType() biz.SensorType {
	return SensorTypes[rand.Intn(len(SensorTypes))]
}

// FuzzInvalidSensorType generates an invalid sensor type based on type
func FuzzInvalidSensorType(invalidType InvalidSensorTypeType) biz.SensorType {
	switch invalidType {
	case InvalidSensorTypeUnspecified:
		return biz.SensorTypeUnspecified
	case InvalidSensorTypeNegative:
		return biz.SensorType(-1)
	case InvalidSensorTypeOutOfRange:
		return biz.SensorType(999)
	default:
		return biz.SensorTypeUnspecified
	}
}

// FuzzValidSensorStatus generates a valid random sensor status
func FuzzValidSensorStatus() biz.SensorStatus {
	return SensorStatuses[rand.Intn(len(SensorStatuses))]
}

// FuzzValidCoordinates generates valid random GPS coordinates
func FuzzValidCoordinates() *biz.Coordinates {
	return &biz.Coordinates{
		Latitude:  -90.0 + rand.Float64()*180.0,   // -90 to 90
		Longitude: -180.0 + rand.Float64()*360.0,  // -180 to 180
		Altitude:  rand.Float64() * 8848.0,        // 0 to Mount Everest height
	}
}

// FuzzInvalidCoordinates generates invalid coordinates based on type
func FuzzInvalidCoordinates(invalidType InvalidCoordinatesType) *biz.Coordinates {
	switch invalidType {
	case InvalidCoordinatesLatitudeTooHigh:
		return &biz.Coordinates{Latitude: 90.1, Longitude: 0.0, Altitude: 0.0}
	case InvalidCoordinatesLatitudeTooLow:
		return &biz.Coordinates{Latitude: -90.1, Longitude: 0.0, Altitude: 0.0}
	case InvalidCoordinatesLongitudeTooHigh:
		return &biz.Coordinates{Latitude: 0.0, Longitude: 180.1, Altitude: 0.0}
	case InvalidCoordinatesLongitudeTooLow:
		return &biz.Coordinates{Latitude: 0.0, Longitude: -180.1, Altitude: 0.0}
	case InvalidCoordinatesNil:
		return nil
	default:
		return nil
	}
}

// FuzzValidOwnerID generates a valid owner ID
func FuzzValidOwnerID() string {
	prefixes := []string{"user", "org", "team", "project"}
	prefix := prefixes[rand.Intn(len(prefixes))]
	suffix := rand.Intn(10000)
	return fmt.Sprintf("%s-%d", prefix, suffix)
}

// FuzzValidMetadata generates valid metadata map
func FuzzValidMetadata() map[string]string {
	metadata := make(map[string]string)
	
	keys := []string{"region", "zone", "environment", "project", "version", "team"}
	values := []string{"us-west", "prod", "staging", "dev", "v1.0", "v2.1", "backend", "frontend"}
	
	// Add 1-5 random key-value pairs
	numPairs := 1 + rand.Intn(5)
	for i := 0; i < numPairs; i++ {
		key := keys[rand.Intn(len(keys))]
		value := values[rand.Intn(len(values))]
		metadata[key] = value
	}
	
	return metadata
}

// FuzzValidBatteryLevel generates a valid battery level (0.0-100.0)
func FuzzValidBatteryLevel() float64 {
	return rand.Float64() * 100.0
}

// FuzzValidFirmwareVersion generates a valid firmware version string
func FuzzValidFirmwareVersion() string {
	major := rand.Intn(10)
	minor := rand.Intn(20)
	patch := rand.Intn(50)
	return fmt.Sprintf("%d.%d.%d", major, minor, patch)
}

// FuzzValidSensorID generates a valid UUIDv4 sensor ID
func FuzzValidSensorID() string {
	return uuid.New().String()
}

// FuzzValidTimestamp generates a valid timestamp within the last year
func FuzzValidTimestamp() time.Time {
	// Random time within the last year
	now := time.Now()
	randomDays := rand.Intn(365)
	return now.AddDate(0, 0, -randomDays)
}

// FuzzValidSensor generates a complete valid sensor with all fields
func FuzzValidSensor() *biz.Sensor {
	now := time.Now()
	return &biz.Sensor{
		ID:              FuzzValidSensorID(),
		Name:            FuzzValidSensorName(),
		Description:     FuzzValidDescription(),
		Type:            FuzzValidSensorType(),
		Status:          FuzzValidSensorStatus(),
		Location:        FuzzValidCoordinates(),
		CreatedAt:       now,
		UpdatedAt:       now,
		LastSeen:        now,
		Metadata:        FuzzValidMetadata(),
		BatteryLevel:    FuzzValidBatteryLevel(),
		FirmwareVersion: FuzzValidFirmwareVersion(),
		OwnerID:         FuzzValidOwnerID(),
	}
}

// FuzzValidBoundingBox generates a valid bounding box
func FuzzValidBoundingBox() *biz.BoundingBox {
	// Generate two points ensuring southwest is actually southwest of northeast
	lat1 := -90.0 + rand.Float64()*180.0
	lng1 := -180.0 + rand.Float64()*360.0
	
	lat2 := lat1 + rand.Float64()*(90.0-lat1)
	lng2 := lng1 + rand.Float64()*(180.0-lng1)
	
	return &biz.BoundingBox{
		Southwest: &biz.Coordinates{Latitude: lat1, Longitude: lng1},
		Northeast: &biz.Coordinates{Latitude: lat2, Longitude: lng2},
	}
}

// FuzzValidRadiusSearch generates a valid radius search
func FuzzValidRadiusSearch() *biz.RadiusSearch {
	return &biz.RadiusSearch{
		Center:       FuzzValidCoordinates(),
		RadiusMeters: 1.0 + rand.Float64()*100000.0, // 1m to 100km
	}
}

// FuzzValidPolygonSearch generates a valid polygon search
func FuzzValidPolygonSearch() *biz.PolygonSearch {
	// Generate 3-8 vertices for a polygon
	numVertices := 3 + rand.Intn(6)
	vertices := make([]*biz.Coordinates, numVertices)
	
	// Generate vertices roughly in a circle to ensure valid polygon
	centerLat := -45.0 + rand.Float64()*90.0
	centerLng := -90.0 + rand.Float64()*180.0
	radius := 0.1 + rand.Float64()*10.0 // Small radius to keep it valid
	
	for i := 0; i < numVertices; i++ {
		angle := float64(i) * 2.0 * 3.14159 / float64(numVertices)
		lat := centerLat + radius*0.5*rand.Float64() + 0.1*radius*math.Cos(angle) // Add some randomness
		lng := centerLng + radius*0.5*rand.Float64() + 0.1*radius*math.Sin(angle)
		vertices[i] = &biz.Coordinates{
			Latitude:  lat,
			Longitude: lng,
		}
	}
	
	return &biz.PolygonSearch{Vertices: vertices}
}

// Initialize random seed
func init() {
	rand.Seed(time.Now().UnixNano())
}
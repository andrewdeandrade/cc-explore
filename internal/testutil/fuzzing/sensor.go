package fuzzing

import (
	"fmt"
	"math"
	"math/rand"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/andrewdeandrade/gridtelemetry/internal/services/gridtelemetry/types"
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
var SensorTypes = []types.SensorType{
	types.SensorTypeGPSTracker,
	types.SensorTypeWeatherStation,
	types.SensorTypeVehicleTracker,
	types.SensorTypeIOTDevice,
}

// SensorStatuses provides valid sensor statuses
var SensorStatuses = []types.SensorStatus{
	types.SensorStatusActive,
	types.SensorStatusInactive,
	types.SensorStatusMaintenance,
	types.SensorStatusError,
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
	animal := AnimalNames[sensorRand.Intn(len(AnimalNames))]
	suffix := sensorRand.Intn(1000)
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
	return descriptions[sensorRand.Intn(len(descriptions))]
}

// FuzzValidSensorType generates a valid random sensor type
func FuzzValidSensorType() types.SensorType {
	return SensorTypes[sensorRand.Intn(len(SensorTypes))]
}

// FuzzInvalidSensorType generates an invalid sensor type based on type
func FuzzInvalidSensorType(invalidType InvalidSensorTypeType) types.SensorType {
	switch invalidType {
	case InvalidSensorTypeUnspecified:
		return types.SensorTypeUnspecified
	case InvalidSensorTypeNegative:
		return types.SensorType(-1)
	case InvalidSensorTypeOutOfRange:
		return types.SensorType(999)
	default:
		return types.SensorTypeUnspecified
	}
}

// FuzzValidSensorStatus generates a valid random sensor status
func FuzzValidSensorStatus() types.SensorStatus {
	return SensorStatuses[sensorRand.Intn(len(SensorStatuses))]
}

// FuzzValidCoordinates generates valid random GPS coordinates
func FuzzValidCoordinates() *types.Coordinates {
	return &types.Coordinates{
		Latitude:  -90.0 + sensorRand.Float64()*180.0,  // -90 to 90
		Longitude: -180.0 + sensorRand.Float64()*360.0, // -180 to 180
		Altitude:  sensorRand.Float64() * 8848.0,       // 0 to Mount Everest height
	}
}

// FuzzInvalidCoordinates generates invalid coordinates based on type
func FuzzInvalidCoordinates(invalidType InvalidCoordinatesType) *types.Coordinates {
	switch invalidType {
	case InvalidCoordinatesLatitudeTooHigh:
		return &types.Coordinates{Latitude: 90.1, Longitude: 0.0, Altitude: 0.0}
	case InvalidCoordinatesLatitudeTooLow:
		return &types.Coordinates{Latitude: -90.1, Longitude: 0.0, Altitude: 0.0}
	case InvalidCoordinatesLongitudeTooHigh:
		return &types.Coordinates{Latitude: 0.0, Longitude: 180.1, Altitude: 0.0}
	case InvalidCoordinatesLongitudeTooLow:
		return &types.Coordinates{Latitude: 0.0, Longitude: -180.1, Altitude: 0.0}
	case InvalidCoordinatesNil:
		return nil
	default:
		return nil
	}
}

// FuzzValidOwnerID generates a valid owner ID
func FuzzValidOwnerID() string {
	prefixes := []string{"user", "org", "team", "project"}
	prefix := prefixes[sensorRand.Intn(len(prefixes))]
	suffix := sensorRand.Intn(10000)
	return fmt.Sprintf("%s-%d", prefix, suffix)
}

// FuzzValidMetadata generates valid metadata map
func FuzzValidMetadata() map[string]string {
	metadata := make(map[string]string)

	keys := []string{"region", "zone", "environment", "project", "version", "team"}
	values := []string{"us-west", "prod", "staging", "dev", "v1.0", "v2.1", "backend", "frontend"}

	// Add 1-5 random key-value pairs
	numPairs := 1 + sensorRand.Intn(5)
	for i := 0; i < numPairs; i++ {
		key := keys[sensorRand.Intn(len(keys))]
		value := values[sensorRand.Intn(len(values))]
		metadata[key] = value
	}

	return metadata
}

// FuzzValidBatteryLevel generates a valid battery level (0.0-100.0)
func FuzzValidBatteryLevel() float64 {
	return sensorRand.Float64() * 100.0
}

// FuzzValidFirmwareVersion generates a valid firmware version string
func FuzzValidFirmwareVersion() string {
	major := sensorRand.Intn(10)
	minor := sensorRand.Intn(20)
	patch := sensorRand.Intn(50)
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
	randomDays := sensorRand.Intn(365)
	return now.AddDate(0, 0, -randomDays)
}

// FuzzValidSensor generates a complete valid sensor with all fields
func FuzzValidSensor() *types.Sensor {
	now := time.Now()
	return &types.Sensor{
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
func FuzzValidBoundingBox() *types.BoundingBox {
	// Generate two points ensuring southwest is actually southwest of northeast
	lat1 := -90.0 + sensorRand.Float64()*180.0
	lng1 := -180.0 + sensorRand.Float64()*360.0

	lat2 := lat1 + sensorRand.Float64()*(90.0-lat1)
	lng2 := lng1 + sensorRand.Float64()*(180.0-lng1)

	return &types.BoundingBox{
		Southwest: &types.Coordinates{Latitude: lat1, Longitude: lng1},
		Northeast: &types.Coordinates{Latitude: lat2, Longitude: lng2},
	}
}

// FuzzValidRadiusSearch generates a valid radius search
func FuzzValidRadiusSearch() *types.RadiusSearch {
	return &types.RadiusSearch{
		Center:       FuzzValidCoordinates(),
		RadiusMeters: 1.0 + sensorRand.Float64()*100000.0, // 1m to 100km
	}
}

// FuzzValidPolygonSearch generates a valid polygon search
func FuzzValidPolygonSearch() *types.PolygonSearch {
	// Generate 3-8 vertices for a polygon
	numVertices := 3 + sensorRand.Intn(6)
	vertices := make([]*types.Coordinates, numVertices)

	// Generate vertices roughly in a circle to ensure valid polygon
	centerLat := -45.0 + sensorRand.Float64()*90.0
	centerLng := -90.0 + sensorRand.Float64()*180.0
	radius := 0.1 + sensorRand.Float64()*10.0 // Small radius to keep it valid

	for i := 0; i < numVertices; i++ {
		angle := float64(i) * 2.0 * 3.14159 / float64(numVertices)
		lat := centerLat + radius*0.5*sensorRand.Float64() + 0.1*radius*math.Cos(angle) // Add some randomness
		lng := centerLng + radius*0.5*sensorRand.Float64() + 0.1*radius*math.Sin(angle)
		vertices[i] = &types.Coordinates{
			Latitude:  lat,
			Longitude: lng,
		}
	}

	return &types.PolygonSearch{Vertices: vertices}
}

// Random generator for sensor fuzzing
var sensorRand = rand.New(rand.NewSource(time.Now().UnixNano()))

package fuzzing

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"

	"github.com/andrewdeandrade/gridtelemetry/internal/services/gridtelemetry/entities/sensor"
)

func TestFuzzValidSensorName(t *testing.T) {
	for i := 0; i < 100; i++ {
		name := FuzzValidSensorName()

		assert.NotEmpty(t, name)
		assert.LessOrEqual(t, len(name), 100) // Should be within reasonable length
		assert.Contains(t, name, "-")         // Should contain separator

		// Should start with an animal name
		parts := strings.Split(name, "-")
		assert.Len(t, parts, 2)
		assert.Contains(t, AnimalNames, parts[0])
	}
}

func TestFuzzInvalidSensorName(t *testing.T) {
	tests := []struct {
		name        string
		invalidType InvalidSensorNameType
		validator   func(t *testing.T, result string)
	}{
		{
			name:        "empty name",
			invalidType: InvalidSensorNameEmpty,
			validator: func(t *testing.T, result string) {
				assert.Empty(t, result)
			},
		},
		{
			name:        "too long name",
			invalidType: InvalidSensorNameTooLong,
			validator: func(t *testing.T, result string) {
				assert.Greater(t, len(result), 100)
				assert.Equal(t, strings.Repeat("x", 101), result)
			},
		},
		{
			name:        "whitespace name",
			invalidType: InvalidSensorNameWhitespace,
			validator: func(t *testing.T, result string) {
				assert.Equal(t, "   ", result)
				assert.Equal(t, strings.TrimSpace(result), "")
			},
		},
		{
			name:        "special chars name",
			invalidType: InvalidSensorNameSpecialChars,
			validator: func(t *testing.T, result string) {
				assert.Contains(t, result, "\x00") // Null character
				assert.Equal(t, "invalid\x00name", result)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := FuzzInvalidSensorName(tt.invalidType)
			tt.validator(t, result)
		})
	}
}

func TestFuzzValidDescription(t *testing.T) {
	for i := 0; i < 50; i++ {
		desc := FuzzValidDescription()

		assert.NotEmpty(t, desc)
		assert.Greater(t, len(desc), 10)      // Should be meaningful length
		assert.LessOrEqual(t, len(desc), 200) // Should be reasonable length
	}
}

func TestFuzzValidSensorType(t *testing.T) {
	for i := 0; i < 50; i++ {
		sensorType := FuzzValidSensorType()

		assert.Contains(t, SensorTypes, sensorType)
		assert.NotEqual(t, sensor.SensorTypeUnspecified, sensorType)
	}
}

func TestFuzzInvalidSensorType(t *testing.T) {
	tests := []struct {
		name        string
		invalidType InvalidSensorTypeType
		validator   func(t *testing.T, result sensor.SensorType)
	}{
		{
			name:        "unspecified type",
			invalidType: InvalidSensorTypeUnspecified,
			validator: func(t *testing.T, result sensor.SensorType) {
				assert.Equal(t, sensor.SensorTypeUnspecified, result)
			},
		},
		{
			name:        "negative type",
			invalidType: InvalidSensorTypeNegative,
			validator: func(t *testing.T, result sensor.SensorType) {
				assert.Equal(t, sensor.SensorType(-1), result)
			},
		},
		{
			name:        "out of range type",
			invalidType: InvalidSensorTypeOutOfRange,
			validator: func(t *testing.T, result sensor.SensorType) {
				assert.Equal(t, sensor.SensorType(999), result)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := FuzzInvalidSensorType(tt.invalidType)
			tt.validator(t, result)
		})
	}
}

func TestFuzzValidSensorStatus(t *testing.T) {
	for i := 0; i < 50; i++ {
		status := FuzzValidSensorStatus()
		assert.Contains(t, SensorStatuses, status)
	}
}

func TestFuzzValidCoordinates(t *testing.T) {
	for i := 0; i < 100; i++ {
		coords := FuzzValidCoordinates()

		assert.NotNil(t, coords)
		assert.GreaterOrEqual(t, coords.Latitude, -90.0)
		assert.LessOrEqual(t, coords.Latitude, 90.0)
		assert.GreaterOrEqual(t, coords.Longitude, -180.0)
		assert.LessOrEqual(t, coords.Longitude, 180.0)
		assert.GreaterOrEqual(t, coords.Altitude, 0.0)
		assert.LessOrEqual(t, coords.Altitude, 8848.0) // Mount Everest height
	}
}

func TestFuzzInvalidCoordinates(t *testing.T) {
	tests := []struct {
		name        string
		invalidType InvalidCoordinatesType
		validator   func(t *testing.T, result *sensor.Coordinates)
	}{
		{
			name:        "latitude too high",
			invalidType: InvalidCoordinatesLatitudeTooHigh,
			validator: func(t *testing.T, result *sensor.Coordinates) {
				assert.NotNil(t, result)
				assert.Greater(t, result.Latitude, 90.0)
				assert.Equal(t, 90.1, result.Latitude)
			},
		},
		{
			name:        "latitude too low",
			invalidType: InvalidCoordinatesLatitudeTooLow,
			validator: func(t *testing.T, result *sensor.Coordinates) {
				assert.NotNil(t, result)
				assert.Less(t, result.Latitude, -90.0)
				assert.Equal(t, -90.1, result.Latitude)
			},
		},
		{
			name:        "longitude too high",
			invalidType: InvalidCoordinatesLongitudeTooHigh,
			validator: func(t *testing.T, result *sensor.Coordinates) {
				assert.NotNil(t, result)
				assert.Greater(t, result.Longitude, 180.0)
				assert.Equal(t, 180.1, result.Longitude)
			},
		},
		{
			name:        "longitude too low",
			invalidType: InvalidCoordinatesLongitudeTooLow,
			validator: func(t *testing.T, result *sensor.Coordinates) {
				assert.NotNil(t, result)
				assert.Less(t, result.Longitude, -180.0)
				assert.Equal(t, -180.1, result.Longitude)
			},
		},
		{
			name:        "nil coordinates",
			invalidType: InvalidCoordinatesNil,
			validator: func(t *testing.T, result *sensor.Coordinates) {
				assert.Nil(t, result)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := FuzzInvalidCoordinates(tt.invalidType)
			tt.validator(t, result)
		})
	}
}

func TestFuzzValidOwnerID(t *testing.T) {
	for i := 0; i < 50; i++ {
		ownerID := FuzzValidOwnerID()

		assert.NotEmpty(t, ownerID)
		assert.Contains(t, ownerID, "-")

		parts := strings.Split(ownerID, "-")
		assert.Len(t, parts, 2)
		assert.Contains(t, []string{"user", "org", "team", "project"}, parts[0])
	}
}

func TestFuzzValidMetadata(t *testing.T) {
	for i := 0; i < 50; i++ {
		metadata := FuzzValidMetadata()

		assert.NotNil(t, metadata)
		assert.GreaterOrEqual(t, len(metadata), 1)
		assert.LessOrEqual(t, len(metadata), 5)

		// Check that keys and values are from expected sets
		validKeys := []string{"region", "zone", "environment", "project", "version", "team"}
		validValues := []string{"us-west", "prod", "staging", "dev", "v1.0", "v2.1", "backend", "frontend"}

		for key, value := range metadata {
			assert.Contains(t, validKeys, key)
			assert.Contains(t, validValues, value)
		}
	}
}

func TestFuzzValidBatteryLevel(t *testing.T) {
	for i := 0; i < 100; i++ {
		level := FuzzValidBatteryLevel()

		assert.GreaterOrEqual(t, level, 0.0)
		assert.LessOrEqual(t, level, 100.0)
	}
}

func TestFuzzValidFirmwareVersion(t *testing.T) {
	for i := 0; i < 50; i++ {
		version := FuzzValidFirmwareVersion()

		assert.NotEmpty(t, version)
		assert.Regexp(t, `^\d+\.\d+\.\d+$`, version) // Should match semantic version pattern

		parts := strings.Split(version, ".")
		assert.Len(t, parts, 3)
	}
}

func TestFuzzValidSensorID(t *testing.T) {
	for i := 0; i < 50; i++ {
		id := FuzzValidSensorID()

		assert.NotEmpty(t, id)
		// Should be a valid UUID
		_, err := uuid.Parse(id)
		assert.NoError(t, err)
	}
}

func TestFuzzValidTimestamp(t *testing.T) {
	now := time.Now()
	oneYearAgo := now.AddDate(-1, 0, 0)

	for i := 0; i < 50; i++ {
		timestamp := FuzzValidTimestamp()

		assert.True(t, timestamp.After(oneYearAgo) || timestamp.Equal(oneYearAgo), "Timestamp %v should be after or equal to %v", timestamp, oneYearAgo)
		assert.True(t, timestamp.Before(now.Add(time.Second)) || timestamp.Equal(now), "Timestamp %v should be before or equal to %v", timestamp, now)
	}
}

func TestFuzzValidSensor(t *testing.T) {
	for i := 0; i < 20; i++ {
		sensorEntity := FuzzValidSensor()

		assert.NotNil(t, sensorEntity)
		assert.NotEmpty(t, sensorEntity.ID)
		assert.NotEmpty(t, sensorEntity.Name)
		assert.NotEmpty(t, sensorEntity.Description)
		assert.NotEqual(t, sensor.SensorTypeUnspecified, sensorEntity.Type)
		assert.Contains(t, SensorStatuses, sensorEntity.Status)
		assert.NotNil(t, sensorEntity.Location)
		assert.NotZero(t, sensorEntity.CreatedAt)
		assert.NotZero(t, sensorEntity.UpdatedAt)
		assert.NotZero(t, sensorEntity.LastSeen)
		assert.NotNil(t, sensorEntity.Metadata)
		assert.GreaterOrEqual(t, sensorEntity.BatteryLevel, 0.0)
		assert.LessOrEqual(t, sensorEntity.BatteryLevel, 100.0)
		assert.NotEmpty(t, sensorEntity.FirmwareVersion)
		assert.NotEmpty(t, sensorEntity.OwnerID)

		// Validate UUID
		_, err := uuid.Parse(sensorEntity.ID)
		assert.NoError(t, err)

		// Validate coordinates
		assert.GreaterOrEqual(t, sensorEntity.Location.Latitude, -90.0)
		assert.LessOrEqual(t, sensorEntity.Location.Latitude, 90.0)
		assert.GreaterOrEqual(t, sensorEntity.Location.Longitude, -180.0)
		assert.LessOrEqual(t, sensorEntity.Location.Longitude, 180.0)
	}
}

func TestFuzzValidBoundingBox(t *testing.T) {
	for i := 0; i < 50; i++ {
		bbox := FuzzValidBoundingBox()

		assert.NotNil(t, bbox)
		assert.NotNil(t, bbox.Southwest)
		assert.NotNil(t, bbox.Northeast)

		// Southwest should be actually southwest of Northeast
		assert.LessOrEqual(t, bbox.Southwest.Latitude, bbox.Northeast.Latitude)
		assert.LessOrEqual(t, bbox.Southwest.Longitude, bbox.Northeast.Longitude)

		// Coordinates should be valid
		assert.GreaterOrEqual(t, bbox.Southwest.Latitude, -90.0)
		assert.LessOrEqual(t, bbox.Southwest.Latitude, 90.0)
		assert.GreaterOrEqual(t, bbox.Southwest.Longitude, -180.0)
		assert.LessOrEqual(t, bbox.Southwest.Longitude, 180.0)

		assert.GreaterOrEqual(t, bbox.Northeast.Latitude, -90.0)
		assert.LessOrEqual(t, bbox.Northeast.Latitude, 90.0)
		assert.GreaterOrEqual(t, bbox.Northeast.Longitude, -180.0)
		assert.LessOrEqual(t, bbox.Northeast.Longitude, 180.0)
	}
}

func TestFuzzValidRadiusSearch(t *testing.T) {
	for i := 0; i < 50; i++ {
		radiusSearch := FuzzValidRadiusSearch()

		assert.NotNil(t, radiusSearch)
		assert.NotNil(t, radiusSearch.Center)
		assert.Greater(t, radiusSearch.RadiusMeters, 0.0)
		assert.LessOrEqual(t, radiusSearch.RadiusMeters, 100000.0) // Up to 100km

		// Center coordinates should be valid
		assert.GreaterOrEqual(t, radiusSearch.Center.Latitude, -90.0)
		assert.LessOrEqual(t, radiusSearch.Center.Latitude, 90.0)
		assert.GreaterOrEqual(t, radiusSearch.Center.Longitude, -180.0)
		assert.LessOrEqual(t, radiusSearch.Center.Longitude, 180.0)
	}
}

func TestFuzzValidPolygonSearch(t *testing.T) {
	for i := 0; i < 20; i++ {
		polygonSearch := FuzzValidPolygonSearch()

		assert.NotNil(t, polygonSearch)
		assert.NotNil(t, polygonSearch.Vertices)
		assert.GreaterOrEqual(t, len(polygonSearch.Vertices), 3) // Minimum for polygon
		assert.LessOrEqual(t, len(polygonSearch.Vertices), 8)    // Maximum generated

		// All vertices should have valid coordinates
		for _, vertex := range polygonSearch.Vertices {
			assert.NotNil(t, vertex)
			assert.GreaterOrEqual(t, vertex.Latitude, -90.0)
			assert.LessOrEqual(t, vertex.Latitude, 90.0)
			assert.GreaterOrEqual(t, vertex.Longitude, -180.0)
			assert.LessOrEqual(t, vertex.Longitude, 180.0)
		}
	}
}

// Test constants and data structures
func TestAnimalNames(t *testing.T) {
	assert.NotEmpty(t, AnimalNames)
	assert.GreaterOrEqual(t, len(AnimalNames), 10) // Should have reasonable number of names

	// Each name should be non-empty
	for _, name := range AnimalNames {
		assert.NotEmpty(t, name)
		assert.Equal(t, name, strings.TrimSpace(name)) // Should not have leading/trailing spaces
	}
}

func TestSensorTypes(t *testing.T) {
	assert.NotEmpty(t, SensorTypes)
	assert.Contains(t, SensorTypes, sensor.SensorTypeGPSTracker)
	assert.Contains(t, SensorTypes, sensor.SensorTypeWeatherStation)
	assert.Contains(t, SensorTypes, sensor.SensorTypeVehicleTracker)
	assert.Contains(t, SensorTypes, sensor.SensorTypeIOTDevice)

	// Should not contain unspecified type
	assert.NotContains(t, SensorTypes, sensor.SensorTypeUnspecified)
}

func TestSensorStatuses(t *testing.T) {
	assert.NotEmpty(t, SensorStatuses)
	assert.Contains(t, SensorStatuses, sensor.SensorStatusActive)
	assert.Contains(t, SensorStatuses, sensor.SensorStatusInactive)
	assert.Contains(t, SensorStatuses, sensor.SensorStatusMaintenance)
	assert.Contains(t, SensorStatuses, sensor.SensorStatusError)
}

// Test randomness and distribution
func TestFuzzRandomnessDistribution(t *testing.T) {
	t.Run("sensor names use different animals", func(t *testing.T) {
		usedAnimals := make(map[string]bool)

		for i := 0; i < 100; i++ {
			name := FuzzValidSensorName()
			animal := strings.Split(name, "-")[0]
			usedAnimals[animal] = true
		}

		// Should use multiple different animals
		assert.GreaterOrEqual(t, len(usedAnimals), 5)
	})

	t.Run("sensor types are varied", func(t *testing.T) {
		usedTypes := make(map[sensor.SensorType]bool)

		for i := 0; i < 100; i++ {
			sensorType := FuzzValidSensorType()
			usedTypes[sensorType] = true
		}

		// Should use multiple different types
		assert.GreaterOrEqual(t, len(usedTypes), 2)
	})

	t.Run("coordinates cover different regions", func(t *testing.T) {
		positiveLatCount := 0
		negativeLatCount := 0
		positiveLngCount := 0
		negativeLngCount := 0

		for i := 0; i < 100; i++ {
			coords := FuzzValidCoordinates()
			if coords.Latitude > 0 {
				positiveLatCount++
			} else {
				negativeLatCount++
			}
			if coords.Longitude > 0 {
				positiveLngCount++
			} else {
				negativeLngCount++
			}
		}

		// Should have reasonable distribution (not all in one quadrant)
		assert.Greater(t, positiveLatCount, 10)
		assert.Greater(t, negativeLatCount, 10)
		assert.Greater(t, positiveLngCount, 10)
		assert.Greater(t, negativeLngCount, 10)
	})
}

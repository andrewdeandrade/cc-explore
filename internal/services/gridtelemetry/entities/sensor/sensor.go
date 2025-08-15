package sensor

import (
	"time"
)

// Sensor represents the business entity for a GPS sensor
type Sensor struct {
	ID              string
	Name            string
	Description     string
	Type            SensorType
	Status          SensorStatus
	Location        *Coordinates
	CreatedAt       time.Time
	UpdatedAt       time.Time
	LastSeen        time.Time
	Metadata        map[string]string
	BatteryLevel    float64
	FirmwareVersion string
	OwnerID         string
	Tenancy         string
	Version         int64 // For optimistic locking
}

// SensorType represents the type of sensor
type SensorType int32

const (
	SensorTypeUnspecified    SensorType = 0
	SensorTypeGPSTracker     SensorType = 1
	SensorTypeWeatherStation SensorType = 2
	SensorTypeVehicleTracker SensorType = 3
	SensorTypeIOTDevice      SensorType = 4
)

// SensorStatus represents the operational status of a sensor
type SensorStatus int32

const (
	SensorStatusUnspecified SensorStatus = 0
	SensorStatusActive      SensorStatus = 1
	SensorStatusInactive    SensorStatus = 2
	SensorStatusMaintenance SensorStatus = 3
	SensorStatusError       SensorStatus = 4
)

// SortOrder for query results
type SortOrder int32

const (
	SortOrderUnspecified SortOrder = 0
	SortOrderAsc         SortOrder = 1
	SortOrderDesc        SortOrder = 2
)

// Coordinates represents GPS coordinates
type Coordinates struct {
	Latitude  float64
	Longitude float64
	Altitude  float64
}

// BoundingBox represents a rectangular geographic area
type BoundingBox struct {
	Southwest *Coordinates
	Northeast *Coordinates
}

// RadiusSearch represents a circular geographic search
type RadiusSearch struct {
	Center       *Coordinates
	RadiusMeters float64
}

// PolygonSearch represents a polygon-based geographic search
type PolygonSearch struct {
	Vertices []*Coordinates
}

// SpatialQuery represents different types of spatial queries
type SpatialQuery struct {
	BoundingBox   *BoundingBox
	RadiusSearch  *RadiusSearch
	PolygonSearch *PolygonSearch
}

// SensorUpdates represents fields that can be updated
type SensorUpdates struct {
	ID              string
	Name            *string
	Description     *string
	Status          *SensorStatus
	Location        *Coordinates
	Metadata        map[string]string
	BatteryLevel    *float64
	FirmwareVersion *string
	ExpectedVersion int64 // For optimistic locking - must match current version
}

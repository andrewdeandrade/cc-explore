package sensor

import (
	"time"
)

// SensorFilters represents filtering options for sensor queries
type SensorFilters struct {
	OwnerID      string
	Statuses     []SensorStatus
	Types        []SensorType
	BoundingBox  *BoundingBox
	NamePrefix   string
	UpdatedAfter time.Time
	SortBy       string
	SortOrder    SortOrder
	PageSize     int32
	PageToken    string
}

// SensorListResult represents the result of a sensor list operation
type SensorListResult struct {
	Sensors       []*Sensor
	NextPageToken string
	TotalCount    int64
	HasMore       bool
}

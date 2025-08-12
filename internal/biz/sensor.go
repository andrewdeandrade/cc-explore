package biz

import (
	"context"
	"time"

	"github.com/go-kratos/kratos/v2/log"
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
}

// SensorType represents the type of sensor
type SensorType int32

const (
	SensorTypeUnspecified  SensorType = 0
	SensorTypeGPSTracker   SensorType = 1
	SensorTypeWeatherStation SensorType = 2
	SensorTypeVehicleTracker SensorType = 3
	SensorTypeIOTDevice    SensorType = 4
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
}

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

// SensorRepo defines the repository interface for sensor operations
type SensorRepo interface {
	CreateSensor(ctx context.Context, sensor *Sensor) (*Sensor, error)
	GetSensor(ctx context.Context, id string) (*Sensor, error)
	UpdateSensor(ctx context.Context, updates *SensorUpdates) (*Sensor, error)
	DeleteSensor(ctx context.Context, id string) error
	ListSensors(ctx context.Context, filters *SensorFilters) (*SensorListResult, error)
	SearchSensors(ctx context.Context, query *SpatialQuery, filters *SensorFilters) (*SensorListResult, error)
}

// SensorUsecase encapsulates the business logic for sensor operations
type SensorUsecase struct {
	repo SensorRepo
	log  *log.Helper
}

// NewSensorUsecase creates a new sensor use case
func NewSensorUsecase(repo SensorRepo, logger log.Logger) *SensorUsecase {
	helper := log.NewHelper(logger)
	uc := &SensorUsecase{
		repo: repo,
		log:  helper,
	}
	
	helper.Info("Sensor use case initialized successfully")
	return uc
}

// CreateSensor creates a new sensor
func (uc *SensorUsecase) CreateSensor(ctx context.Context, sensor *Sensor) (*Sensor, error) {
	// Validate input
	if err := uc.validateSensorInput(sensor); err != nil {
		return nil, err
	}
	
	// Set default values
	now := time.Now()
	sensor.CreatedAt = now
	sensor.UpdatedAt = now
	sensor.LastSeen = now
	sensor.Status = SensorStatusActive
	
	// Generate UUIDv7 for ID (will be handled by repository)
	
	uc.log.WithContext(ctx).Infow("Creating sensor", "name", sensor.Name, "type", sensor.Type)
	
	return uc.repo.CreateSensor(ctx, sensor)
}

// GetSensor retrieves a sensor by ID
func (uc *SensorUsecase) GetSensor(ctx context.Context, id string) (*Sensor, error) {
	if id == "" {
		return nil, NewValidationError("id is required")
	}
	
	uc.log.WithContext(ctx).Infow("Getting sensor", "id", id)
	
	return uc.repo.GetSensor(ctx, id)
}

// UpdateSensor updates an existing sensor
func (uc *SensorUsecase) UpdateSensor(ctx context.Context, updates *SensorUpdates) (*Sensor, error) {
	if updates.ID == "" {
		return nil, NewValidationError("id is required")
	}
	
	// Validate location if provided
	if updates.Location != nil {
		if err := uc.validateCoordinates(updates.Location); err != nil {
			return nil, err
		}
	}
	
	uc.log.WithContext(ctx).Infow("Updating sensor", "id", updates.ID)
	
	return uc.repo.UpdateSensor(ctx, updates)
}

// DeleteSensor removes a sensor
func (uc *SensorUsecase) DeleteSensor(ctx context.Context, id string) error {
	if id == "" {
		return NewValidationError("id is required")
	}
	
	uc.log.WithContext(ctx).Infow("Deleting sensor", "id", id)
	
	return uc.repo.DeleteSensor(ctx, id)
}

// ListSensors lists sensors with filtering and pagination
func (uc *SensorUsecase) ListSensors(ctx context.Context, filters *SensorFilters) (*SensorListResult, error) {
	// Set default page size
	if filters.PageSize <= 0 {
		filters.PageSize = 50
	} else if filters.PageSize > 1000 {
		filters.PageSize = 1000
	}
	
	uc.log.WithContext(ctx).Infow("Listing sensors", "filters", filters)
	
	return uc.repo.ListSensors(ctx, filters)
}

// SearchSensors performs spatial queries on sensor locations
func (uc *SensorUsecase) SearchSensors(ctx context.Context, query *SpatialQuery, filters *SensorFilters) (*SensorListResult, error) {
	// Validate spatial query
	if err := uc.validateSpatialQuery(query); err != nil {
		return nil, err
	}
	
	// Set default page size
	if filters.PageSize <= 0 {
		filters.PageSize = 50
	} else if filters.PageSize > 1000 {
		filters.PageSize = 1000
	}
	
	uc.log.WithContext(ctx).Infow("Searching sensors", "query", query, "filters", filters)
	
	return uc.repo.SearchSensors(ctx, query, filters)
}

// validateSensorInput validates sensor creation input
func (uc *SensorUsecase) validateSensorInput(sensor *Sensor) error {
	if sensor.Name == "" {
		return NewValidationError("name is required")
	}
	
	if len(sensor.Name) > 100 {
		return NewValidationError("name must be 100 characters or less")
	}
	
	if sensor.Type == SensorTypeUnspecified {
		return NewValidationError("type is required")
	}
	
	if sensor.Location == nil {
		return NewValidationError("location is required")
	}
	
	if err := uc.validateCoordinates(sensor.Location); err != nil {
		return err
	}
	
	if sensor.OwnerID == "" {
		return NewValidationError("owner_id is required")
	}
	
	return nil
}

// validateCoordinates validates GPS coordinates
func (uc *SensorUsecase) validateCoordinates(coords *Coordinates) error {
	if coords.Latitude < -90.0 || coords.Latitude > 90.0 {
		return NewValidationError("latitude must be between -90.0 and 90.0")
	}
	
	if coords.Longitude < -180.0 || coords.Longitude > 180.0 {
		return NewValidationError("longitude must be between -180.0 and 180.0")
	}
	
	return nil
}

// validateSpatialQuery validates spatial query parameters
func (uc *SensorUsecase) validateSpatialQuery(query *SpatialQuery) error {
	if query.BoundingBox == nil && query.RadiusSearch == nil && query.PolygonSearch == nil {
		return NewValidationError("at least one spatial query type must be specified")
	}
	
	if query.BoundingBox != nil {
		if err := uc.validateCoordinates(query.BoundingBox.Southwest); err != nil {
			return err
		}
		if err := uc.validateCoordinates(query.BoundingBox.Northeast); err != nil {
			return err
		}
		if err := uc.validateBoundingBox(query.BoundingBox); err != nil {
			return err
		}
	}
	
	if query.RadiusSearch != nil {
		if err := uc.validateCoordinates(query.RadiusSearch.Center); err != nil {
			return err
		}
		if query.RadiusSearch.RadiusMeters <= 0 {
			return NewValidationError("radius must be greater than 0")
		}
	}
	
	if query.PolygonSearch != nil {
		if len(query.PolygonSearch.Vertices) < 3 {
			return NewValidationError("polygon must have at least 3 vertices")
		}
		for _, vertex := range query.PolygonSearch.Vertices {
			if err := uc.validateCoordinates(vertex); err != nil {
				return err
			}
		}
	}
	
	return nil
}

// validateBoundingBox validates that a bounding box has correct geometry
func (uc *SensorUsecase) validateBoundingBox(bbox *BoundingBox) error {
	// Southwest corner should be below and to the left of Northeast corner
	if bbox.Southwest.Latitude >= bbox.Northeast.Latitude {
		return NewValidationError("invalid bounding box: southwest latitude must be less than northeast latitude")
	}
	if bbox.Southwest.Longitude >= bbox.Northeast.Longitude {
		return NewValidationError("invalid bounding box: southwest longitude must be less than northeast longitude")
	}
	return nil
}
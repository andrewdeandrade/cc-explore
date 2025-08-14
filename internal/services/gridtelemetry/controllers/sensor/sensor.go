package sensor

import (
	"context"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/jonboulle/clockwork"

	"github.com/andrewdeandrade/gridtelemetry/internal/services/gridtelemetry/entities/sensor"
	"github.com/andrewdeandrade/gridtelemetry/internal/services/gridtelemetry/errors"
)

// SensorGateway defines the repository interface for sensor operations
type SensorGateway interface {
	CreateSensor(ctx context.Context, sensor *sensor.Sensor) (*sensor.Sensor, error)
	GetSensor(ctx context.Context, id string) (*sensor.Sensor, error)
	UpdateSensor(ctx context.Context, updates *sensor.SensorUpdates) (*sensor.Sensor, error)
	DeleteSensor(ctx context.Context, id string) error
	ListSensors(ctx context.Context, filters *sensor.SensorFilters) (*sensor.SensorListResult, error)
	SearchSensors(ctx context.Context, query *sensor.SpatialQuery, filters *sensor.SensorFilters) (*sensor.SensorListResult, error)
}

// SensorController encapsulates the business logic for sensor operations
type SensorController struct {
	gateway SensorGateway
	clock   clockwork.Clock
	log     *log.Helper
}

// SensorControllerParams holds the parameters for creating a new SensorController
type SensorControllerParams struct {
	Gateway SensorGateway
	Clock   clockwork.Clock
	Logger  log.Logger
}

// NewSensorController creates a new sensor controller
func NewSensorController(p SensorControllerParams) *SensorController {
	helper := log.NewHelper(p.Logger)
	uc := &SensorController{
		gateway: p.Gateway,
		clock:   p.Clock,
		log:     helper,
	}

	helper.Info("Sensor controller initialized successfully")
	return uc
}

// CreateSensor creates a new sensor
func (uc *SensorController) CreateSensor(ctx context.Context, sensorEntity *sensor.Sensor) (*sensor.Sensor, error) {
	// Validate input
	if err := uc.validateSensorInput(sensorEntity); err != nil {
		return nil, err
	}

	// Set default values
	now := uc.clock.Now()
	sensorEntity.CreatedAt = now
	sensorEntity.UpdatedAt = now
	sensorEntity.LastSeen = now
	sensorEntity.Status = sensor.SensorStatusActive

	// Generate UUIDv7 for ID (will be handled by repository)

	uc.log.WithContext(ctx).Infow("Creating sensor", "name", sensorEntity.Name, "type", sensorEntity.Type)

	return uc.gateway.CreateSensor(ctx, sensorEntity)
}

// GetSensor retrieves a sensor by ID
func (uc *SensorController) GetSensor(ctx context.Context, id string) (*sensor.Sensor, error) {
	if id == "" {
		return nil, errors.NewValidationError("id is required")
	}

	uc.log.WithContext(ctx).Infow("Getting sensor", "id", id)

	return uc.gateway.GetSensor(ctx, id)
}

// UpdateSensor updates an existing sensor
func (uc *SensorController) UpdateSensor(ctx context.Context, updates *sensor.SensorUpdates) (*sensor.Sensor, error) {
	if updates.ID == "" {
		return nil, errors.NewValidationError("id is required")
	}

	// Validate location if provided
	if updates.Location != nil {
		if err := uc.validateCoordinates(updates.Location); err != nil {
			return nil, err
		}
	}

	uc.log.WithContext(ctx).Infow("Updating sensor", "id", updates.ID)

	return uc.gateway.UpdateSensor(ctx, updates)
}

// DeleteSensor removes a sensor
func (uc *SensorController) DeleteSensor(ctx context.Context, id string) error {
	if id == "" {
		return errors.NewValidationError("id is required")
	}

	uc.log.WithContext(ctx).Infow("Deleting sensor", "id", id)

	return uc.gateway.DeleteSensor(ctx, id)
}

// ListSensors lists sensors with filtering and pagination
func (uc *SensorController) ListSensors(ctx context.Context, filters *sensor.SensorFilters) (*sensor.SensorListResult, error) {
	// Set default page size
	if filters.PageSize <= 0 {
		filters.PageSize = 50
	} else if filters.PageSize > 1000 {
		filters.PageSize = 1000
	}

	uc.log.WithContext(ctx).Infow("Listing sensors", "filters", filters)

	return uc.gateway.ListSensors(ctx, filters)
}

// SearchSensors performs spatial queries on sensor locations
func (uc *SensorController) SearchSensors(ctx context.Context, query *sensor.SpatialQuery, filters *sensor.SensorFilters) (*sensor.SensorListResult, error) {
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

	return uc.gateway.SearchSensors(ctx, query, filters)
}

// validateSensorInput validates sensor creation input
func (uc *SensorController) validateSensorInput(sensorEntity *sensor.Sensor) error {
	if sensorEntity.Name == "" {
		return errors.NewValidationError("name is required")
	}

	if len(sensorEntity.Name) > 100 {
		return errors.NewValidationError("name must be 100 characters or less")
	}

	if sensorEntity.Type == sensor.SensorTypeUnspecified {
		return errors.NewValidationError("type is required")
	}

	if sensorEntity.Location == nil {
		return errors.NewValidationError("location is required")
	}

	if err := uc.validateCoordinates(sensorEntity.Location); err != nil {
		return err
	}

	if sensorEntity.OwnerID == "" {
		return errors.NewValidationError("owner_id is required")
	}

	return nil
}

// validateCoordinates validates GPS coordinates
func (uc *SensorController) validateCoordinates(coords *sensor.Coordinates) error {
	if coords.Latitude < -90.0 || coords.Latitude > 90.0 {
		return errors.NewValidationError("latitude must be between -90.0 and 90.0")
	}

	if coords.Longitude < -180.0 || coords.Longitude > 180.0 {
		return errors.NewValidationError("longitude must be between -180.0 and 180.0")
	}

	return nil
}

// validateSpatialQuery validates spatial query parameters
func (uc *SensorController) validateSpatialQuery(query *sensor.SpatialQuery) error {
	if !hasSpatialQueryType(query) {
		return errors.NewValidationError("at least one spatial query type must be specified")
	}

	validators := []func() error{
		func() error { return uc.validateBoundingBoxQuery(query.BoundingBox) },
		func() error { return uc.validateRadiusQuery(query.RadiusSearch) },
		func() error { return uc.validatePolygonQuery(query.PolygonSearch) },
	}

	for _, validator := range validators {
		if err := validator(); err != nil {
			return err
		}
	}

	return nil
}

// hasSpatialQueryType checks if at least one spatial query type is specified
func hasSpatialQueryType(query *sensor.SpatialQuery) bool {
	return query.BoundingBox != nil || query.RadiusSearch != nil || query.PolygonSearch != nil
}

// validateBoundingBoxQuery validates bounding box query parameters
func (uc *SensorController) validateBoundingBoxQuery(bbox *sensor.BoundingBox) error {
	if bbox == nil {
		return nil
	}

	if err := uc.validateCoordinates(bbox.Southwest); err != nil {
		return err
	}
	if err := uc.validateCoordinates(bbox.Northeast); err != nil {
		return err
	}
	return uc.validateBoundingBox(bbox)
}

// validateRadiusQuery validates radius search query parameters
func (uc *SensorController) validateRadiusQuery(radiusSearch *sensor.RadiusSearch) error {
	if radiusSearch == nil {
		return nil
	}

	if err := uc.validateCoordinates(radiusSearch.Center); err != nil {
		return err
	}
	if radiusSearch.RadiusMeters <= 0 {
		return errors.NewValidationError("radius must be greater than 0")
	}
	return nil
}

// validatePolygonQuery validates polygon search query parameters
func (uc *SensorController) validatePolygonQuery(polygonSearch *sensor.PolygonSearch) error {
	if polygonSearch == nil {
		return nil
	}

	if len(polygonSearch.Vertices) < 3 {
		return errors.NewValidationError("polygon must have at least 3 vertices")
	}

	for _, vertex := range polygonSearch.Vertices {
		if err := uc.validateCoordinates(vertex); err != nil {
			return err
		}
	}
	return nil
}

// validateBoundingBox validates that a bounding box has correct geometry
func (uc *SensorController) validateBoundingBox(bbox *sensor.BoundingBox) error {
	// Southwest corner should be below and to the left of Northeast corner
	if bbox.Southwest.Latitude >= bbox.Northeast.Latitude {
		return errors.NewValidationError("invalid bounding box: southwest latitude must be less than northeast latitude")
	}
	if bbox.Southwest.Longitude >= bbox.Northeast.Longitude {
		return errors.NewValidationError("invalid bounding box: southwest longitude must be less than northeast longitude")
	}
	return nil
}

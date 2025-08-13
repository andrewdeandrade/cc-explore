package biz

import (
	"context"
	"time"

	"github.com/go-kratos/kratos/v2/log"

	"github.com/andrewdeandrade/gridtelemetry/internal/services/gridtelemetry/errors"
	"github.com/andrewdeandrade/gridtelemetry/internal/services/gridtelemetry/types"
)

// SensorRepo defines the repository interface for sensor operations
type SensorRepo interface {
	CreateSensor(ctx context.Context, sensor *types.Sensor) (*types.Sensor, error)
	GetSensor(ctx context.Context, id string) (*types.Sensor, error)
	UpdateSensor(ctx context.Context, updates *types.SensorUpdates) (*types.Sensor, error)
	DeleteSensor(ctx context.Context, id string) error
	ListSensors(ctx context.Context, filters *types.SensorFilters) (*types.SensorListResult, error)
	SearchSensors(ctx context.Context, query *types.SpatialQuery, filters *types.SensorFilters) (*types.SensorListResult, error)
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
func (uc *SensorUsecase) CreateSensor(ctx context.Context, sensor *types.Sensor) (*types.Sensor, error) {
	// Validate input
	if err := uc.validateSensorInput(sensor); err != nil {
		return nil, err
	}

	// Set default values
	now := time.Now()
	sensor.CreatedAt = now
	sensor.UpdatedAt = now
	sensor.LastSeen = now
	sensor.Status = types.SensorStatusActive

	// Generate UUIDv7 for ID (will be handled by repository)

	uc.log.WithContext(ctx).Infow("Creating sensor", "name", sensor.Name, "type", sensor.Type)

	return uc.repo.CreateSensor(ctx, sensor)
}

// GetSensor retrieves a sensor by ID
func (uc *SensorUsecase) GetSensor(ctx context.Context, id string) (*types.Sensor, error) {
	if id == "" {
		return nil, errors.NewValidationError("id is required")
	}

	uc.log.WithContext(ctx).Infow("Getting sensor", "id", id)

	return uc.repo.GetSensor(ctx, id)
}

// UpdateSensor updates an existing sensor
func (uc *SensorUsecase) UpdateSensor(ctx context.Context, updates *types.SensorUpdates) (*types.Sensor, error) {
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

	return uc.repo.UpdateSensor(ctx, updates)
}

// DeleteSensor removes a sensor
func (uc *SensorUsecase) DeleteSensor(ctx context.Context, id string) error {
	if id == "" {
		return errors.NewValidationError("id is required")
	}

	uc.log.WithContext(ctx).Infow("Deleting sensor", "id", id)

	return uc.repo.DeleteSensor(ctx, id)
}

// ListSensors lists sensors with filtering and pagination
func (uc *SensorUsecase) ListSensors(ctx context.Context, filters *types.SensorFilters) (*types.SensorListResult, error) {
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
func (uc *SensorUsecase) SearchSensors(ctx context.Context, query *types.SpatialQuery, filters *types.SensorFilters) (*types.SensorListResult, error) {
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
func (uc *SensorUsecase) validateSensorInput(sensor *types.Sensor) error {
	if sensor.Name == "" {
		return errors.NewValidationError("name is required")
	}

	if len(sensor.Name) > 100 {
		return errors.NewValidationError("name must be 100 characters or less")
	}

	if sensor.Type == types.SensorTypeUnspecified {
		return errors.NewValidationError("type is required")
	}

	if sensor.Location == nil {
		return errors.NewValidationError("location is required")
	}

	if err := uc.validateCoordinates(sensor.Location); err != nil {
		return err
	}

	if sensor.OwnerID == "" {
		return errors.NewValidationError("owner_id is required")
	}

	return nil
}

// validateCoordinates validates GPS coordinates
func (uc *SensorUsecase) validateCoordinates(coords *types.Coordinates) error {
	if coords.Latitude < -90.0 || coords.Latitude > 90.0 {
		return errors.NewValidationError("latitude must be between -90.0 and 90.0")
	}

	if coords.Longitude < -180.0 || coords.Longitude > 180.0 {
		return errors.NewValidationError("longitude must be between -180.0 and 180.0")
	}

	return nil
}

// validateSpatialQuery validates spatial query parameters
func (uc *SensorUsecase) validateSpatialQuery(query *types.SpatialQuery) error {
	if query.BoundingBox == nil && query.RadiusSearch == nil && query.PolygonSearch == nil {
		return errors.NewValidationError("at least one spatial query type must be specified")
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
			return errors.NewValidationError("radius must be greater than 0")
		}
	}

	if query.PolygonSearch != nil {
		if len(query.PolygonSearch.Vertices) < 3 {
			return errors.NewValidationError("polygon must have at least 3 vertices")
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
func (uc *SensorUsecase) validateBoundingBox(bbox *types.BoundingBox) error {
	// Southwest corner should be below and to the left of Northeast corner
	if bbox.Southwest.Latitude >= bbox.Northeast.Latitude {
		return errors.NewValidationError("invalid bounding box: southwest latitude must be less than northeast latitude")
	}
	if bbox.Southwest.Longitude >= bbox.Northeast.Longitude {
		return errors.NewValidationError("invalid bounding box: southwest longitude must be less than northeast longitude")
	}
	return nil
}
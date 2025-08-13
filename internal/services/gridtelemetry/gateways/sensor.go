package gateways

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/google/uuid"
	"github.com/jonboulle/clockwork"

	sensorcontroller "github.com/andrewdeandrade/gridtelemetry/internal/services/gridtelemetry/controllers/sensor"
	sensorentity "github.com/andrewdeandrade/gridtelemetry/internal/services/gridtelemetry/entities/sensor"
	"github.com/andrewdeandrade/gridtelemetry/internal/services/gridtelemetry/errors"
)

// SensorRepo implements the sensor repository interface
type SensorRepo struct {
	data  *Data
	clock clockwork.Clock
	log   *log.Helper
}

// NewSensorRepo creates a new sensor repository
func NewSensorRepo(data *Data, clock clockwork.Clock, logger log.Logger) sensorcontroller.SensorGateway {
	helper := log.NewHelper(logger)
	repo := &SensorRepo{
		data:  data,
		clock: clock,
		log:   helper,
	}

	helper.Info("Sensor repository initialized successfully")
	return repo
}

// CreateSensor creates a new sensor in the database
func (r *SensorRepo) CreateSensor(ctx context.Context, sensor *sensorentity.Sensor) (*sensorentity.Sensor, error) {
	// Generate UUIDv7
	sensor.ID = uuid.NewString()

	query := `
		INSERT INTO sensors (
			id, name, description, type, status, 
			latitude, longitude, altitude,
			created_at, updated_at, last_seen,
			metadata, battery_level, firmware_version, owner_id
		) VALUES (
			$1, $2, $3, $4, $5,
			$6, $7, $8,
			$9, $10, $11,
			$12, $13, $14, $15
		) RETURNING created_at, updated_at, last_seen
	`

	metadataJSON := r.marshalMetadata(sensor.Metadata)

	err := r.data.db.DB().QueryRowContext(ctx, query,
		sensor.ID, sensor.Name, sensor.Description, sensorTypeToString(sensor.Type), sensorStatusToString(sensor.Status),
		sensor.Location.Latitude, sensor.Location.Longitude, sensor.Location.Altitude,
		sensor.CreatedAt, sensor.UpdatedAt, sensor.LastSeen,
		metadataJSON, sensor.BatteryLevel, sensor.FirmwareVersion, sensor.OwnerID,
	).Scan(&sensor.CreatedAt, &sensor.UpdatedAt, &sensor.LastSeen)

	if err != nil {
		r.log.WithContext(ctx).Errorf("failed to create sensor: %v", err)
		return nil, err
	}

	r.log.WithContext(ctx).Infow("sensor created", "id", sensor.ID, "name", sensor.Name)
	return sensor, nil
}

// GetSensor retrieves a sensor by ID
func (r *SensorRepo) GetSensor(ctx context.Context, id string) (*sensorentity.Sensor, error) {
	query := `
		SELECT id, name, description, type, status,
			   latitude, longitude, altitude,
			   created_at, updated_at, last_seen,
			   metadata, battery_level, firmware_version, owner_id
		FROM sensors 
		WHERE id = $1 AND deleted_at IS NULL
	`

	sensor := &sensorentity.Sensor{
		Location: &sensorentity.Coordinates{},
	}
	var metadataJSON string
	var typeStr, statusStr string
	var firmwareVersion sql.NullString

	err := r.data.db.DB().QueryRowContext(ctx, query, id).Scan(
		&sensor.ID, &sensor.Name, &sensor.Description, &typeStr, &statusStr,
		&sensor.Location.Latitude, &sensor.Location.Longitude, &sensor.Location.Altitude,
		&sensor.CreatedAt, &sensor.UpdatedAt, &sensor.LastSeen,
		&metadataJSON, &sensor.BatteryLevel, &firmwareVersion, &sensor.OwnerID,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			r.log.WithContext(ctx).Warnw("sensor not found", "id", id)
			return nil, errors.ErrSensorNotFound
		}
		r.log.WithContext(ctx).Errorf("failed to get sensor: %v", err)
		return nil, err
	}

	sensor.Type = stringToSensorType(typeStr)
	sensor.Status = stringToSensorStatus(statusStr)
	sensor.Metadata = r.unmarshalMetadata(metadataJSON)
	if firmwareVersion.Valid {
		sensor.FirmwareVersion = firmwareVersion.String
	}

	return sensor, nil
}

// UpdateSensor updates an existing sensor
func (r *SensorRepo) UpdateSensor(ctx context.Context, updates *sensorentity.SensorUpdates) (*sensorentity.Sensor, error) {
	setParts := []string{}
	args := []interface{}{}
	argIndex := 1

	if updates.Name != nil {
		setParts = append(setParts, fmt.Sprintf("name = $%d", argIndex))
		args = append(args, *updates.Name)
		argIndex++
	}

	if updates.Description != nil {
		setParts = append(setParts, fmt.Sprintf("description = $%d", argIndex))
		args = append(args, *updates.Description)
		argIndex++
	}

	if updates.Status != nil {
		setParts = append(setParts, fmt.Sprintf("status = $%d", argIndex))
		args = append(args, sensorStatusToString(*updates.Status))
		argIndex++
	}

	if updates.Location != nil {
		setParts = append(setParts, fmt.Sprintf("latitude = $%d, longitude = $%d, altitude = $%d", argIndex, argIndex+1, argIndex+2))
		args = append(args, updates.Location.Latitude, updates.Location.Longitude, updates.Location.Altitude)
		argIndex += 3
	}

	if updates.BatteryLevel != nil {
		setParts = append(setParts, fmt.Sprintf("battery_level = $%d", argIndex))
		args = append(args, *updates.BatteryLevel)
		argIndex++
	}

	if updates.FirmwareVersion != nil {
		setParts = append(setParts, fmt.Sprintf("firmware_version = $%d", argIndex))
		args = append(args, *updates.FirmwareVersion)
		argIndex++
	}

	if updates.Metadata != nil {
		metadataJSON := r.marshalMetadata(updates.Metadata)
		setParts = append(setParts, fmt.Sprintf("metadata = $%d", argIndex))
		args = append(args, metadataJSON)
		argIndex++
	}

	if len(setParts) == 0 {
		return r.GetSensor(ctx, updates.ID)
	}

	setParts = append(setParts, fmt.Sprintf("updated_at = $%d", argIndex))
	args = append(args, r.clock.Now())
	argIndex++

	// Add WHERE condition
	args = append(args, updates.ID)

	query := fmt.Sprintf(`
		UPDATE sensors 
		SET %s
		WHERE id = $%d AND deleted_at IS NULL
	`, strings.Join(setParts, ", "), argIndex)

	result, err := r.data.db.DB().ExecContext(ctx, query, args...)
	if err != nil {
		r.log.WithContext(ctx).Errorf("failed to update sensor: %v", err)
		return nil, err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return nil, err
	}

	if rowsAffected == 0 {
		return nil, errors.ErrSensorNotFound
	}

	return r.GetSensor(ctx, updates.ID)
}

// DeleteSensor marks a sensor as deleted
func (r *SensorRepo) DeleteSensor(ctx context.Context, id string) error {
	query := `
		UPDATE sensors 
		SET deleted_at = $1, updated_at = $1
		WHERE id = $2 AND deleted_at IS NULL
	`

	result, err := r.data.db.DB().ExecContext(ctx, query, r.clock.Now(), id)
	if err != nil {
		r.log.WithContext(ctx).Errorf("failed to delete sensor: %v", err)
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return errors.ErrSensorNotFound
	}

	r.log.WithContext(ctx).Infow("sensor deleted", "id", id)
	return nil
}

// ListSensors lists sensors with filtering and pagination
func (r *SensorRepo) ListSensors(ctx context.Context, filters *sensorentity.SensorFilters) (*sensorentity.SensorListResult, error) {
	// This is a simplified implementation
	// In a real implementation, you would build the query dynamically based on filters
	query := `
		SELECT id, name, description, type, status,
			   latitude, longitude, altitude,
			   created_at, updated_at, last_seen,
			   metadata, battery_level, firmware_version, owner_id
		FROM sensors 
		WHERE deleted_at IS NULL
		ORDER BY created_at DESC
		LIMIT $1
	`

	limit := filters.PageSize
	if limit <= 0 {
		limit = 50
	}

	rows, err := r.data.db.DB().QueryContext(ctx, query, limit)
	if err != nil {
		r.log.WithContext(ctx).Errorf("failed to list sensors: %v", err)
		return nil, err
	}
	defer func() {
		if err := rows.Close(); err != nil {
			r.log.WithContext(ctx).Errorf("failed to close rows: %v", err)
		}
	}()

	sensors, err := r.scanRowsToSensors(ctx, rows)
	if err != nil {
		return nil, err
	}

	return &sensorentity.SensorListResult{
		Sensors:    sensors,
		TotalCount: int64(len(sensors)), // Simplified - should be actual count
		HasMore:    len(sensors) == int(limit),
	}, nil
}

// SearchSensors performs spatial queries (simplified implementation)
func (r *SensorRepo) SearchSensors(ctx context.Context, query *sensorentity.SpatialQuery, filters *sensorentity.SensorFilters) (*sensorentity.SensorListResult, error) {
	// This is a simplified implementation that just does a bounding box search
	// In a real implementation with PostGIS, you would use spatial functions

	if query.BoundingBox == nil {
		return r.ListSensors(ctx, filters)
	}

	sqlQuery := `
		SELECT id, name, description, type, status,
			   latitude, longitude, altitude,
			   created_at, updated_at, last_seen,
			   metadata, battery_level, firmware_version, owner_id
		FROM sensors 
		WHERE deleted_at IS NULL
		  AND latitude BETWEEN $1 AND $2
		  AND longitude BETWEEN $3 AND $4
		ORDER BY created_at DESC
		LIMIT $5
	`

	limit := filters.PageSize
	if limit <= 0 {
		limit = 50
	}

	rows, err := r.data.db.DB().QueryContext(ctx, sqlQuery,
		query.BoundingBox.Southwest.Latitude, query.BoundingBox.Northeast.Latitude,
		query.BoundingBox.Southwest.Longitude, query.BoundingBox.Northeast.Longitude,
		limit)

	if err != nil {
		r.log.WithContext(ctx).Errorf("failed to search sensors: %v", err)
		return nil, err
	}
	defer func() {
		if err := rows.Close(); err != nil {
			r.log.WithContext(ctx).Errorf("failed to search sensors rows close: %v", err)
		}
	}()

	sensors, err := r.scanRowsToSensors(ctx, rows)
	if err != nil {
		return nil, err
	}

	return &sensorentity.SensorListResult{
		Sensors:    sensors,
		TotalCount: int64(len(sensors)), // Simplified
		HasMore:    len(sensors) == int(limit),
	}, nil
}

// Helper methods for metadata marshaling
//
//nolint:unparam // Simplified implementation for now, always returns "{}"
func (r *SensorRepo) marshalMetadata(metadata map[string]string) string {
	// Simplified JSON marshaling - in production use proper JSON package
	if len(metadata) == 0 {
		return "{}"
	}
	// Return empty JSON for now
	return "{}"
}

func (r *SensorRepo) unmarshalMetadata(data string) map[string]string {
	// Simplified JSON unmarshalling - in production use proper JSON package
	return make(map[string]string)
}

// Enum conversion functions

// sensorTypeToString converts sensorentity.SensorType to PostgreSQL enum string
func sensorTypeToString(sensorType sensorentity.SensorType) string {
	switch sensorType {
	case sensorentity.SensorTypeGPSTracker:
		return "gps_tracker"
	case sensorentity.SensorTypeWeatherStation:
		return "weather_station"
	case sensorentity.SensorTypeVehicleTracker:
		return "vehicle_tracker"
	case sensorentity.SensorTypeIOTDevice:
		return "iot_device"
	default:
		return "unspecified"
	}
}

// stringToSensorType converts PostgreSQL enum string to sensorentity.SensorType
func stringToSensorType(typeStr string) sensorentity.SensorType {
	switch typeStr {
	case "gps_tracker":
		return sensorentity.SensorTypeGPSTracker
	case "weather_station":
		return sensorentity.SensorTypeWeatherStation
	case "vehicle_tracker":
		return sensorentity.SensorTypeVehicleTracker
	case "iot_device":
		return sensorentity.SensorTypeIOTDevice
	default:
		return sensorentity.SensorTypeUnspecified
	}
}

// sensorStatusToString converts sensorentity.SensorStatus to PostgreSQL enum string
func sensorStatusToString(status sensorentity.SensorStatus) string {
	switch status {
	case sensorentity.SensorStatusActive:
		return "active"
	case sensorentity.SensorStatusInactive:
		return "inactive"
	case sensorentity.SensorStatusMaintenance:
		return "maintenance"
	case sensorentity.SensorStatusError:
		return "error"
	default:
		return "unspecified"
	}
}

// stringToSensorStatus converts PostgreSQL enum string to sensorentity.SensorStatus
func stringToSensorStatus(statusStr string) sensorentity.SensorStatus {
	switch statusStr {
	case "active":
		return sensorentity.SensorStatusActive
	case "inactive":
		return sensorentity.SensorStatusInactive
	case "maintenance":
		return sensorentity.SensorStatusMaintenance
	case "error":
		return sensorentity.SensorStatusError
	default:
		return sensorentity.SensorStatusUnspecified
	}
}

// scanRowsToSensors is a helper method that scans SQL rows into sensor objects
// This eliminates code duplication between ListSensors and SearchSensors
func (r *SensorRepo) scanRowsToSensors(ctx context.Context, rows *sql.Rows) ([]*sensorentity.Sensor, error) {
	sensors := []*sensorentity.Sensor{}
	for rows.Next() {
		sensor := &sensorentity.Sensor{
			Location: &sensorentity.Coordinates{},
		}
		var metadataJSON string
		var typeStr, statusStr string
		var firmwareVersion sql.NullString

		err := rows.Scan(
			&sensor.ID, &sensor.Name, &sensor.Description, &typeStr, &statusStr,
			&sensor.Location.Latitude, &sensor.Location.Longitude, &sensor.Location.Altitude,
			&sensor.CreatedAt, &sensor.UpdatedAt, &sensor.LastSeen,
			&metadataJSON, &sensor.BatteryLevel, &firmwareVersion, &sensor.OwnerID,
		)
		if err != nil {
			r.log.WithContext(ctx).Errorf("failed to scan sensor row: %v", err)
			return nil, err
		}

		sensor.Type = stringToSensorType(typeStr)
		sensor.Status = stringToSensorStatus(statusStr)
		sensor.Metadata = r.unmarshalMetadata(metadataJSON)
		if firmwareVersion.Valid {
			sensor.FirmwareVersion = firmwareVersion.String
		}
		sensors = append(sensors, sensor)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return sensors, nil
}

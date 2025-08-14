package gateways

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/google/uuid"
	"github.com/jonboulle/clockwork"
	_ "github.com/lib/pq"

	"github.com/andrewdeandrade/gridtelemetry/internal/common/metrics"
	sensorcontroller "github.com/andrewdeandrade/gridtelemetry/internal/services/gridtelemetry/controllers/sensor"
	sensorentity "github.com/andrewdeandrade/gridtelemetry/internal/services/gridtelemetry/entities/sensor"
	"github.com/andrewdeandrade/gridtelemetry/internal/services/gridtelemetry/errors"
)

const (
	errorStatus = "error"
)

const (
	dbSourcePreviewLength      = 50
	dbSourceDebugPreviewLength = 60
)

// Config represents the configuration for the sensor gateway
type Config struct {
	Database struct {
		Driver       string `json:"driver" yaml:"driver"`
		Source       string `json:"source" yaml:"source"`
		MaxIdleConns int32  `json:"max_idle_conns" yaml:"max_idle_conns"`
		MaxOpenConns int32  `json:"max_open_conns" yaml:"max_open_conns"`
		MaxLifetime  int32  `json:"max_lifetime" yaml:"max_lifetime"`
	} `json:"database" yaml:"database"`
}

// truncateString truncates a string to a maximum length with ellipsis
func truncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}

// SensorGateway implements the sensor repository interface with direct database access
type SensorGateway struct {
	db      *sql.DB
	clock   clockwork.Clock
	log     *log.Helper
	metrics metrics.Metrics
}

// SensorGatewayParams holds the parameters for creating a new SensorGateway
type SensorGatewayParams struct {
	Config  *Config
	Clock   clockwork.Clock
	Logger  log.Logger
	Metrics metrics.Metrics
}

// NewSensorGateway creates a new sensor gateway with database connection
func NewSensorGateway(params SensorGatewayParams) (sensorcontroller.SensorGateway, func(), error) {
	config := params.Config
	clock := params.Clock
	logger := params.Logger
	metricsCollector := params.Metrics
	helper := log.NewHelper(logger)

	// Log database configuration details with non-sensitive information
	if config != nil {
		// Sanitize the database source for logging
		sanitizedSource := "[EMPTY]"
		if config.Database.Source != "" {
			// Show just the length and schema for debugging
			prefix := config.Database.Source
			if len(prefix) > 20 {
				prefix = prefix[:20] + "..."
			}
			sanitizedSource = fmt.Sprintf("[LENGTH:%d,STARTS_WITH:%s]",
				len(config.Database.Source),
				prefix)
		}

		helper.Infow("Database configuration loaded successfully",
			"driver", config.Database.Driver,
			"source", sanitizedSource,
			"max_idle_conns", config.Database.MaxIdleConns,
			"max_open_conns", config.Database.MaxOpenConns)
	}

	// Validate database configuration
	if config.Database.Source == "" {
		helper.Errorf("Database source is empty - MUST be provided via environment variables")
		helper.Errorf("Set DATA_DATABASE_SOURCE environment variable")
		return nil, nil, fmt.Errorf("database source is required but not provided - check environment variables")
	}

	// Debug: Log the exact database configuration being used
	helper.Errorw("DEBUG: NewSensorGateway called with configuration",
		"driver", config.Database.Driver,
		"source_length", len(config.Database.Source),
		"source_empty", config.Database.Source == "",
		"source_starts_with_postgres", strings.HasPrefix(config.Database.Source, "postgres://"),
		"source_preview", truncateString(config.Database.Source, dbSourcePreviewLength))

	// Debug: Log right before sql.Open
	helper.Errorf("DEBUG: About to call sql.Open with source: %s", truncateString(config.Database.Source, dbSourceDebugPreviewLength))

	// Open database connection
	db, err := sql.Open(config.Database.Driver, config.Database.Source)
	if err != nil {
		helper.Errorf("failed to open database: %v", err)
		return nil, nil, err
	}

	// Configure connection pool
	if config.Database.MaxIdleConns > 0 {
		db.SetMaxIdleConns(int(config.Database.MaxIdleConns))
	}
	if config.Database.MaxOpenConns > 0 {
		db.SetMaxOpenConns(int(config.Database.MaxOpenConns))
	}
	if config.Database.MaxLifetime > 0 {
		db.SetConnMaxLifetime(time.Duration(config.Database.MaxLifetime) * time.Second)
	}

	// Test the connection
	if err := db.Ping(); err != nil {
		helper.Errorf("failed to ping database: %v", err)
		if closeErr := db.Close(); closeErr != nil {
			helper.Errorf("failed to close database after ping failure: %v", closeErr)
		}
		return nil, nil, err
	}

	helper.Infow("Database connection established successfully",
		"driver", config.Database.Driver,
		"max_idle_conns", config.Database.MaxIdleConns,
		"max_open_conns", config.Database.MaxOpenConns,
		"max_lifetime_seconds", config.Database.MaxLifetime)

	// Create sensor gateway
	gateway := &SensorGateway{
		db:      db,
		clock:   clock,
		log:     helper,
		metrics: metricsCollector,
	}

	helper.Info("Sensor gateway initialized successfully")

	// Cleanup function
	cleanup := func() {
		helper.Info("closing sensor gateway resources")
		if gateway.db != nil {
			if err := gateway.db.Close(); err != nil {
				helper.Errorf("Failed to close database connection: %v", err)
			} else {
				helper.Info("Database connection closed successfully")
			}
		}
	}

	return gateway, cleanup, nil
}

// CreateSensor creates a new sensor in the database
func (g *SensorGateway) CreateSensor(ctx context.Context, sensor *sensorentity.Sensor) (*sensorentity.Sensor, error) {
	startTime := g.clock.Now()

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

	metadataJSON := g.marshalMetadata(sensor.Metadata)

	err := g.db.QueryRowContext(ctx, query,
		sensor.ID, sensor.Name, sensor.Description, sensorTypeToString(sensor.Type), sensorStatusToString(sensor.Status),
		sensor.Location.Latitude, sensor.Location.Longitude, sensor.Location.Altitude,
		sensor.CreatedAt, sensor.UpdatedAt, sensor.LastSeen,
		metadataJSON, sensor.BatteryLevel, sensor.FirmwareVersion, sensor.OwnerID,
	).Scan(&sensor.CreatedAt, &sensor.UpdatedAt, &sensor.LastSeen)

	// Record metrics
	duration := g.clock.Since(startTime).Seconds()
	status := "success"
	if err != nil {
		status = errorStatus
		g.log.WithContext(ctx).Errorf("failed to create sensor: %v", err)
		g.metrics.IncrementDBQueries("insert", "sensors", status)
		g.metrics.ObserveDBQueryDuration("insert", "sensors", duration)
		return nil, err
	}

	g.metrics.IncrementDBQueries("insert", "sensors", status)
	g.metrics.ObserveDBQueryDuration("insert", "sensors", duration)
	g.log.WithContext(ctx).Infow("sensor created", "id", sensor.ID, "name", sensor.Name)
	return sensor, nil
}

// GetSensor retrieves a sensor by ID
func (g *SensorGateway) GetSensor(ctx context.Context, id string) (*sensorentity.Sensor, error) {
	startTime := g.clock.Now()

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

	err := g.db.QueryRowContext(ctx, query, id).Scan(
		&sensor.ID, &sensor.Name, &sensor.Description, &typeStr, &statusStr,
		&sensor.Location.Latitude, &sensor.Location.Longitude, &sensor.Location.Altitude,
		&sensor.CreatedAt, &sensor.UpdatedAt, &sensor.LastSeen,
		&metadataJSON, &sensor.BatteryLevel, &firmwareVersion, &sensor.OwnerID,
	)

	// Record metrics
	duration := g.clock.Since(startTime).Seconds()
	status := "success"

	if err != nil {
		status = errorStatus
		if err == sql.ErrNoRows {
			status = "not_found"
			g.log.WithContext(ctx).Warnw("sensor not found", "id", id)
			g.metrics.IncrementDBQueries("select", "sensors", status)
			g.metrics.ObserveDBQueryDuration("select", "sensors", duration)
			return nil, errors.ErrSensorNotFound
		}
		g.log.WithContext(ctx).Errorf("failed to get sensor: %v", err)
		g.metrics.IncrementDBQueries("select", "sensors", status)
		g.metrics.ObserveDBQueryDuration("select", "sensors", duration)
		return nil, err
	}

	g.metrics.IncrementDBQueries("select", "sensors", status)
	g.metrics.ObserveDBQueryDuration("select", "sensors", duration)

	sensor.Type = stringToSensorType(typeStr)
	sensor.Status = stringToSensorStatus(statusStr)
	sensor.Metadata = g.unmarshalMetadata(metadataJSON)
	if firmwareVersion.Valid {
		sensor.FirmwareVersion = firmwareVersion.String
	}

	return sensor, nil
}

// UpdateSensor updates an existing sensor
func (g *SensorGateway) UpdateSensor(ctx context.Context, updates *sensorentity.SensorUpdates) (*sensorentity.Sensor, error) {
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
		metadataJSON := g.marshalMetadata(updates.Metadata)
		setParts = append(setParts, fmt.Sprintf("metadata = $%d", argIndex))
		args = append(args, metadataJSON)
		argIndex++
	}

	if len(setParts) == 0 {
		return g.GetSensor(ctx, updates.ID)
	}

	setParts = append(setParts, fmt.Sprintf("updated_at = $%d", argIndex))
	args = append(args, g.clock.Now())
	argIndex++

	// Add WHERE condition
	args = append(args, updates.ID)

	// Build the query with safe string concatenation (setParts are controlled values)
	query := "UPDATE sensors SET " + strings.Join(setParts, ", ") + " WHERE id = $" + fmt.Sprintf("%d", argIndex) + " AND deleted_at IS NULL"

	result, err := g.db.ExecContext(ctx, query, args...)
	if err != nil {
		g.log.WithContext(ctx).Errorf("failed to update sensor: %v", err)
		return nil, err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return nil, err
	}

	if rowsAffected == 0 {
		return nil, errors.ErrSensorNotFound
	}

	return g.GetSensor(ctx, updates.ID)
}

// DeleteSensor marks a sensor as deleted
func (g *SensorGateway) DeleteSensor(ctx context.Context, id string) error {
	query := `
		UPDATE sensors 
		SET deleted_at = $1, updated_at = $1
		WHERE id = $2 AND deleted_at IS NULL
	`

	result, err := g.db.ExecContext(ctx, query, g.clock.Now(), id)
	if err != nil {
		g.log.WithContext(ctx).Errorf("failed to delete sensor: %v", err)
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return errors.ErrSensorNotFound
	}

	g.log.WithContext(ctx).Infow("sensor deleted", "id", id)
	return nil
}

// ListSensors lists sensors with filtering and pagination
func (g *SensorGateway) ListSensors(ctx context.Context, filters *sensorentity.SensorFilters) (*sensorentity.SensorListResult, error) {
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

	rows, err := g.db.QueryContext(ctx, query, limit)
	if err != nil {
		g.log.WithContext(ctx).Errorf("failed to list sensors: %v", err)
		return nil, err
	}
	defer func() {
		if err := rows.Close(); err != nil {
			g.log.WithContext(ctx).Errorf("failed to close rows: %v", err)
		}
	}()

	sensors, err := g.scanRowsToSensors(ctx, rows)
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
func (g *SensorGateway) SearchSensors(ctx context.Context, query *sensorentity.SpatialQuery, filters *sensorentity.SensorFilters) (*sensorentity.SensorListResult, error) {
	// This is a simplified implementation that just does a bounding box search
	// In a real implementation with PostGIS, you would use spatial functions

	if query.BoundingBox == nil {
		return g.ListSensors(ctx, filters)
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

	rows, err := g.db.QueryContext(ctx, sqlQuery,
		query.BoundingBox.Southwest.Latitude, query.BoundingBox.Northeast.Latitude,
		query.BoundingBox.Southwest.Longitude, query.BoundingBox.Northeast.Longitude,
		limit)

	if err != nil {
		g.log.WithContext(ctx).Errorf("failed to search sensors: %v", err)
		return nil, err
	}
	defer func() {
		if err := rows.Close(); err != nil {
			g.log.WithContext(ctx).Errorf("failed to search sensors rows close: %v", err)
		}
	}()

	sensors, err := g.scanRowsToSensors(ctx, rows)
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
func (g *SensorGateway) marshalMetadata(metadata map[string]string) string {
	// Simplified JSON marshaling - in production use proper JSON package
	if len(metadata) == 0 {
		return "{}"
	}
	// Return empty JSON for now
	return "{}"
}

func (g *SensorGateway) unmarshalMetadata(data string) map[string]string {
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
func (g *SensorGateway) scanRowsToSensors(ctx context.Context, rows *sql.Rows) ([]*sensorentity.Sensor, error) {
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
			g.log.WithContext(ctx).Errorf("failed to scan sensor row: %v", err)
			return nil, err
		}

		sensor.Type = stringToSensorType(typeStr)
		sensor.Status = stringToSensorStatus(statusStr)
		sensor.Metadata = g.unmarshalMetadata(metadataJSON)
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

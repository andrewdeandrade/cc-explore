package gateways

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/google/uuid"
	"github.com/jonboulle/clockwork"
	_ "github.com/lib/pq"

	"github.com/andrewdeandrade/gridtelemetry/internal/common/data"
	"github.com/andrewdeandrade/gridtelemetry/internal/common/metrics"
	sensorcontroller "github.com/andrewdeandrade/gridtelemetry/internal/services/gridtelemetry/controllers/sensor"
	sensorentity "github.com/andrewdeandrade/gridtelemetry/internal/services/gridtelemetry/entities/sensor"
	serviceerrors "github.com/andrewdeandrade/gridtelemetry/internal/services/gridtelemetry/errors"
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

// SensorGateway implements the sensor repository interface with tenancy-aware database access
type SensorGateway struct {
	db      *data.TenancyDatabase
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
	helper := log.NewHelper(params.Logger)

	if err := validateDatabaseConfig(params.Config, helper); err != nil {
		return nil, nil, err
	}

	logDatabaseConfiguration(params.Config, helper)

	rawDB, err := establishDatabaseConnection(params.Config, helper)
	if err != nil {
		return nil, nil, err
	}

	// Wrap with tenancy support
	tenancyDB := data.NewTenancyDatabase(rawDB)

	gateway := &SensorGateway{
		db:      tenancyDB,
		clock:   params.Clock,
		log:     helper,
		metrics: params.Metrics,
	}

	cleanup := createCleanupFunction(gateway, helper)
	helper.Info("Sensor gateway initialized successfully")

	return gateway, cleanup, nil
}

// validateDatabaseConfig validates the database configuration
func validateDatabaseConfig(config *Config, helper *log.Helper) error {
	if config.Database.Source == "" {
		helper.Errorf("Database source is empty - MUST be provided via environment variables")
		helper.Errorf("Set DATA_DATABASE_SOURCE environment variable")
		return fmt.Errorf("database source is required but not provided - check environment variables")
	}
	return nil
}

// logDatabaseConfiguration logs database configuration with sanitized source
func logDatabaseConfiguration(config *Config, helper *log.Helper) {
	if config == nil {
		return
	}

	sanitizedSource := sanitizeDatabaseSource(config.Database.Source)

	helper.Infow("Database configuration loaded successfully",
		"driver", config.Database.Driver,
		"source", sanitizedSource,
		"max_idle_conns", config.Database.MaxIdleConns,
		"max_open_conns", config.Database.MaxOpenConns)

	helper.Errorw("DEBUG: NewSensorGateway called with configuration",
		"driver", config.Database.Driver,
		"source_length", len(config.Database.Source),
		"source_empty", config.Database.Source == "",
		"source_starts_with_postgres", strings.HasPrefix(config.Database.Source, "postgres://"),
		"source_preview", truncateString(config.Database.Source, dbSourcePreviewLength))
}

// sanitizeDatabaseSource creates a sanitized version of the database source for logging
func sanitizeDatabaseSource(source string) string {
	if source == "" {
		return "[EMPTY]"
	}

	prefix := source
	if len(prefix) > 20 {
		prefix = prefix[:20] + "..."
	}

	return fmt.Sprintf("[LENGTH:%d,STARTS_WITH:%s]", len(source), prefix)
}

// establishDatabaseConnection opens and configures the database connection
func establishDatabaseConnection(config *Config, helper *log.Helper) (*sql.DB, error) {
	helper.Errorf("DEBUG: About to call sql.Open with source: %s",
		truncateString(config.Database.Source, dbSourceDebugPreviewLength))

	db, err := sql.Open(config.Database.Driver, config.Database.Source)
	if err != nil {
		helper.Errorf("failed to open database: %v", err)
		return nil, err
	}

	configureConnectionPool(db, config)

	if err := testConnection(db, helper); err != nil {
		return nil, err
	}

	helper.Infow("Database connection established successfully",
		"driver", config.Database.Driver,
		"max_idle_conns", config.Database.MaxIdleConns,
		"max_open_conns", config.Database.MaxOpenConns,
		"max_lifetime_seconds", config.Database.MaxLifetime)

	return db, nil
}

// configureConnectionPool sets up the database connection pool parameters
func configureConnectionPool(db *sql.DB, config *Config) {
	if config.Database.MaxIdleConns > 0 {
		db.SetMaxIdleConns(int(config.Database.MaxIdleConns))
	}
	if config.Database.MaxOpenConns > 0 {
		db.SetMaxOpenConns(int(config.Database.MaxOpenConns))
	}
	if config.Database.MaxLifetime > 0 {
		db.SetConnMaxLifetime(time.Duration(config.Database.MaxLifetime) * time.Second)
	}
}

// testConnection tests the database connection and handles errors
func testConnection(db *sql.DB, helper *log.Helper) error {
	if err := db.Ping(); err != nil {
		helper.Errorf("failed to ping database: %v", err)
		if closeErr := db.Close(); closeErr != nil {
			helper.Errorf("failed to close database after ping failure: %v", closeErr)
		}
		return err
	}
	return nil
}

// createCleanupFunction creates the cleanup function for the sensor gateway
func createCleanupFunction(gateway *SensorGateway, helper *log.Helper) func() {
	return func() {
		helper.Info("closing sensor gateway resources")
		if gateway.db != nil {
			if err := gateway.db.Close(); err != nil {
				helper.Errorf("Failed to close database connection: %v", err)
			} else {
				helper.Info("Database connection closed successfully")
			}
		}
	}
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

	// Use a transaction to ensure tenancy context is properly set before INSERT
	tx, err := g.db.BeginTx(ctx)
	if err != nil {
		g.log.WithContext(ctx).Errorf("failed to begin transaction: %v", err)
		g.metrics.IncrementDBQueries("insert", "sensors", errorStatus)
		return nil, err
	}
	defer func() { _ = tx.Rollback() }() // Will be no-op if Commit is called

	// Execute the INSERT with RETURNING in the tenancy-aware transaction
	row := tx.QueryRowContext(ctx, query,
		sensor.ID, sensor.Name, sensor.Description, sensorTypeToString(sensor.Type), sensorStatusToString(sensor.Status),
		sensor.Location.Latitude, sensor.Location.Longitude, sensor.Location.Altitude,
		sensor.CreatedAt, sensor.UpdatedAt, sensor.LastSeen,
		metadataJSON, sensor.BatteryLevel, sensor.FirmwareVersion, sensor.OwnerID,
	)

	// Scan the returned values - any errors will be returned here
	err = row.Scan(&sensor.CreatedAt, &sensor.UpdatedAt, &sensor.LastSeen)
	if err != nil {
		return nil, err
	}

	// Commit the transaction
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}

	// Record metrics
	duration := g.clock.Since(startTime).Seconds()
	status := "success"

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
			   metadata, battery_level, firmware_version, owner_id, tenancy
		FROM sensors
		WHERE id = $1 AND deleted_at IS NULL
	`

	sensor := &sensorentity.Sensor{
		Location: &sensorentity.Coordinates{},
	}
	var metadataJSON string
	var typeStr, statusStr string
	var firmwareVersion sql.NullString

	// Use the same transaction pattern as CreateSensor to ensure tenancy context
	tx, err := g.db.BeginTx(ctx)
	if err != nil {
		g.log.WithContext(ctx).Errorf("failed to begin transaction for GetSensor: %v", err)
		return nil, err
	}
	defer func() { _ = tx.Rollback() }() // Will be no-op if Commit is called

	// Execute the SELECT with tenancy context using the transaction
	row := tx.QueryRowContext(ctx, query, id)
	err = row.Scan(
		&sensor.ID, &sensor.Name, &sensor.Description, &typeStr, &statusStr,
		&sensor.Location.Latitude, &sensor.Location.Longitude, &sensor.Location.Altitude,
		&sensor.CreatedAt, &sensor.UpdatedAt, &sensor.LastSeen,
		&metadataJSON, &sensor.BatteryLevel, &firmwareVersion, &sensor.OwnerID, &sensor.Tenancy,
	)

	if err != nil {
		// Record metrics for failed query
		duration := g.clock.Since(startTime).Seconds()
		status := errorStatus
		if errors.Is(err, sql.ErrNoRows) {
			status = "not_found"
			g.log.WithContext(ctx).Warnw("sensor not found", "id", id)
			g.metrics.IncrementDBQueries("select", "sensors", status)
			g.metrics.ObserveDBQueryDuration("select", "sensors", duration)
			return nil, serviceerrors.ErrSensorNotFound
		}
		g.log.WithContext(ctx).Errorf("failed to get sensor: %v", err)
		g.metrics.IncrementDBQueries("select", "sensors", status)
		g.metrics.ObserveDBQueryDuration("select", "sensors", duration)
		return nil, err
	}

	// Commit the transaction only if the query succeeded
	if commitErr := tx.Commit(); commitErr != nil {
		g.log.WithContext(ctx).Errorf("failed to commit GetSensor transaction: %v", commitErr)
		return nil, commitErr
	}

	// Record metrics
	duration := g.clock.Since(startTime).Seconds()
	status := "success"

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
	updateBuilder := newUpdateQueryBuilder()

	buildUpdateFields(updates, updateBuilder, g)

	if len(updateBuilder.setParts) == 0 {
		return g.GetSensor(ctx, updates.ID)
	}

	addTimestampField(updateBuilder, g.clock.Now())
	query, args := buildFinalUpdateQuery(updateBuilder, updates.ID)

	if err := executeUpdate(ctx, g.db, g.log, query, args); err != nil {
		return nil, err
	}

	return g.GetSensor(ctx, updates.ID)
}

// updateQueryBuilder helps build UPDATE queries safely
type updateQueryBuilder struct {
	setParts []string
	args     []any
	argIndex int
}

// newUpdateQueryBuilder creates a new query builder
func newUpdateQueryBuilder() *updateQueryBuilder {
	return &updateQueryBuilder{
		setParts: []string{},
		args:     []any{},
		argIndex: 1,
	}
}

// addField adds a field to the update query
func (b *updateQueryBuilder) addField(fieldName string, value any) {
	b.setParts = append(b.setParts, fmt.Sprintf("%s = $%d", fieldName, b.argIndex))
	b.args = append(b.args, value)
	b.argIndex++
}

// addLocationFields adds location fields to the update query
func (b *updateQueryBuilder) addLocationFields(location *sensorentity.Coordinates) {
	b.setParts = append(b.setParts, fmt.Sprintf("latitude = $%d, longitude = $%d, altitude = $%d",
		b.argIndex, b.argIndex+1, b.argIndex+2))
	b.args = append(b.args, location.Latitude, location.Longitude, location.Altitude)
	b.argIndex += 3
}

// buildUpdateFields processes all update fields
func buildUpdateFields(updates *sensorentity.SensorUpdates, builder *updateQueryBuilder, gateway *SensorGateway) {
	if updates.Name != nil {
		builder.addField("name", *updates.Name)
	}
	if updates.Description != nil {
		builder.addField("description", *updates.Description)
	}
	if updates.Status != nil {
		builder.addField("status", sensorStatusToString(*updates.Status))
	}
	if updates.Location != nil {
		builder.addLocationFields(updates.Location)
	}
	if updates.BatteryLevel != nil {
		builder.addField("battery_level", *updates.BatteryLevel)
	}
	if updates.FirmwareVersion != nil {
		builder.addField("firmware_version", *updates.FirmwareVersion)
	}
	if updates.Metadata != nil {
		metadataJSON := gateway.marshalMetadata(updates.Metadata)
		builder.addField("metadata", metadataJSON)
	}
}

// addTimestampField adds the updated_at timestamp
func addTimestampField(builder *updateQueryBuilder, timestamp time.Time) {
	builder.addField("updated_at", timestamp)
}

// buildFinalUpdateQuery constructs the final safe UPDATE query using parameterized queries
func buildFinalUpdateQuery(builder *updateQueryBuilder, id string) (string, []any) {
	// Use fmt.Sprintf only for the parameterized placeholder index, not for user input
	whereClause := fmt.Sprintf("WHERE id = $%d AND deleted_at IS NULL", builder.argIndex)

	// Build query using controlled setParts (no user input concatenation)
	query := "UPDATE sensors SET " + strings.Join(builder.setParts, ", ") + " " + whereClause

	builder.args = append(builder.args, id)
	return query, builder.args
}

// executeUpdate executes the update query and validates the result
func executeUpdate(ctx context.Context, db *data.TenancyDatabase, logger *log.Helper, query string, args []any) error {
	result, err := db.ExecContext(ctx, query, args...)
	if err != nil {
		logger.WithContext(ctx).Errorf("failed to update sensor: %v", err)
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return serviceerrors.ErrSensorNotFound
	}

	return nil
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
		return serviceerrors.ErrSensorNotFound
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
func (g *SensorGateway) marshalMetadata(metadata map[string]string) string {
	if len(metadata) == 0 {
		return "{}"
	}

	jsonBytes, err := json.Marshal(metadata)
	if err != nil {
		g.log.Errorf("failed to marshal metadata to JSON: %v", err)
		return "{}"
	}

	return string(jsonBytes)
}

func (g *SensorGateway) unmarshalMetadata(metadataJSON string) map[string]string {
	if metadataJSON == "" || metadataJSON == "{}" {
		return make(map[string]string)
	}

	var metadata map[string]string
	if err := json.Unmarshal([]byte(metadataJSON), &metadata); err != nil {
		g.log.Errorf("failed to unmarshal metadata JSON: %v", err)
		return make(map[string]string)
	}

	return metadata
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

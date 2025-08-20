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

	"github.com/andrewdeandrade/gridtelemetry/internal/common/metrics"
	"github.com/andrewdeandrade/gridtelemetry/internal/common/tenancy"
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

// SensorGateway defines the repository interface for sensor operations
type SensorGateway interface {
	CreateSensor(ctx context.Context, sensor *sensorentity.Sensor) (*sensorentity.Sensor, error)
	GetSensor(ctx context.Context, id string) (*sensorentity.Sensor, error)
	UpdateSensor(ctx context.Context, updates *sensorentity.SensorUpdates) (*sensorentity.Sensor, error)
	DeleteSensor(ctx context.Context, id string) error
	ListSensors(ctx context.Context, filters *sensorentity.SensorFilters) (*sensorentity.SensorListResult, error)
	SearchSensors(ctx context.Context, query *sensorentity.SpatialQuery, filters *sensorentity.SensorFilters) (*sensorentity.SensorListResult, error)
	FindNearestSensors(ctx context.Context, latitude, longitude float64, maxResults int32, maxDistanceMeters *float64) (*sensorentity.SensorListResult, error)
}

// SQL query constants to avoid unnecessary string allocations
const (
	createSensorSQLQuery = `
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
		) RETURNING created_at, updated_at, last_seen, version
	`

	scanSensorFromDBSQLQuery = `
		SELECT id, name, description, type, status,
			   latitude, longitude, altitude,
			   created_at, updated_at, last_seen,
			   metadata, battery_level, firmware_version, owner_id, version
		FROM sensors
		WHERE id = $1 AND deleted_at IS NULL
	`

	deleteSensorSQLQuery = `
		UPDATE sensors
		SET deleted_at = $1, updated_at = $1
		WHERE id = $2 AND deleted_at IS NULL
	`

	listSensorsSQLQuery = `
		SELECT id, name, description, type, status,
			   latitude, longitude, altitude,
			   created_at, updated_at, last_seen,
			   metadata, battery_level, firmware_version, owner_id
		FROM sensors
		WHERE deleted_at IS NULL
		ORDER BY created_at DESC
		LIMIT $1
	`

	executeRadiusSearchSQLQuery = `
		SELECT id, name, description, type, status,
			   latitude, longitude, altitude,
			   created_at, updated_at, last_seen,
			   metadata, battery_level, firmware_version, owner_id, tenancy,
			   ST_Distance(location::geography, ST_MakePoint($1, $2)::geography) as distance_meters
		FROM sensors
		WHERE deleted_at IS NULL
		  AND ST_DWithin(location::geography, ST_MakePoint($1, $2)::geography, $3)
		ORDER BY location <-> ST_MakePoint($1, $2)
		LIMIT $4
	`

	executePolygonSearchSQLQuery = `
		SELECT id, name, description, type, status,
			   latitude, longitude, altitude,
			   created_at, updated_at, last_seen,
			   metadata, battery_level, firmware_version, owner_id, tenancy
		FROM sensors
		WHERE deleted_at IS NULL
		  AND ST_Contains(ST_GeomFromText($1, 4326), location)
		ORDER BY created_at DESC
		LIMIT $2
	`

	executeBoundingBoxSearchSQLQuery = `
		SELECT id, name, description, type, status,
			   latitude, longitude, altitude,
			   created_at, updated_at, last_seen,
			   metadata, battery_level, firmware_version, owner_id, tenancy
		FROM sensors
		WHERE deleted_at IS NULL
		  AND location && ST_MakeEnvelope($1, $2, $3, $4, 4326)
		ORDER BY created_at DESC
		LIMIT $5
	`

	buildNearestSensorsBaseSQLQuery = `
		SELECT id, name, description, type, status,
			   latitude, longitude, altitude,
			   created_at, updated_at, last_seen,
			   metadata, battery_level, firmware_version, owner_id, tenancy,
			   ST_Distance(location::geography, ST_MakePoint($1, $2)::geography) as distance_meters
		FROM sensors
		WHERE deleted_at IS NULL`
)

// Config represents the configuration for the sensor gateway
type Config struct {
	Database struct {
		Driver       string `json:"driver" yaml:"driver"`
		Source       string `json:"source" yaml:"source"`
		MaxIdleConns int32  `json:"max_idle_conns" yaml:"max_idle_conns"`
		MaxOpenConns int32  `json:"max_open_conns" yaml:"max_open_conns"`
		MaxLifetime  int32  `json:"max_lifetime" yaml:"max_lifetime"`
		// Secrets Manager configuration
		UseSecretsManager bool   `json:"use_secrets_manager" yaml:"use_secrets_manager"`
		Host              string `json:"host" yaml:"host"`
		Port              string `json:"port" yaml:"port"`
		Database          string `json:"database" yaml:"database"`
		UserSecret        string `json:"user_secret" yaml:"user_secret"`
		PasswordSecret    string `json:"password_secret" yaml:"password_secret"`
	} `json:"database" yaml:"database"`
	SecretsManager struct {
		ProjectID          string `json:"project_id" yaml:"project_id"`
		ServiceAccountPath string `json:"service_account_path" yaml:"service_account_path"`
		Environment        string `json:"environment" yaml:"environment"`
	} `json:"secrets_manager" yaml:"secrets_manager"`
}

// truncateString truncates a string to a maximum length with ellipsis
func truncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}

// SensorGatewayImpl implements the SensorGateway interface with tenancy-aware database access
type SensorGatewayImpl struct {
	db      *sql.DB
	clock   clockwork.Clock
	log     *log.Helper
	metrics metrics.Metrics
}

// SensorGatewayParams holds the parameters for creating a new SensorGatewayImpl
type SensorGatewayParams struct {
	Config  *Config
	Clock   clockwork.Clock
	Logger  log.Logger
	Metrics metrics.Metrics
}

// NewSensorGateway creates a new sensor gateway with database connection
func NewSensorGateway(params SensorGatewayParams) (SensorGateway, func(), error) {
	helper := log.NewHelper(params.Logger)

	if err := validateDatabaseConfig(params.Config, helper); err != nil {
		return nil, nil, err
	}

	logDatabaseConfiguration(params.Config, helper)

	rawDB, err := establishDatabaseConnection(params.Config, helper)
	if err != nil {
		return nil, nil, err
	}

	gateway := &SensorGatewayImpl{
		db:      rawDB,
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
	if config.Database.UseSecretsManager {
		return validateSecretsManagerConfig(config, helper)
	} else if config.Database.Source == "" {
		return validateTraditionalConfig(helper)
	}
	return nil
}

// validateSecretsManagerConfig validates Secrets Manager configuration
func validateSecretsManagerConfig(config *Config, helper *log.Helper) error {
	if config.SecretsManager.ProjectID == "" {
		helper.Errorf("Secrets Manager project ID is required when use_secrets_manager is enabled")
		return fmt.Errorf("secrets manager project_id is required but not provided")
	}

	if config.Database.Host == "" || config.Database.Port == "" || config.Database.Database == "" {
		helper.Errorf("Database host, port, and database name are required when using Secrets Manager")
		return fmt.Errorf("database host/port/database are required for Secrets Manager")
	}

	if config.Database.UserSecret == "" || config.Database.PasswordSecret == "" {
		helper.Errorf("Database user and password secret names are required when using Secrets Manager")
		return fmt.Errorf("database user_secret and password_secret are required for Secrets Manager")
	}
	return nil
}

// validateTraditionalConfig validates traditional database configuration
func validateTraditionalConfig(helper *log.Helper) error {
	helper.Errorf("Database source is empty - MUST be provided via environment variables")
	helper.Errorf("Set DATA_DATABASE_SOURCE environment variable")
	return fmt.Errorf("database source is required but not provided - check environment variables")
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
	// Get database connection string, either from secrets manager or config
	connectionString, err := buildDatabaseConnectionString(config, helper)
	if err != nil {
		return nil, fmt.Errorf("failed to build database connection string: %w", err)
	}

	helper.Infof("Opening database connection with driver: %s", config.Database.Driver)

	db, err := sql.Open(config.Database.Driver, connectionString)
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

// buildDatabaseConnectionString constructs the database connection string
// using either Secrets Manager or the provided source
func buildDatabaseConnectionString(config *Config, helper *log.Helper) (string, error) {
	// If not using secrets manager, use the provided source
	if !config.Database.UseSecretsManager {
		if config.Database.Source == "" {
			helper.Errorf("Database source is empty - MUST be provided via environment variables")
			helper.Errorf("Set DATA_DATABASE_SOURCE environment variable")
			return "", fmt.Errorf("database source is required but not provided - check environment variables")
		}
		return config.Database.Source, nil
	}

	// TODO: Use Secrets Manager when dependencies are resolved
	helper.Infof("Building database connection string using Google Secret Manager (disabled)")

	// TODO: Re-enable when secrets package is available
	// secretsConfig := secrets.Config{
	// 	ProjectID:          config.SecretsManager.ProjectID,
	// 	ServiceAccountPath: config.SecretsManager.ServiceAccountPath,
	// 	Environment:        config.SecretsManager.Environment,
	// }
	//
	// secretsManager, err := secrets.NewManager(ctx, secretsConfig)
	// if err != nil {
	// 	return "", fmt.Errorf("failed to create secrets manager: %w", err)
	// }
	// defer secretsManager.Close()
	//
	// // Build connection string using secrets
	// connectionString, err := secretsManager.BuildDatabaseURL(
	// 	ctx,
	// 	config.Database.Host,
	// 	config.Database.Port,
	// 	config.Database.Database,
	// 	config.Database.UserSecret,
	// 	config.Database.PasswordSecret,
	// )
	// if err != nil {
	// 	return "", fmt.Errorf("failed to build database URL from secrets: %w", err)
	// }
	//
	// helper.Infof("Successfully built database connection string from secrets manager")
	// return connectionString, nil

	// For now, fallback to direct source until secrets manager is enabled
	helper.Warnf("Secrets manager disabled, falling back to direct database source")
	return config.Database.Source, nil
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
func createCleanupFunction(gateway *SensorGatewayImpl, helper *log.Helper) func() {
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
func (g *SensorGatewayImpl) CreateSensor(ctx context.Context, sensor *sensorentity.Sensor) (*sensorentity.Sensor, error) {
	startTime := g.clock.Now()

	// Generate UUIDv7
	sensor.ID = uuid.NewString()

	query := createSensorSQLQuery

	metadataJSON := g.marshalMetadata(sensor.Metadata)

	// Use a transaction to ensure tenancy context is properly set before INSERT
	tx, err := g.db.BeginTx(ctx, nil)
	if err != nil {
		g.log.WithContext(ctx).Errorf("failed to begin transaction: %v", err)
		g.metrics.IncrementDBQueries("insert", "sensors", errorStatus)
		return nil, err
	}
	defer func() { _ = tx.Rollback() }() // Will be no-op if Commit is called

	// Set tenancy context for the transaction
	tenancyID, err := tenancy.RequiredTenancyFromContext(ctx)
	if err != nil {
		_ = tx.Rollback()
		g.log.WithContext(ctx).Errorf("tenancy required for database operations: %v", err)
		g.metrics.IncrementDBQueries("insert", "sensors", errorStatus)
		return nil, fmt.Errorf("tenancy required for database operations: %w", err)
	}
	_, err = tx.ExecContext(ctx, "SELECT set_tenancy_context($1)", tenancyID)
	if err != nil {
		_ = tx.Rollback()
		g.log.WithContext(ctx).Errorf("failed to set tenancy context: %v", err)
		g.metrics.IncrementDBQueries("insert", "sensors", errorStatus)
		return nil, fmt.Errorf("failed to set tenancy context: %w", err)
	}

	// Execute the INSERT with RETURNING in the tenancy-aware transaction
	row := tx.QueryRowContext(ctx, query,
		sensor.ID, sensor.Name, sensor.Description, sensorTypeToString(sensor.Type), sensorStatusToString(sensor.Status),
		sensor.Location.Latitude, sensor.Location.Longitude, sensor.Location.Altitude,
		sensor.CreatedAt, sensor.UpdatedAt, sensor.LastSeen,
		metadataJSON, sensor.BatteryLevel, sensor.FirmwareVersion, sensor.OwnerID,
	)

	// Scan the returned values - any errors will be returned here
	err = row.Scan(&sensor.CreatedAt, &sensor.UpdatedAt, &sensor.LastSeen, &sensor.Version)
	if err != nil {
		return nil, err
	}

	// TEMPORARY DEBUG: Log version returned from INSERT
	g.log.WithContext(ctx).Infow("DEBUG: CreateSensor completed",
		"sensor_id", sensor.ID,
		"version_from_insert", sensor.Version)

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
func (g *SensorGatewayImpl) GetSensor(ctx context.Context, sensorID string) (*sensorentity.Sensor, error) {
	startTime := g.clock.Now()

	tx, err := g.setupTenancyTransaction(ctx, startTime)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	sensor, err := g.scanSensorFromDB(ctx, tx, sensorID)
	if err != nil {
		g.recordQueryMetrics(startTime, err, sensorID)
		return nil, err
	}

	if commitErr := tx.Commit(); commitErr != nil {
		g.log.WithContext(ctx).Errorf("failed to commit transaction: %v", commitErr)
	}

	g.recordSuccessMetrics(startTime)
	return sensor, nil
}

// setupTenancyTransaction creates a transaction with tenancy context
func (g *SensorGatewayImpl) setupTenancyTransaction(ctx context.Context, startTime time.Time) (*sql.Tx, error) {
	tx, err := g.db.BeginTx(ctx, nil)
	if err != nil {
		g.recordDBError(ctx, startTime, "failed to begin transaction", err)
		return nil, err
	}

	tenancyID, err := tenancy.RequiredTenancyFromContext(ctx)
	if err != nil {
		_ = tx.Rollback()
		g.recordDBError(ctx, startTime, "tenancy required for database operations", err)
		return nil, fmt.Errorf("tenancy required for database operations: %w", err)
	}

	_, err = tx.ExecContext(ctx, "SELECT set_tenancy_context($1)", tenancyID)
	if err != nil {
		_ = tx.Rollback()
		g.recordDBError(ctx, startTime, "failed to set tenancy context", err)
		return nil, fmt.Errorf("failed to set tenancy context: %w", err)
	}

	return tx, nil
}

// scanSensorFromDB scans sensor data from database
func (g *SensorGatewayImpl) scanSensorFromDB(ctx context.Context, tx *sql.Tx, sensorID string) (*sensorentity.Sensor, error) {
	query := scanSensorFromDBSQLQuery

	sensor := &sensorentity.Sensor{Location: &sensorentity.Coordinates{}}
	var metadataJSON string
	var typeStr, statusStr string
	var firmwareVersion sql.NullString

	row := tx.QueryRowContext(ctx, query, sensorID)
	err := row.Scan(
		&sensor.ID, &sensor.Name, &sensor.Description, &typeStr, &statusStr,
		&sensor.Location.Latitude, &sensor.Location.Longitude, &sensor.Location.Altitude,
		&sensor.CreatedAt, &sensor.UpdatedAt, &sensor.LastSeen,
		&metadataJSON, &sensor.BatteryLevel, &firmwareVersion, &sensor.OwnerID,
		&sensor.Version,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, serviceerrors.ErrSensorNotFound
		}
		return nil, err
	}

	sensor.Type = stringToSensorType(typeStr)
	sensor.Status = stringToSensorStatus(statusStr)
	sensor.Metadata = g.unmarshalMetadata(metadataJSON)
	if firmwareVersion.Valid {
		sensor.FirmwareVersion = firmwareVersion.String
	}

	return sensor, nil
}

// recordDBError records database error with metrics
func (g *SensorGatewayImpl) recordDBError(ctx context.Context, startTime time.Time, message string, err error) {
	duration := g.clock.Since(startTime).Seconds()
	g.log.WithContext(ctx).Errorf("%s: %v", message, err)
	g.metrics.IncrementDBQueries("select", "sensors", errorStatus)
	g.metrics.ObserveDBQueryDuration("select", "sensors", duration)
}

// recordQueryMetrics records query metrics based on error type
func (g *SensorGatewayImpl) recordQueryMetrics(startTime time.Time, err error, sensorID string) {
	duration := g.clock.Since(startTime).Seconds()
	status := errorStatus
	if errors.Is(err, sql.ErrNoRows) {
		status = "not_found"
		g.log.Warnw("sensor not found", "id", sensorID)
	} else {
		g.log.Errorf("failed to get sensor: %v", err)
	}
	g.metrics.IncrementDBQueries("select", "sensors", status)
	g.metrics.ObserveDBQueryDuration("select", "sensors", duration)
}

// recordSuccessMetrics records successful query metrics
func (g *SensorGatewayImpl) recordSuccessMetrics(startTime time.Time) {
	duration := g.clock.Since(startTime).Seconds()
	g.metrics.IncrementDBQueries("select", "sensors", "success")
	g.metrics.ObserveDBQueryDuration("select", "sensors", duration)
}

// UpdateSensor updates an existing sensor with optimistic locking
func (g *SensorGatewayImpl) UpdateSensor(ctx context.Context, updates *sensorentity.SensorUpdates) (*sensorentity.Sensor, error) {
	updateBuilder := newUpdateQueryBuilder()

	buildUpdateFields(updates, updateBuilder, g)

	if len(updateBuilder.setParts) == 0 {
		return g.GetSensor(ctx, updates.ID)
	}

	addTimestampField(updateBuilder, g.clock.Now())
	query, args := buildFinalUpdateQuery(updateBuilder, updates.ID, updates.ExpectedVersion)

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
func buildUpdateFields(updates *sensorentity.SensorUpdates, builder *updateQueryBuilder, gateway *SensorGatewayImpl) {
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
func buildFinalUpdateQuery(builder *updateQueryBuilder, id string, expectedVersion int64) (string, []any) {
	// Include version check for optimistic locking
	// NOTE: The database trigger automatically increments version, so we don't set it in the SET clause
	whereClause := fmt.Sprintf("WHERE id = $%d AND deleted_at IS NULL AND version = $%d",
		builder.argIndex, builder.argIndex+1)

	// Build query using controlled setParts (no user input concatenation)
	query := "UPDATE sensors SET " + strings.Join(builder.setParts, ", ") + " " + whereClause

	builder.args = append(builder.args, id, expectedVersion)
	return query, builder.args
}

// executeUpdate executes the update query and validates the result
func executeUpdate(ctx context.Context, db *sql.DB, logger *log.Helper, query string, args []any) error {
	// Begin a transaction to set tenancy context
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to start transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	// Set tenancy context for the transaction
	tenancyID, err := tenancy.RequiredTenancyFromContext(ctx)
	if err != nil {
		return fmt.Errorf("tenancy required for database operations: %w", err)
	}
	_, err = tx.ExecContext(ctx, "SELECT set_tenancy_context($1)", tenancyID)
	if err != nil {
		return fmt.Errorf("failed to set tenancy context: %w", err)
	}

	// Execute the update query
	result, err := tx.ExecContext(ctx, query, args...)
	if err != nil {
		logger.WithContext(ctx).Errorf("failed to update sensor: %v", err)
		return err
	}

	// Check if exactly one row was affected
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		// Could be either sensor not found or version mismatch (concurrent modification)
		// We need to distinguish between them by checking if sensor exists
		// For now, return concurrent modification error as it's more likely in production
		logger.WithContext(ctx).Warnf("Update affected 0 rows - likely concurrent modification or sensor not found")
		return serviceerrors.ErrConcurrentModification
	}

	// Commit the transaction
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

// DeleteSensor marks a sensor as deleted
func (g *SensorGatewayImpl) DeleteSensor(ctx context.Context, id string) error {
	query := deleteSensorSQLQuery

	// Begin a transaction to set tenancy context
	tx, err := g.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to start transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	// Set tenancy context for the transaction
	tenancyID, err := tenancy.RequiredTenancyFromContext(ctx)
	if err != nil {
		return fmt.Errorf("tenancy required for database operations: %w", err)
	}
	_, err = tx.ExecContext(ctx, "SELECT set_tenancy_context($1)", tenancyID)
	if err != nil {
		return fmt.Errorf("failed to set tenancy context: %w", err)
	}

	// Execute the delete query
	result, err := tx.ExecContext(ctx, query, g.clock.Now(), id)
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

	// Commit the transaction
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	g.log.WithContext(ctx).Infow("sensor deleted", "id", id)
	return nil
}

// ListSensors lists sensors with filtering and pagination
func (g *SensorGatewayImpl) ListSensors(ctx context.Context, filters *sensorentity.SensorFilters) (*sensorentity.SensorListResult, error) {
	// This is a simplified implementation
	// In a real implementation, you would build the query dynamically based on filters
	query := listSensorsSQLQuery

	limit := filters.PageSize
	if limit <= 0 {
		limit = 50
	}

	// Use a transaction to ensure tenancy context is properly set
	tx, err := g.db.BeginTx(ctx, nil)
	if err != nil {
		g.log.WithContext(ctx).Errorf("failed to begin transaction for ListSensors: %v", err)
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	// Set tenancy context for the transaction
	tenancyID, err := tenancy.RequiredTenancyFromContext(ctx)
	if err != nil {
		_ = tx.Rollback()
		g.log.WithContext(ctx).Errorf("tenancy required for database operations: %v", err)
		return nil, fmt.Errorf("tenancy required for database operations: %w", err)
	}
	_, err = tx.ExecContext(ctx, "SELECT set_tenancy_context($1)", tenancyID)
	if err != nil {
		_ = tx.Rollback()
		g.log.WithContext(ctx).Errorf("failed to set tenancy context: %v", err)
		return nil, fmt.Errorf("failed to set tenancy context: %w", err)
	}

	rows, err := tx.QueryContext(ctx, query, limit)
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

	// Commit the transaction
	if err := tx.Commit(); err != nil {
		g.log.WithContext(ctx).Errorf("failed to commit ListSensors transaction: %v", err)
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}

	return &sensorentity.SensorListResult{
		Sensors:    sensors,
		TotalCount: int64(len(sensors)), // Simplified - should be actual count
		HasMore:    len(sensors) == int(limit),
	}, nil
}

// SearchSensors performs spatial queries using PostGIS R-tree indexes for optimal performance
func (g *SensorGatewayImpl) SearchSensors(ctx context.Context, query *sensorentity.SpatialQuery, filters *sensorentity.SensorFilters) (*sensorentity.SensorListResult, error) {
	startTime := g.clock.Now()

	// Route to appropriate spatial query based on query type
	switch {
	case query.RadiusSearch != nil:
		return g.executeRadiusSearch(ctx, query.RadiusSearch, filters, startTime)
	case query.PolygonSearch != nil:
		return g.executePolygonSearch(ctx, query.PolygonSearch, filters, startTime)
	case query.BoundingBox != nil:
		return g.executeBoundingBoxSearch(ctx, query.BoundingBox, filters, startTime)
	default:
		// No spatial query specified, fall back to regular list
		return g.ListSensors(ctx, filters)
	}
}

// executeRadiusSearch performs radius-based search using PostGIS ST_DWithin and R-tree index
func (g *SensorGatewayImpl) executeRadiusSearch(ctx context.Context, radiusSearch *sensorentity.RadiusSearch, filters *sensorentity.SensorFilters, startTime time.Time) (*sensorentity.SensorListResult, error) {
	// Use PostGIS geography for accurate spherical distance calculations
	sqlQuery := executeRadiusSearchSQLQuery

	limit := filters.PageSize
	if limit <= 0 {
		limit = 50
	}

	tx, err := g.db.BeginTx(ctx, nil)
	if err != nil {
		g.log.WithContext(ctx).Errorf("failed to begin transaction for RadiusSearch: %v", err)
		g.recordSearchMetrics("error", startTime)
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	// Set tenancy context for the transaction
	tenancyID, err := tenancy.RequiredTenancyFromContext(ctx)
	if err != nil {
		_ = tx.Rollback()
		g.log.WithContext(ctx).Errorf("tenancy required for database operations: %v", err)
		g.recordSearchMetrics("error", startTime)
		return nil, fmt.Errorf("tenancy required for database operations: %w", err)
	}
	_, err = tx.ExecContext(ctx, "SELECT set_tenancy_context($1)", tenancyID)
	if err != nil {
		_ = tx.Rollback()
		g.log.WithContext(ctx).Errorf("failed to set tenancy context: %v", err)
		g.recordSearchMetrics("error", startTime)
		return nil, fmt.Errorf("failed to set tenancy context: %w", err)
	}

	rows, err := tx.QueryContext(ctx, sqlQuery,
		radiusSearch.Center.Longitude, radiusSearch.Center.Latitude, // PostGIS uses (longitude, latitude)
		radiusSearch.RadiusMeters,
		limit)

	if err != nil {
		g.log.WithContext(ctx).Errorf("failed to execute radius search: %v", err)
		g.recordSearchMetrics("error", startTime)
		return nil, err
	}
	defer func() {
		if err := rows.Close(); err != nil {
			g.log.WithContext(ctx).Errorf("failed to close radius search rows: %v", err)
		}
	}()

	sensors, err := g.scanRowsToSensorsWithDistance(ctx, rows)
	if err != nil {
		g.recordSearchMetrics("error", startTime)
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		g.log.WithContext(ctx).Errorf("failed to commit RadiusSearch transaction: %v", err)
		g.recordSearchMetrics("error", startTime)
		return nil, err
	}

	g.recordSearchMetrics("success", startTime)
	g.log.WithContext(ctx).Infow("radius search completed",
		"center_lat", radiusSearch.Center.Latitude,
		"center_lng", radiusSearch.Center.Longitude,
		"radius_meters", radiusSearch.RadiusMeters,
		"results_count", len(sensors))

	return &sensorentity.SensorListResult{
		Sensors:    sensors,
		TotalCount: int64(len(sensors)), // Note: This is count of returned results, not total in radius
		HasMore:    len(sensors) == int(limit),
	}, nil
}

// executePolygonSearch performs polygon containment search using PostGIS ST_Contains
func (g *SensorGatewayImpl) executePolygonSearch(ctx context.Context, polygonSearch *sensorentity.PolygonSearch, filters *sensorentity.SensorFilters, startTime time.Time) (*sensorentity.SensorListResult, error) {
	polygonWKT, err := g.buildPolygonWKT(polygonSearch.Vertices)
	if err != nil {
		g.recordSearchMetrics("error", startTime)
		return nil, err
	}

	sqlQuery := executePolygonSearchSQLQuery

	limit := filters.PageSize
	if limit <= 0 {
		limit = 50
	}

	tx, err := g.db.BeginTx(ctx, nil)
	if err != nil {
		g.log.WithContext(ctx).Errorf("failed to begin transaction for PolygonSearch: %v", err)
		g.recordSearchMetrics("error", startTime)
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	// Set tenancy context for the transaction
	tenancyID, err := tenancy.RequiredTenancyFromContext(ctx)
	if err != nil {
		_ = tx.Rollback()
		g.log.WithContext(ctx).Errorf("tenancy required for database operations: %v", err)
		g.recordSearchMetrics("error", startTime)
		return nil, fmt.Errorf("tenancy required for database operations: %w", err)
	}
	_, err = tx.ExecContext(ctx, "SELECT set_tenancy_context($1)", tenancyID)
	if err != nil {
		_ = tx.Rollback()
		g.log.WithContext(ctx).Errorf("failed to set tenancy context: %v", err)
		g.recordSearchMetrics("error", startTime)
		return nil, fmt.Errorf("failed to set tenancy context: %w", err)
	}

	rows, err := tx.QueryContext(ctx, sqlQuery, polygonWKT, limit)
	if err != nil {
		g.log.WithContext(ctx).Errorf("failed to execute polygon search: %v", err)
		g.recordSearchMetrics("error", startTime)
		return nil, err
	}
	defer func() {
		if err := rows.Close(); err != nil {
			g.log.WithContext(ctx).Errorf("failed to close polygon search rows: %v", err)
		}
	}()

	sensors, err := g.scanRowsToSensors(ctx, rows)
	if err != nil {
		g.recordSearchMetrics("error", startTime)
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		g.log.WithContext(ctx).Errorf("failed to commit PolygonSearch transaction: %v", err)
		g.recordSearchMetrics("error", startTime)
		return nil, err
	}

	g.recordSearchMetrics("success", startTime)
	g.log.WithContext(ctx).Infow("polygon search completed",
		"vertices_count", len(polygonSearch.Vertices),
		"results_count", len(sensors))

	return &sensorentity.SensorListResult{
		Sensors:    sensors,
		TotalCount: int64(len(sensors)),
		HasMore:    len(sensors) == int(limit),
	}, nil
}

// executeBoundingBoxSearch performs bounding box search using PostGIS ST_MakeEnvelope and R-tree index
func (g *SensorGatewayImpl) executeBoundingBoxSearch(ctx context.Context, boundingBox *sensorentity.BoundingBox, filters *sensorentity.SensorFilters, startTime time.Time) (*sensorentity.SensorListResult, error) {
	// Use PostGIS ST_MakeEnvelope for proper bounding box queries with R-tree index
	sqlQuery := executeBoundingBoxSearchSQLQuery

	limit := filters.PageSize
	if limit <= 0 {
		limit = 50
	}

	tx, err := g.db.BeginTx(ctx, nil)
	if err != nil {
		g.log.WithContext(ctx).Errorf("failed to begin transaction for BoundingBoxSearch: %v", err)
		g.recordSearchMetrics("error", startTime)
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	// Set tenancy context for the transaction
	tenancyID, err := tenancy.RequiredTenancyFromContext(ctx)
	if err != nil {
		_ = tx.Rollback()
		g.log.WithContext(ctx).Errorf("tenancy required for database operations: %v", err)
		g.recordSearchMetrics("error", startTime)
		return nil, fmt.Errorf("tenancy required for database operations: %w", err)
	}
	_, err = tx.ExecContext(ctx, "SELECT set_tenancy_context($1)", tenancyID)
	if err != nil {
		_ = tx.Rollback()
		g.log.WithContext(ctx).Errorf("failed to set tenancy context: %v", err)
		g.recordSearchMetrics("error", startTime)
		return nil, fmt.Errorf("failed to set tenancy context: %w", err)
	}

	rows, err := tx.QueryContext(ctx, sqlQuery,
		boundingBox.Southwest.Longitude, boundingBox.Southwest.Latitude, // min_x, min_y
		boundingBox.Northeast.Longitude, boundingBox.Northeast.Latitude, // max_x, max_y
		limit)

	if err != nil {
		g.log.WithContext(ctx).Errorf("failed to execute bounding box search: %v", err)
		g.recordSearchMetrics("error", startTime)
		return nil, err
	}
	defer func() {
		if err := rows.Close(); err != nil {
			g.log.WithContext(ctx).Errorf("failed to close bounding box search rows: %v", err)
		}
	}()

	sensors, err := g.scanRowsToSensors(ctx, rows)
	if err != nil {
		g.recordSearchMetrics("error", startTime)
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		g.log.WithContext(ctx).Errorf("failed to commit BoundingBoxSearch transaction: %v", err)
		g.recordSearchMetrics("error", startTime)
		return nil, err
	}

	g.recordSearchMetrics("success", startTime)
	g.log.WithContext(ctx).Infow("bounding box search completed",
		"sw_lat", boundingBox.Southwest.Latitude,
		"sw_lng", boundingBox.Southwest.Longitude,
		"ne_lat", boundingBox.Northeast.Latitude,
		"ne_lng", boundingBox.Northeast.Longitude,
		"results_count", len(sensors))

	return &sensorentity.SensorListResult{
		Sensors:    sensors,
		TotalCount: int64(len(sensors)),
		HasMore:    len(sensors) == int(limit),
	}, nil
}

// Helper methods for metadata marshaling
func (g *SensorGatewayImpl) marshalMetadata(metadata map[string]string) string {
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

func (g *SensorGatewayImpl) unmarshalMetadata(metadataJSON string) map[string]string {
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
func (g *SensorGatewayImpl) scanRowsToSensors(ctx context.Context, rows *sql.Rows) ([]*sensorentity.Sensor, error) {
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

// recordSearchMetrics records metrics for spatial search operations
func (g *SensorGatewayImpl) recordSearchMetrics(status string, startTime time.Time) {
	duration := g.clock.Since(startTime).Seconds()
	g.metrics.IncrementDBQueries("select", "sensors", status)
	g.metrics.ObserveDBQueryDuration("select", "sensors", duration)
}

// validateAndClampResults validates and clamps maxResults to reasonable bounds
func (g *SensorGatewayImpl) validateAndClampResults(maxResults int32) int32 {
	if maxResults <= 0 {
		return 10 // Default to 10 nearest sensors
	}
	if maxResults > 100 {
		return 100 // Cap to prevent excessive results
	}
	return maxResults
}

// buildNearestSensorsQuery builds SQL query and arguments for nearest sensors search
func (g *SensorGatewayImpl) buildNearestSensorsQuery(latitude, longitude float64, maxResults int32, maxDistanceMeters *float64) (string, []any) {
	baseQuery := buildNearestSensorsBaseSQLQuery

	if maxDistanceMeters != nil && *maxDistanceMeters > 0 {
		// With distance limit - use ST_DWithin for filtering + distance ordering
		sqlQuery := baseQuery + `
		  AND ST_DWithin(location::geography, ST_MakePoint($1, $2)::geography, $3)
		ORDER BY location <-> ST_MakePoint($1, $2)
		LIMIT $4`
		return sqlQuery, []any{longitude, latitude, *maxDistanceMeters, maxResults}
	}

	// No distance limit - just find nearest sensors using R-tree distance ordering
	sqlQuery := baseQuery + `
		ORDER BY location <-> ST_MakePoint($1, $2)
		LIMIT $3`
	return sqlQuery, []any{longitude, latitude, maxResults}
}

// buildPolygonWKT builds a polygon WKT string from vertices
func (g *SensorGatewayImpl) buildPolygonWKT(vertices []*sensorentity.Coordinates) (string, error) {
	if len(vertices) < 3 {
		return "", fmt.Errorf("polygon must have at least 3 vertices, got %d", len(vertices))
	}

	// Pre-allocate slice with known size
	wktPoints := make([]string, 0, len(vertices)+1)
	for _, vertex := range vertices {
		wktPoints = append(wktPoints, fmt.Sprintf("%.8f %.8f", vertex.Longitude, vertex.Latitude))
	}
	// Close the polygon by adding the first point at the end
	firstVertex := vertices[0]
	wktPoints = append(wktPoints, fmt.Sprintf("%.8f %.8f", firstVertex.Longitude, firstVertex.Latitude))

	return fmt.Sprintf("POLYGON((%s))", strings.Join(wktPoints, ", ")), nil
}

// scanRowsToSensorsWithDistance scans SQL rows into sensor objects, including distance information
func (g *SensorGatewayImpl) scanRowsToSensorsWithDistance(ctx context.Context, rows *sql.Rows) ([]*sensorentity.Sensor, error) {
	sensors := []*sensorentity.Sensor{}
	for rows.Next() {
		sensor := &sensorentity.Sensor{
			Location: &sensorentity.Coordinates{},
		}
		var metadataJSON string
		var typeStr, statusStr string
		var firmwareVersion sql.NullString
		var distanceMeters float64

		err := rows.Scan(
			&sensor.ID, &sensor.Name, &sensor.Description, &typeStr, &statusStr,
			&sensor.Location.Latitude, &sensor.Location.Longitude, &sensor.Location.Altitude,
			&sensor.CreatedAt, &sensor.UpdatedAt, &sensor.LastSeen,
			&metadataJSON, &sensor.BatteryLevel, &firmwareVersion, &sensor.OwnerID, &sensor.Tenancy,
			&distanceMeters,
		)
		if err != nil {
			g.log.WithContext(ctx).Errorf("failed to scan sensor row with distance: %v", err)
			return nil, err
		}

		sensor.Type = stringToSensorType(typeStr)
		sensor.Status = stringToSensorStatus(statusStr)
		sensor.Metadata = g.unmarshalMetadata(metadataJSON)
		if firmwareVersion.Valid {
			sensor.FirmwareVersion = firmwareVersion.String
		}

		// Store distance in metadata for now (could be added to sensor entity if needed frequently)
		if sensor.Metadata == nil {
			sensor.Metadata = make(map[string]string)
		}
		sensor.Metadata["distance_meters"] = fmt.Sprintf("%.2f", distanceMeters)

		sensors = append(sensors, sensor)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return sensors, nil
}

// FindNearestSensors finds the nearest sensors to a given point using PostGIS distance ordering
// This is the primary method for "find nearest sensor" functionality with proper haversine distance
func (g *SensorGatewayImpl) FindNearestSensors(ctx context.Context, latitude, longitude float64, maxResults int32, maxDistanceMeters *float64) (*sensorentity.SensorListResult, error) {
	startTime := g.clock.Now()
	maxResults = g.validateAndClampResults(maxResults)
	sqlQuery, args := g.buildNearestSensorsQuery(latitude, longitude, maxResults, maxDistanceMeters)

	tx, err := g.db.BeginTx(ctx, nil)
	if err != nil {
		g.log.WithContext(ctx).Errorf("failed to begin transaction for FindNearestSensors: %v", err)
		g.recordSearchMetrics("error", startTime)
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	// Set tenancy context for the transaction
	tenancyID, err := tenancy.RequiredTenancyFromContext(ctx)
	if err != nil {
		_ = tx.Rollback()
		g.log.WithContext(ctx).Errorf("tenancy required for database operations: %v", err)
		g.recordSearchMetrics("error", startTime)
		return nil, fmt.Errorf("tenancy required for database operations: %w", err)
	}
	_, err = tx.ExecContext(ctx, "SELECT set_tenancy_context($1)", tenancyID)
	if err != nil {
		_ = tx.Rollback()
		g.log.WithContext(ctx).Errorf("failed to set tenancy context: %v", err)
		g.recordSearchMetrics("error", startTime)
		return nil, fmt.Errorf("failed to set tenancy context: %w", err)
	}

	rows, err := tx.QueryContext(ctx, sqlQuery, args...)
	if err != nil {
		g.log.WithContext(ctx).Errorf("failed to execute find nearest sensors: %v", err)
		g.recordSearchMetrics("error", startTime)
		return nil, err
	}
	defer func() {
		if err := rows.Close(); err != nil {
			g.log.WithContext(ctx).Errorf("failed to close find nearest sensors rows: %v", err)
		}
	}()

	sensors, err := g.scanRowsToSensorsWithDistance(ctx, rows)
	if err != nil {
		g.recordSearchMetrics("error", startTime)
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		g.log.WithContext(ctx).Errorf("failed to commit FindNearestSensors transaction: %v", err)
		g.recordSearchMetrics("error", startTime)
		return nil, err
	}

	g.recordSearchMetrics("success", startTime)
	g.log.WithContext(ctx).Infow("find nearest sensors completed",
		"query_lat", latitude,
		"query_lng", longitude,
		"max_results", maxResults,
		"max_distance_meters", maxDistanceMeters,
		"results_count", len(sensors))

	return &sensorentity.SensorListResult{
		Sensors:    sensors,
		TotalCount: int64(len(sensors)),
		HasMore:    false, // Nearest queries don't use pagination
	}, nil
}

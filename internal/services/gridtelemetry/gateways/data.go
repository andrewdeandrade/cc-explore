package gateways

import (
	"fmt"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/jonboulle/clockwork"

	"github.com/andrewdeandrade/gridtelemetry/internal/services/gridtelemetry/config"
	sensorcontroller "github.com/andrewdeandrade/gridtelemetry/internal/services/gridtelemetry/controllers/sensor"
)

// Data provides database connections and repositories
type Data struct {
	db  *Database
	log *log.Helper
}

// NewData initializes the data layer
func NewData(c *config.Data, clock clockwork.Clock, logger log.Logger) (sensorcontroller.SensorGateway, func(), error) {
	helper := log.NewHelper(logger)

	// Log database configuration details with non-sensitive information
	if c != nil && c.Database != nil {
		// Sanitize the database source for logging
		sanitizedSource := "[EMPTY]"
		if c.Database.Source != "" {
			// Show just the length and schema for debugging
			prefix := c.Database.Source
			if len(prefix) > 20 {
				prefix = prefix[:20] + "..."
			}
			sanitizedSource = fmt.Sprintf("[LENGTH:%d,STARTS_WITH:%s]",
				len(c.Database.Source),
				prefix)
		}

		helper.Infow("Database configuration loaded successfully",
			"driver", c.Database.Driver,
			"source", sanitizedSource,
			"max_idle_conns", c.Database.MaxIdleConns,
			"max_open_conns", c.Database.MaxOpenConns)
	}

	// Initialize database connection
	db, err := NewDatabase(c.Database, logger)
	if err != nil {
		helper.Errorf("Failed to initialize database: %v", err)
		return nil, nil, err
	}

	data := &Data{
		db:  db,
		log: helper,
	}
	helper.Info("Data layer connections initialized successfully")

	// Create sensor repository
	sensorRepo := NewSensorRepo(data, clock, logger)
	helper.Info("Sensor repository created successfully")

	cleanup := func() {
		helper.Info("closing data resources")
		if data.db != nil {
			if err := data.db.Close(); err != nil {
				helper.Errorf("Failed to close database: %v", err)
			}
		}
	}

	return sensorRepo, cleanup, nil
}

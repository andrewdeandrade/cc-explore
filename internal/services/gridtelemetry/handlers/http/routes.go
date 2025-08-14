package http

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-kratos/kratos/v2/log"
	kratoshttp "github.com/go-kratos/kratos/v2/transport/http"

	pb "github.com/andrewdeandrade/gridtelemetry/api/v1/proto"
	grpchealth "github.com/andrewdeandrade/gridtelemetry/internal/services/gridtelemetry/handlers/grpc/health"
	grpcsensor "github.com/andrewdeandrade/gridtelemetry/internal/services/gridtelemetry/handlers/grpc/sensor"
)

// RegisterHTTPRoutes registers basic HTTP routes for e2e testing using kratos best practices
func RegisterHTTPRoutes(
	httpServer *kratoshttp.Server,
	sensorService *grpcsensor.SensorService,
	healthService *grpchealth.HealthService,
) {
	logger := log.GetLogger()
	helper := log.NewHelper(logger)

	// Create a router for API routes - following kratos example pattern
	router := httpServer.Route("/")

	// Health endpoint - direct registration
	router.GET("/health", func(ctx kratoshttp.Context) error {
		healthReq := &pb.HealthRequest{}
		resp, err := healthService.Check(ctx, healthReq)
		if err != nil {
			return err
		}

		response := map[string]interface{}{
			"status":         "healthy",
			"version":        resp.Version,
			"uptime_seconds": resp.UptimeSeconds,
			"checks":         resp.Checks,
		}

		return ctx.JSON(http.StatusOK, response)
	})

	// Register SPECIFIC routes FIRST (before parameterized routes)
	router.GET("/sensors/nearest", handleNearestSensorKratos(sensorService, helper))

	// Register collection creation endpoint
	router.POST("/sensors", handleCreateSensorKratos(sensorService, helper))

	// Use {id} syntax matching the kratos examples exactly
	router.GET("/sensors/{id}", func(ctx kratoshttp.Context) error {
		// Extract sensor ID from path parameter using kratos context
		sensorID := ctx.Vars().Get("id")

		if sensorID == "" {
			return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "Sensor ID required"})
		}

		grpcReq := &pb.GetSensorRequest{
			Id: sensorID,
		}

		resp, err := sensorService.GetSensor(ctx, grpcReq)
		if err != nil {
			return err
		}

		// Check for business logic errors in the response
		switch result := resp.Result.(type) {
		case *pb.GetSensorResponse_Error:
			statusCode := getHTTPStatusFromError(result.Error)
			return ctx.JSON(statusCode, map[string]string{"error": result.Error.Errors[0].Message})
		case *pb.GetSensorResponse_Sensor:
			// Convert protobuf sensor to HTTP response format
			httpResponse := convertSensorToHTTPResponse(result.Sensor)
			return ctx.JSON(http.StatusOK, httpResponse)
		}

		return ctx.JSON(http.StatusInternalServerError, map[string]string{"error": "Unexpected response type"})
	})

	router.PUT("/sensors/{id}", handleUpdateSensorKratos(sensorService, helper))
	router.DELETE("/sensors/{id}", handleDeleteSensorKratos(sensorService, helper))
}

// Kratos-style handler functions that return kratoshttp.HandlerFunc

func handleCreateSensorKratos(service *grpcsensor.SensorService, helper *log.Helper) kratoshttp.HandlerFunc {
	return func(ctx kratoshttp.Context) error {
		helper.Infow("HTTP POST request received", "path", "/sensors", "method", http.MethodPost)

		var reqBody struct {
			Name        string `json:"name"`
			Description string `json:"description"`
			Type        string `json:"type"`
			Location    struct {
				Latitude  float64 `json:"latitude"`
				Longitude float64 `json:"longitude"`
				Altitude  float64 `json:"altitude"`
			} `json:"location"`
			OwnerID  string            `json:"owner_id"`
			Metadata map[string]string `json:"metadata"`
		}

		if err := ctx.Bind(&reqBody); err != nil {
			return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid JSON"})
		}

		// Convert type string to enum
		sensorType := pb.SensorType_SENSOR_TYPE_UNSPECIFIED
		switch strings.ToUpper(reqBody.Type) {
		case "GPS_TRACKER":
			sensorType = pb.SensorType_SENSOR_TYPE_GPS_TRACKER
		case "WEATHER_STATION":
			sensorType = pb.SensorType_SENSOR_TYPE_WEATHER_STATION
		case "VEHICLE_TRACKER":
			sensorType = pb.SensorType_SENSOR_TYPE_VEHICLE_TRACKER
		case "IOT_DEVICE":
			sensorType = pb.SensorType_SENSOR_TYPE_IOT_DEVICE
		}

		grpcReq := &pb.CreateSensorRequest{
			Name:        reqBody.Name,
			Description: reqBody.Description,
			Type:        sensorType,
			Location: &pb.Coordinates{
				Latitude:  reqBody.Location.Latitude,
				Longitude: reqBody.Location.Longitude,
				Altitude:  reqBody.Location.Altitude,
			},
			OwnerId:  reqBody.OwnerID,
			Metadata: reqBody.Metadata,
		}

		resp, err := service.CreateSensor(ctx, grpcReq)
		if err != nil {
			return err
		}

		// Check for business logic errors in the response
		switch result := resp.Result.(type) {
		case *pb.CreateSensorResponse_Error:
			statusCode := getHTTPStatusFromError(result.Error)
			return ctx.JSON(statusCode, map[string]string{"error": result.Error.Errors[0].Message})
		case *pb.CreateSensorResponse_Sensor:
			// Convert protobuf sensor to HTTP response format
			httpResponse := convertSensorToHTTPResponse(result.Sensor)
			return ctx.JSON(http.StatusCreated, httpResponse)
		}

		return ctx.JSON(http.StatusInternalServerError, map[string]string{"error": "Unexpected response type"})
	}
}

func handleUpdateSensorKratos(service *grpcsensor.SensorService, helper *log.Helper) kratoshttp.HandlerFunc {
	return func(ctx kratoshttp.Context) error {
		sensorID := ctx.Vars().Get("id")
		helper.Infow("HTTP PUT request received for individual sensor",
			"method", http.MethodPut,
			"sensor_id", sensorID)

		if sensorID == "" {
			return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "Sensor ID required"})
		}

		grpcReq, err := parseUpdateSensorRequest(ctx, sensorID)
		if err != nil {
			return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
		}

		resp, err := service.UpdateSensor(ctx, grpcReq)
		if err != nil {
			return err
		}

		return handleUpdateSensorResponse(ctx, resp)
	}
}

// UpdateSensorRequest represents the HTTP request body for updating a sensor
type UpdateSensorRequest struct {
	Name     *string `json:"name,omitempty"`
	Status   *string `json:"status,omitempty"`
	Location *struct {
		Latitude  float64 `json:"latitude"`
		Longitude float64 `json:"longitude"`
		Altitude  float64 `json:"altitude"`
	} `json:"location,omitempty"`
	BatteryLevel    *float64          `json:"battery_level,omitempty"`
	FirmwareVersion *string           `json:"firmware_version,omitempty"`
	Metadata        map[string]string `json:"metadata,omitempty"`
}

// parseUpdateSensorRequest parses and validates the update sensor request
func parseUpdateSensorRequest(ctx kratoshttp.Context, sensorID string) (*pb.UpdateSensorRequest, error) {
	var reqBody UpdateSensorRequest

	if err := ctx.Bind(&reqBody); err != nil {
		return nil, err
	}

	grpcReq := &pb.UpdateSensorRequest{Id: sensorID}

	populateUpdateSensorRequest(grpcReq, &reqBody)

	return grpcReq, nil
}

// populateUpdateSensorRequest populates the gRPC request from HTTP request body
func populateUpdateSensorRequest(grpcReq *pb.UpdateSensorRequest, reqBody *UpdateSensorRequest) {
	if reqBody.Name != nil {
		grpcReq.Name = *reqBody.Name
	}

	if reqBody.Location != nil {
		grpcReq.Location = &pb.Coordinates{
			Latitude:  reqBody.Location.Latitude,
			Longitude: reqBody.Location.Longitude,
			Altitude:  reqBody.Location.Altitude,
		}
	}

	if reqBody.BatteryLevel != nil {
		grpcReq.BatteryLevel = *reqBody.BatteryLevel
	}

	if reqBody.FirmwareVersion != nil {
		grpcReq.FirmwareVersion = *reqBody.FirmwareVersion
	}

	if reqBody.Metadata != nil {
		grpcReq.Metadata = reqBody.Metadata
	}
}

// handleUpdateSensorResponse handles the gRPC response for update sensor
func handleUpdateSensorResponse(ctx kratoshttp.Context, resp *pb.UpdateSensorResponse) error {
	switch result := resp.Result.(type) {
	case *pb.UpdateSensorResponse_Error:
		statusCode := getHTTPStatusFromError(result.Error)
		return ctx.JSON(statusCode, map[string]string{"error": result.Error.Errors[0].Message})
	case *pb.UpdateSensorResponse_Sensor:
		httpResponse := convertSensorToHTTPResponse(result.Sensor)
		return ctx.JSON(http.StatusOK, httpResponse)
	default:
		return ctx.JSON(http.StatusInternalServerError, map[string]string{"error": "Unexpected response type"})
	}
}

func handleDeleteSensorKratos(service *grpcsensor.SensorService, helper *log.Helper) kratoshttp.HandlerFunc {
	return func(ctx kratoshttp.Context) error {
		// Extract sensor ID from path parameter using kratos context
		sensorID := ctx.Vars().Get("id")

		helper.Infow("HTTP DELETE request received for individual sensor",
			"method", http.MethodDelete,
			"sensor_id", sensorID)

		if sensorID == "" {
			return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "Sensor ID required"})
		}

		grpcReq := &pb.DeleteSensorRequest{
			Id: sensorID,
		}

		resp, err := service.DeleteSensor(ctx, grpcReq)
		if err != nil {
			return err
		}

		// Check for business logic errors in the response
		switch result := resp.Result.(type) {
		case *pb.DeleteSensorResponse_Error:
			statusCode := getHTTPStatusFromError(result.Error)
			return ctx.JSON(statusCode, map[string]string{"error": result.Error.Errors[0].Message})
		case *pb.DeleteSensorResponse_Success:
			return ctx.JSON(http.StatusNoContent, nil)
		}

		return ctx.JSON(http.StatusInternalServerError, map[string]string{"error": "Unexpected response type"})
	}
}

func handleNearestSensorKratos(service *grpcsensor.SensorService, helper *log.Helper) kratoshttp.HandlerFunc {
	return func(ctx kratoshttp.Context) error {
		helper.Infow("HTTP GET request received for nearest sensor", "method", http.MethodGet)

		lat, lng, err := parseCoordinatesFromQuery(ctx)
		if err != nil {
			return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
		}

		grpcReq := createRadiusSearchRequest(lat, lng)

		resp, err := service.SearchSensors(ctx, grpcReq)
		if err != nil {
			return err
		}

		return handleNearestSensorResponse(ctx, resp, lat, lng)
	}
}

// parseCoordinatesFromQuery parses latitude and longitude from query parameters
func parseCoordinatesFromQuery(ctx kratoshttp.Context) (float64, float64, error) {
	queryParams := ctx.Query()
	latStr := queryParams.Get("lat")
	lngStr := queryParams.Get("lng")

	if latStr == "" || lngStr == "" {
		return 0, 0, fmt.Errorf("lat and lng query parameters are required")
	}

	lat, err := strconv.ParseFloat(latStr, 64)
	if err != nil {
		return 0, 0, fmt.Errorf("invalid latitude value")
	}

	lng, err := strconv.ParseFloat(lngStr, 64)
	if err != nil {
		return 0, 0, fmt.Errorf("invalid longitude value")
	}

	return lat, lng, nil
}

// createRadiusSearchRequest creates a gRPC request for radius search
func createRadiusSearchRequest(lat, lng float64) *pb.SearchSensorsRequest {
	return &pb.SearchSensorsRequest{
		Query: &pb.SearchSensorsRequest_RadiusSearch{
			RadiusSearch: &pb.RadiusSearch{
				Center: &pb.Coordinates{
					Latitude:  lat,
					Longitude: lng,
				},
				RadiusMeters: 100000.0, // 100km in meters
			},
		},
	}
}

// handleNearestSensorResponse processes the search response to find the nearest sensor
func handleNearestSensorResponse(ctx kratoshttp.Context, resp *pb.SearchSensorsResponse, lat, lng float64) error {
	switch result := resp.Result.(type) {
	case *pb.SearchSensorsResponse_Error:
		return ctx.JSON(http.StatusInternalServerError, map[string]string{"error": result.Error.Errors[0].Message})
	case *pb.SearchSensorsResponse_Sensors:
		sensors := result.Sensors.Sensors
		if len(sensors) == 0 {
			return ctx.JSON(http.StatusNotFound, map[string]string{"error": "No sensors found"})
		}

		nearestSensor := findNearestSensor(sensors, lat, lng)
		if nearestSensor == nil {
			return ctx.JSON(http.StatusNotFound, map[string]string{"error": "No valid sensors found"})
		}

		httpResponse := convertSensorToHTTPResponse(nearestSensor)
		return ctx.JSON(http.StatusOK, httpResponse)
	default:
		return ctx.JSON(http.StatusInternalServerError, map[string]string{"error": "Unexpected response type"})
	}
}

// findNearestSensor finds the sensor with the minimum distance from the given coordinates
func findNearestSensor(sensors []*pb.Sensor, lat, lng float64) *pb.Sensor {
	var nearestSensor *pb.Sensor
	minDistance := float64(^uint(0) >> 1) // Max float64

	for _, sensor := range sensors {
		if sensor.Location == nil {
			continue
		}

		distance := calculateSquaredDistance(sensor.Location.Latitude, sensor.Location.Longitude, lat, lng)
		if distance < minDistance {
			minDistance = distance
			nearestSensor = sensor
		}
	}

	return nearestSensor
}

// calculateSquaredDistance calculates squared Euclidean distance between two points
func calculateSquaredDistance(lat1, lng1, lat2, lng2 float64) float64 {
	deltaLat := lat1 - lat2
	deltaLng := lng1 - lng2
	return deltaLat*deltaLat + deltaLng*deltaLng
}

// getHTTPStatusFromError converts protobuf error to HTTP status code
func getHTTPStatusFromError(errorResp *pb.ErrorResponse) int {
	if len(errorResp.Errors) == 0 {
		return http.StatusInternalServerError
	}

	switch errorResp.Errors[0].Code {
	case "VALIDATION_ERROR":
		return http.StatusBadRequest
	case "SENSOR_NOT_FOUND", "NOT_FOUND":
		return http.StatusNotFound
	case "SENSOR_ALREADY_EXISTS", "ALREADY_EXISTS":
		return http.StatusConflict
	case "SENSOR_PERMISSION_DENIED":
		return http.StatusForbidden
	case "CONCURRENT_MODIFICATION":
		return http.StatusConflict
	case "LOCATION_OUT_OF_BOUNDS":
		return http.StatusBadRequest
	default:
		return http.StatusInternalServerError
	}
}

// convertSensorToHTTPResponse converts a protobuf sensor to HTTP response format
func convertSensorToHTTPResponse(sensor *pb.Sensor) map[string]interface{} {
	response := map[string]interface{}{
		"uuid": sensor.Id,
		"name": sensor.Name,
	}

	if sensor.Location != nil {
		response["location"] = map[string]float64{
			"lat": sensor.Location.Latitude,
			"lng": sensor.Location.Longitude,
		}
		if sensor.Location.Altitude != 0 {
			response["location"].(map[string]float64)["altitude"] = sensor.Location.Altitude
		}
	}

	// Set empty tags array since protobuf Sensor doesn't have tags field
	response["tags"] = []string{}

	if len(sensor.Metadata) > 0 {
		// Convert protobuf map to interface{} map for JSON
		meta := make(map[string]interface{})
		for k, v := range sensor.Metadata {
			meta[k] = v
		}
		response["meta"] = meta
	}

	return response
}

package http

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-kratos/kratos/v2/log"
	kratoshttp "github.com/go-kratos/kratos/v2/transport/http"

	pb "github.com/andrewdeandrade/gridtelemetry/api/v1/proto"
	"github.com/andrewdeandrade/gridtelemetry/internal/common/tenancy"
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

	// Create a router for all routes (tenancy handled by server-level HTTP filter)
	router := httpServer.Route("/")

	// Register routes
	registerHealthRoute(router, helper, healthService)
	registerSensorRoutes(router, helper, sensorService)
}

// registerHealthRoute registers the health endpoint
func registerHealthRoute(router *kratoshttp.Router, helper *log.Helper, healthService *grpchealth.HealthService) {
	router.GET("/health", func(ctx kratoshttp.Context) error {
		helper.Info("=== HEALTH HANDLER CALLED ===")
		// DEBUG: Try to extract tenancy from request context
		if request := ctx.Request(); request != nil {
			baggageHeader := request.Header.Get("baggage")
			helper.Infow("HEALTH DEBUG: received baggage header", "baggage", baggageHeader)

			// Try to extract tenancy using our propagator
			propagator := tenancy.NewTenancyPropagator()
			extractedCtx := propagator.ExtractHTTP(ctx, request.Header)
			if tenancyID, err := tenancy.GetTenancy(extractedCtx); err == nil {
				helper.Infow("HEALTH DEBUG: successfully extracted tenancy", "tenancy", tenancyID)
			} else {
				helper.Infow("HEALTH DEBUG: failed to extract tenancy", "error", err.Error())
			}
		}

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
}

// registerSensorRoutes registers all sensor-related routes
func registerSensorRoutes(router *kratoshttp.Router, helper *log.Helper, sensorService *grpcsensor.SensorService) {
	// Register SPECIFIC routes FIRST (before parameterized routes)
	router.GET("/sensors/nearest", handleNearestSensorKratos(sensorService, helper))

	// Register collection creation endpoint
	router.POST("/sensors", handleCreateSensorKratos(sensorService, helper))

	// Register individual sensor routes
	router.GET("/sensors/{id}", handleGetSensorKratos(sensorService, helper))
	router.PUT("/sensors/{id}", handleUpdateSensorKratos(sensorService, helper))
	router.DELETE("/sensors/{id}", handleDeleteSensorKratos(sensorService, helper))
}

// handleGetSensorKratos handles GET requests for individual sensors
func handleGetSensorKratos(sensorService *grpcsensor.SensorService, _ *log.Helper) kratoshttp.HandlerFunc {
	return func(ctx kratoshttp.Context) error {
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
	}
}

// Kratos-style handler functions that return kratoshttp.HandlerFunc

func handleCreateSensorKratos(service *grpcsensor.SensorService, helper *log.Helper) kratoshttp.HandlerFunc {
	return func(ctx kratoshttp.Context) error {
		helper.Infow("HTTP POST request received", "path", "/sensors", "method", http.MethodPost)

		reqBody, err := parseCreateSensorRequest(ctx)
		if err != nil {
			return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid JSON"})
		}

		grpcReq := buildCreateSensorRequest(reqBody)
		resp, err := service.CreateSensor(ctx, grpcReq)
		if err != nil {
			return err
		}

		return handleCreateSensorResponse(ctx, resp)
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
	Version  *int64  `json:"version,omitempty"`
	Location *struct {
		Latitude  float64 `json:"latitude"`
		Longitude float64 `json:"longitude"`
		Altitude  float64 `json:"altitude"`
	} `json:"location,omitempty"`
	BatteryLevel    *float64          `json:"battery_level,omitempty"`
	FirmwareVersion *string           `json:"firmware_version,omitempty"`
	Metadata        map[string]string `json:"metadata,omitempty"`
	Tags            []string          `json:"tags,omitempty"`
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

	if reqBody.Version != nil {
		grpcReq.Version = *reqBody.Version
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

	// Handle metadata and tags
	if reqBody.Metadata != nil || reqBody.Tags != nil {
		grpcReq.Metadata = buildMetadataMap(reqBody.Metadata, reqBody.Tags)
	}
}

// buildMetadataMap combines regular metadata and tags into a single metadata map
func buildMetadataMap(metadata map[string]string, tags []string) map[string]string {
	result := make(map[string]string)

	// Copy existing metadata
	for key, value := range metadata {
		result[key] = value
	}

	// Add tags to metadata if provided
	if tags != nil {
		if len(tags) > 0 {
			result["_http_tags"] = strings.Join(tags, ",")
		} else {
			// If tags is empty array, remove the tag key
			result["_http_tags"] = ""
		}
	}

	return result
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
		"uuid":    sensor.Id,
		"name":    sensor.Name,
		"version": sensor.Version, // Include version for optimistic locking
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

	// Extract tags and metadata
	tags, meta := extractTagsAndMetadata(sensor.Metadata)
	response["tags"] = tags

	if len(meta) > 0 {
		response["meta"] = meta
	}

	return response
}

// extractTagsAndMetadata separates tags from other metadata
func extractTagsAndMetadata(metadata map[string]string) ([]string, map[string]string) {
	var tags []string
	meta := make(map[string]string)

	for key, value := range metadata {
		if key == "_http_tags" {
			if value != "" {
				tags = strings.Split(value, ",")
			}
		} else {
			meta[key] = value
		}
	}

	return tags, meta
}

// CreateSensorRequest represents the HTTP request body for creating a sensor
type CreateSensorRequest struct {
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
	Tags     []string          `json:"tags"`
}

// parseCreateSensorRequest parses and validates the create sensor request
func parseCreateSensorRequest(ctx kratoshttp.Context) (*CreateSensorRequest, error) {
	var reqBody CreateSensorRequest
	return &reqBody, ctx.Bind(&reqBody)
}

// buildCreateSensorRequest builds the gRPC request from HTTP request body
func buildCreateSensorRequest(reqBody *CreateSensorRequest) *pb.CreateSensorRequest {
	sensorType := convertSensorType(reqBody.Type)
	metadata := buildCreateMetadata(reqBody)

	return &pb.CreateSensorRequest{
		Name:        reqBody.Name,
		Description: reqBody.Description,
		Type:        sensorType,
		Location: &pb.Coordinates{
			Latitude:  reqBody.Location.Latitude,
			Longitude: reqBody.Location.Longitude,
			Altitude:  reqBody.Location.Altitude,
		},
		OwnerId:  reqBody.OwnerID,
		Metadata: metadata,
	}
}

// convertSensorType converts type string to enum
func convertSensorType(typeStr string) pb.SensorType {
	switch strings.ToUpper(typeStr) {
	case "GPS_TRACKER":
		return pb.SensorType_SENSOR_TYPE_GPS_TRACKER
	case "WEATHER_STATION":
		return pb.SensorType_SENSOR_TYPE_WEATHER_STATION
	case "VEHICLE_TRACKER":
		return pb.SensorType_SENSOR_TYPE_VEHICLE_TRACKER
	case "IOT_DEVICE":
		return pb.SensorType_SENSOR_TYPE_IOT_DEVICE
	default:
		return pb.SensorType_SENSOR_TYPE_UNSPECIFIED
	}
}

// buildCreateMetadata prepares metadata map including tags
func buildCreateMetadata(reqBody *CreateSensorRequest) map[string]string {
	return buildMetadataMap(reqBody.Metadata, reqBody.Tags)
}

// handleCreateSensorResponse handles the gRPC response for create sensor
func handleCreateSensorResponse(ctx kratoshttp.Context, resp *pb.CreateSensorResponse) error {
	switch result := resp.Result.(type) {
	case *pb.CreateSensorResponse_Error:
		statusCode := getHTTPStatusFromError(result.Error)
		return ctx.JSON(statusCode, map[string]string{"error": result.Error.Errors[0].Message})
	case *pb.CreateSensorResponse_Sensor:
		httpResponse := convertSensorToHTTPResponse(result.Sensor)
		return ctx.JSON(http.StatusCreated, httpResponse)
	default:
		return ctx.JSON(http.StatusInternalServerError, map[string]string{"error": "Unexpected response type"})
	}
}

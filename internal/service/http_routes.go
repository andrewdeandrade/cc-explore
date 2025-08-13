package service

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	kratoshttp "github.com/go-kratos/kratos/v2/transport/http"
	"github.com/go-kratos/kratos/v2/log"
	
	pb "github.com/andrewdeandrade/gridtelemetry/api/v1/proto"
)

// RegisterHTTPRoutes registers basic HTTP routes for e2e testing
func RegisterHTTPRoutes(
	httpServer *kratoshttp.Server,
	sensorService *SensorService,
	healthService *HealthService,
	metricsService *MetricsService,
) {
	logger := log.GetLogger()
	// Health endpoint
	httpServer.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		req := &pb.HealthRequest{}
		resp, err := healthService.Check(context.Background(), req)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(map[string]interface{}{
			"status": "healthy",
			"version": resp.Version,
			"uptime_seconds": resp.UptimeSeconds,
			"checks": resp.Checks,
		}); err != nil {
			http.Error(w, "Failed to encode response", http.StatusInternalServerError)
			return
		}
	})

	// Metrics endpoint  
	httpServer.HandleFunc("/metrics", func(w http.ResponseWriter, r *http.Request) {
		req := &pb.MetricsRequest{}
		resp, err := metricsService.GetMetrics(context.Background(), req)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(resp); err != nil {
			http.Error(w, "Failed to encode response", http.StatusInternalServerError)
			return
		}
	})

	// Sensor CRUD endpoints
	httpServer.HandleFunc("/sensors", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			handleCreateSensor(w, r, sensorService)
		case http.MethodGet:
			handleListSensors(w, r, sensorService)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	// Special endpoint for nearest sensor search
	httpServer.HandleFunc("/sensors/nearest", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			handleNearestSensor(w, r, sensorService)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	// Individual sensor operations - register with more explicit patterns
	// This pattern should catch /sensors/{anything}
	httpServer.HandleFunc("/sensors/", func(w http.ResponseWriter, r *http.Request) {
		// Log all requests to this handler with structured logging
		helper := log.NewHelper(logger)
		helper.Infow("HTTP request received for sensor route with trailing slash", 
			"path", r.URL.Path, 
			"method", r.Method,
			"remote_addr", r.RemoteAddr)
		
		handleSensorByID(sensorService, logger)(w, r)
	})
}

// handleSensorByID creates a handler function for individual sensor operations
func handleSensorByID(sensorService *SensorService, logger log.Logger) http.HandlerFunc {
	helper := log.NewHelper(logger)
	return func(w http.ResponseWriter, r *http.Request) {
		// Log all requests to this handler with structured logging
		helper.Infow("HTTP request received for individual sensor operation", 
			"path", r.URL.Path, 
			"method", r.Method,
			"remote_addr", r.RemoteAddr)
		
		// Extract sensor ID from path
		path := strings.TrimPrefix(r.URL.Path, "/sensors/")
		parts := strings.Split(path, "/")
		sensorID := parts[0]
		
		helper.Infow("Extracted sensor ID from path", 
			"sensor_id", sensorID, 
			"original_path", r.URL.Path,
			"trimmed_path", path)
		
		// Skip if this is the nearest endpoint (handled separately)
		if sensorID == "nearest" {
			http.Error(w, "Use /sensors/nearest endpoint for nearest search", http.StatusBadRequest)
			return
		}
		
		if sensorID == "" {
			http.Error(w, "Sensor ID required", http.StatusBadRequest)
			return
		}

		switch r.Method {
		case http.MethodGet:
			helper.Infow("Calling handleGetSensor", "sensor_id", sensorID, "method", r.Method)
			handleGetSensor(w, r, sensorService, sensorID)
		case http.MethodPut:
			helper.Infow("Calling handleUpdateSensor", "sensor_id", sensorID, "method", r.Method)
			handleUpdateSensor(w, r, sensorService, sensorID)
		case http.MethodDelete:
			helper.Infow("Calling handleDeleteSensor", "sensor_id", sensorID, "method", r.Method)
			handleDeleteSensor(w, r, sensorService, sensorID)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	}
}

func handleCreateSensor(w http.ResponseWriter, r *http.Request, service *SensorService) {
	var reqBody struct {
		Name        string  `json:"name"`
		Description string  `json:"description"`
		Type        string  `json:"type"`
		Location    struct {
			Latitude  float64 `json:"latitude"`
			Longitude float64 `json:"longitude"`
			Altitude  float64 `json:"altitude"`
		} `json:"location"`
		OwnerID  string            `json:"owner_id"`
		Metadata map[string]string `json:"metadata"`
	}

	if err := json.NewDecoder(r.Body).Decode(&reqBody); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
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

	req := &pb.CreateSensorRequest{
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

	resp, err := service.CreateSensor(context.Background(), req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Check for business logic errors in the response
	switch result := resp.Result.(type) {
	case *pb.CreateSensorResponse_Error:
		statusCode := getHTTPStatusFromError(result.Error)
		http.Error(w, result.Error.Errors[0].Message, statusCode)
		return
	case *pb.CreateSensorResponse_Sensor:
		// Convert protobuf sensor to HTTP response format
		httpResponse := convertSensorToHTTPResponse(result.Sensor)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		if err := json.NewEncoder(w).Encode(httpResponse); err != nil {
			http.Error(w, "Failed to encode response", http.StatusInternalServerError)
			return
		}
	}
}

func handleGetSensor(w http.ResponseWriter, _ *http.Request, service *SensorService, sensorID string) {
	req := &pb.GetSensorRequest{
		Id: sensorID,
	}

	resp, err := service.GetSensor(context.Background(), req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Check for business logic errors in the response
	switch result := resp.Result.(type) {
	case *pb.GetSensorResponse_Error:
		statusCode := getHTTPStatusFromError(result.Error)
		http.Error(w, result.Error.Errors[0].Message, statusCode)
		return
	case *pb.GetSensorResponse_Sensor:
		// Convert protobuf sensor to HTTP response format
		httpResponse := convertSensorToHTTPResponse(result.Sensor)
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(httpResponse); err != nil {
			http.Error(w, "Failed to encode response", http.StatusInternalServerError)
			return
		}
	}
}

func handleUpdateSensor(w http.ResponseWriter, r *http.Request, service *SensorService, sensorID string) {
	var reqBody struct {
		Name     *string `json:"name,omitempty"`
		Status   *string `json:"status,omitempty"`
		Location *struct {
			Latitude  float64 `json:"latitude"`
			Longitude float64 `json:"longitude"`
			Altitude  float64 `json:"altitude"`
		} `json:"location,omitempty"`
		BatteryLevel     *float64          `json:"battery_level,omitempty"`
		FirmwareVersion  *string           `json:"firmware_version,omitempty"`
		Metadata         map[string]string `json:"metadata,omitempty"`
	}

	if err := json.NewDecoder(r.Body).Decode(&reqBody); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	req := &pb.UpdateSensorRequest{
		Id: sensorID,
	}

	if reqBody.Name != nil {
		req.Name = *reqBody.Name
	}

	if reqBody.Location != nil {
		req.Location = &pb.Coordinates{
			Latitude:  reqBody.Location.Latitude,
			Longitude: reqBody.Location.Longitude,
			Altitude:  reqBody.Location.Altitude,
		}
	}

	if reqBody.BatteryLevel != nil {
		req.BatteryLevel = *reqBody.BatteryLevel
	}

	if reqBody.FirmwareVersion != nil {
		req.FirmwareVersion = *reqBody.FirmwareVersion
	}

	if reqBody.Metadata != nil {
		req.Metadata = reqBody.Metadata
	}

	resp, err := service.UpdateSensor(context.Background(), req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Check for business logic errors in the response
	switch result := resp.Result.(type) {
	case *pb.UpdateSensorResponse_Error:
		statusCode := getHTTPStatusFromError(result.Error)
		http.Error(w, result.Error.Errors[0].Message, statusCode)
		return
	case *pb.UpdateSensorResponse_Sensor:
		// Convert protobuf sensor to HTTP response format
		httpResponse := convertSensorToHTTPResponse(result.Sensor)
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(httpResponse); err != nil {
			http.Error(w, "Failed to encode response", http.StatusInternalServerError)
			return
		}
	}
}

func handleDeleteSensor(w http.ResponseWriter, _ *http.Request, service *SensorService, sensorID string) {
	req := &pb.DeleteSensorRequest{
		Id: sensorID,
	}

	resp, err := service.DeleteSensor(context.Background(), req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Check for business logic errors in the response
	switch result := resp.Result.(type) {
	case *pb.DeleteSensorResponse_Error:
		statusCode := getHTTPStatusFromError(result.Error)
		http.Error(w, result.Error.Errors[0].Message, statusCode)
		return
	case *pb.DeleteSensorResponse_Success:
		w.WriteHeader(http.StatusNoContent)
	}
}

func handleListSensors(w http.ResponseWriter, r *http.Request, service *SensorService) {
	req := &pb.ListSensorsRequest{
		Pagination: &pb.PaginationRequest{},
	}

	// Parse query parameters
	if pageSize := r.URL.Query().Get("page_size"); pageSize != "" {
		if ps, err := strconv.ParseInt(pageSize, 10, 32); err == nil {
			req.Pagination.PageSize = int32(ps)
		}
	}

	if pageToken := r.URL.Query().Get("page_token"); pageToken != "" {
		req.Pagination.PageToken = pageToken
	}

	if ownerID := r.URL.Query().Get("owner_id"); ownerID != "" {
		req.OwnerId = ownerID
	}

	resp, err := service.ListSensors(context.Background(), req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Check for business logic errors in the response
	switch result := resp.Result.(type) {
	case *pb.ListSensorsResponse_Error:
		statusCode := getHTTPStatusFromError(result.Error)
		http.Error(w, result.Error.Errors[0].Message, statusCode)
		return
	case *pb.ListSensorsResponse_Sensors:
		w.Header().Set("Content-Type", "application/json")
		// Convert protobuf sensors to HTTP response format
		httpSensors := make([]map[string]interface{}, len(result.Sensors.Sensors))
		for i, sensor := range result.Sensors.Sensors {
			httpSensors[i] = convertSensorToHTTPResponse(sensor)
		}
		if err := json.NewEncoder(w).Encode(httpSensors); err != nil {
			http.Error(w, "Failed to encode response", http.StatusInternalServerError)
			return
		}
	}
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

func handleNearestSensor(w http.ResponseWriter, r *http.Request, service *SensorService) {
	// Parse query parameters
	latStr := r.URL.Query().Get("lat")
	lngStr := r.URL.Query().Get("lng")
	
	if latStr == "" || lngStr == "" {
		http.Error(w, "lat and lng query parameters are required", http.StatusBadRequest)
		return
	}
	
	lat, err := strconv.ParseFloat(latStr, 64)
	if err != nil {
		http.Error(w, "Invalid latitude value", http.StatusBadRequest)
		return
	}
	
	lng, err := strconv.ParseFloat(lngStr, 64)
	if err != nil {
		http.Error(w, "Invalid longitude value", http.StatusBadRequest)
		return
	}
	
	// Use a radius search to find nearby sensors, then find the nearest one
	// Start with a reasonable search radius (e.g., 100km)
	searchRadius := 100000.0 // 100km in meters
	
	req := &pb.SearchSensorsRequest{
		Query: &pb.SearchSensorsRequest_RadiusSearch{
			RadiusSearch: &pb.RadiusSearch{
				Center: &pb.Coordinates{
					Latitude:  lat,
					Longitude: lng,
				},
				RadiusMeters: searchRadius,
			},
		},
	}
	
	resp, err := service.SearchSensors(context.Background(), req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	
	// Handle potential error response
	switch result := resp.Result.(type) {
	case *pb.SearchSensorsResponse_Error:
		http.Error(w, result.Error.Errors[0].Message, http.StatusInternalServerError)
		return
	case *pb.SearchSensorsResponse_Sensors:
		sensors := result.Sensors.Sensors
		if len(sensors) == 0 {
			http.Error(w, "No sensors found", http.StatusNotFound)
			return
		}
		
		// Find the nearest sensor by calculating distances
		var nearestSensor *pb.Sensor
		minDistance := float64(^uint(0) >> 1) // Max float64
		
		for _, sensor := range sensors {
			if sensor.Location == nil {
				continue
			}
			
			// Simple distance calculation (not accounting for Earth's curvature)
			deltaLat := sensor.Location.Latitude - lat
			deltaLng := sensor.Location.Longitude - lng
			distance := deltaLat*deltaLat + deltaLng*deltaLng
			
			if distance < minDistance {
				minDistance = distance
				nearestSensor = sensor
			}
		}
		
		if nearestSensor == nil {
			http.Error(w, "No valid sensors found", http.StatusNotFound)
			return
		}
		
		// Convert protobuf sensor to HTTP response format
		httpResponse := convertSensorToHTTPResponse(nearestSensor)
		
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(httpResponse); err != nil {
			http.Error(w, "Failed to encode response", http.StatusInternalServerError)
			return
		}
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
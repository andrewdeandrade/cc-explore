package service

import (
	"net/http"
	"strconv"
	"strings"

	kratoshttp "github.com/go-kratos/kratos/v2/transport/http"
	"github.com/go-kratos/kratos/v2/log"
	
	pb "github.com/andrewdeandrade/gridtelemetry/api/v1/proto"
)


// RegisterHTTPRoutes registers basic HTTP routes for e2e testing using kratos best practices
func RegisterHTTPRoutes(
	httpServer *kratoshttp.Server,
	sensorService *SensorService,
	healthService *HealthService,
	metricsService *MetricsService,
) {
	logger := log.GetLogger()
	helper := log.NewHelper(logger)
	
	// Create a router for API routes - following kratos example pattern
	r := httpServer.Route("/")
	
	// Health endpoint - direct registration
	r.GET("/health", func(ctx kratoshttp.Context) error {
		healthReq := &pb.HealthRequest{}
		resp, err := healthService.Check(ctx, healthReq)
		if err != nil {
			return err
		}
		
		response := map[string]interface{}{
			"status": "healthy",
			"version": resp.Version,
			"uptime_seconds": resp.UptimeSeconds,
			"checks": resp.Checks,
		}
		
		return ctx.JSON(http.StatusOK, response)
	})

	// Metrics endpoint
	r.GET("/metrics", func(ctx kratoshttp.Context) error {
		metricsReq := &pb.MetricsRequest{}
		resp, err := metricsService.GetMetrics(ctx, metricsReq)
		if err != nil {
			return err
		}
		
		return ctx.JSON(http.StatusOK, resp)
	})

	// Register SPECIFIC routes FIRST (before parameterized routes)
	r.GET("/sensors/nearest", handleNearestSensorKratos(sensorService, helper))
	
	// Register collection creation endpoint  
	r.POST("/sensors", handleCreateSensorKratos(sensorService, helper))
	
	// Use {id} syntax matching the kratos examples exactly
	r.GET("/sensors/{id}", func(ctx kratoshttp.Context) error {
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
	
	r.PUT("/sensors/{id}", handleUpdateSensorKratos(sensorService, helper))
	r.DELETE("/sensors/{id}", handleDeleteSensorKratos(sensorService, helper))
}

// Kratos-style handler functions that return kratoshttp.HandlerFunc

func handleCreateSensorKratos(service *SensorService, helper *log.Helper) kratoshttp.HandlerFunc {
	return func(ctx kratoshttp.Context) error {
		helper.Infow("HTTP POST request received", "path", "/sensors", "method", http.MethodPost)
		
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



func handleUpdateSensorKratos(service *SensorService, helper *log.Helper) kratoshttp.HandlerFunc {
	return func(ctx kratoshttp.Context) error {
		// Extract sensor ID from path parameter using kratos context
		sensorID := ctx.Vars().Get("id")
		
		helper.Infow("HTTP PUT request received for individual sensor", 
			"method", http.MethodPut,
			"sensor_id", sensorID)
		
		if sensorID == "" {
			return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "Sensor ID required"})
		}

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

		if err := ctx.Bind(&reqBody); err != nil {
			return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid JSON"})
		}

		grpcReq := &pb.UpdateSensorRequest{
			Id: sensorID,
		}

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

		resp, err := service.UpdateSensor(ctx, grpcReq)
		if err != nil {
			return err
		}

		// Check for business logic errors in the response
		switch result := resp.Result.(type) {
		case *pb.UpdateSensorResponse_Error:
			statusCode := getHTTPStatusFromError(result.Error)
			return ctx.JSON(statusCode, map[string]string{"error": result.Error.Errors[0].Message})
		case *pb.UpdateSensorResponse_Sensor:
			// Convert protobuf sensor to HTTP response format
			httpResponse := convertSensorToHTTPResponse(result.Sensor)
			return ctx.JSON(http.StatusOK, httpResponse)
		}
		
		return ctx.JSON(http.StatusInternalServerError, map[string]string{"error": "Unexpected response type"})
	}
}

func handleDeleteSensorKratos(service *SensorService, helper *log.Helper) kratoshttp.HandlerFunc {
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

func handleNearestSensorKratos(service *SensorService, helper *log.Helper) kratoshttp.HandlerFunc {
	return func(ctx kratoshttp.Context) error {
		helper.Infow("HTTP GET request received for nearest sensor", 
			"method", http.MethodGet)
		
		// Parse query parameters
		queryParams := ctx.Query()
		latStr := queryParams.Get("lat")
		lngStr := queryParams.Get("lng")
		
		if latStr == "" || lngStr == "" {
			return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "lat and lng query parameters are required"})
		}
		
		lat, err := strconv.ParseFloat(latStr, 64)
		if err != nil {
			return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid latitude value"})
		}
		
		lng, err := strconv.ParseFloat(lngStr, 64)
		if err != nil {
			return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid longitude value"})
		}
		
		// Use a radius search to find nearby sensors, then find the nearest one
		searchRadius := 100000.0 // 100km in meters
		
		grpcReq := &pb.SearchSensorsRequest{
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
		
		resp, err := service.SearchSensors(ctx, grpcReq)
		if err != nil {
			return err
		}
		
		// Handle potential error response
		switch result := resp.Result.(type) {
		case *pb.SearchSensorsResponse_Error:
			return ctx.JSON(http.StatusInternalServerError, map[string]string{"error": result.Error.Errors[0].Message})
		case *pb.SearchSensorsResponse_Sensors:
			sensors := result.Sensors.Sensors
			if len(sensors) == 0 {
				return ctx.JSON(http.StatusNotFound, map[string]string{"error": "No sensors found"})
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
				return ctx.JSON(http.StatusNotFound, map[string]string{"error": "No valid sensors found"})
			}
			
			// Convert protobuf sensor to HTTP response format
			httpResponse := convertSensorToHTTPResponse(nearestSensor)
			return ctx.JSON(http.StatusOK, httpResponse)
		}
		
		return ctx.JSON(http.StatusInternalServerError, map[string]string{"error": "Unexpected response type"})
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
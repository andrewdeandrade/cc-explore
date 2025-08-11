package service

import (
	"time"
	
	"google.golang.org/protobuf/types/known/timestamppb"
	
	pb "github.com/andrewdeandrade/gridtelemetry/api/v1/proto"
	"github.com/andrewdeandrade/gridtelemetry/internal/biz"
)

// convertSensorToProto converts business sensor to protobuf sensor
func convertSensorToProto(sensor *biz.Sensor) *pb.Sensor {
	pbSensor := &pb.Sensor{
		Id:              sensor.ID,
		Name:            sensor.Name,
		Description:     sensor.Description,
		Type:            pb.SensorType(sensor.Type),
		Status:          pb.SensorStatus(sensor.Status),
		CreatedAt:       timestamppb.New(sensor.CreatedAt),
		UpdatedAt:       timestamppb.New(sensor.UpdatedAt),
		LastSeen:        timestamppb.New(sensor.LastSeen),
		Metadata:        sensor.Metadata,
		BatteryLevel:    sensor.BatteryLevel,
		FirmwareVersion: sensor.FirmwareVersion,
		OwnerId:         sensor.OwnerID,
	}
	
	if sensor.Location != nil {
		pbSensor.Location = &pb.Coordinates{
			Latitude:  sensor.Location.Latitude,
			Longitude: sensor.Location.Longitude,
			Altitude:  sensor.Location.Altitude,
		}
	}
	
	return pbSensor
}

// convertErrorToResponse converts business error to protobuf error response
func convertErrorToResponse(err error) *pb.ErrorResponse {
	// TODO: Implement proper error conversion based on error types
	return &pb.ErrorResponse{
		Errors: []*pb.ErrorDetail{
			{
				Type:    pb.ErrorType_ERROR_TYPE_GENERIC,
				Code:    "INTERNAL_ERROR",
				Message: err.Error(),
			},
		},
		RequestId: "request-id", // TODO: Get from context
		Timestamp: time.Now().Unix(),
	}
}

// convertStatusesToBiz converts protobuf statuses to business statuses
func convertStatusesToBiz(statuses []pb.SensorStatus) []biz.SensorStatus {
	if len(statuses) == 0 {
		return nil
	}
	
	result := make([]biz.SensorStatus, len(statuses))
	for i, status := range statuses {
		result[i] = biz.SensorStatus(status)
	}
	return result
}

// convertTypesToBiz converts protobuf types to business types
func convertTypesToBiz(types []pb.SensorType) []biz.SensorType {
	if len(types) == 0 {
		return nil
	}
	
	result := make([]biz.SensorType, len(types))
	for i, sensorType := range types {
		result[i] = biz.SensorType(sensorType)
	}
	return result
}

// Helper functions for pointer conversion
func stringPointer(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func float64Pointer(f float64) *float64 {
	if f == 0 {
		return nil
	}
	return &f
}
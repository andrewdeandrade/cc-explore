// Package mappers provides stateless conversion functions between protobuf and entity types.
// All functions in this package are pure functions that take input types and return converted
// types or errors, without maintaining any internal state.
package mappers

import (
	"fmt"
	
	pb "github.com/andrewdeandrade/gridtelemetry/api/v1/proto"
	"github.com/andrewdeandrade/gridtelemetry/internal/services/gridtelemetry/entities/sensor"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// ProtoToEntity converts protobuf CreateSensorRequest to entity Sensor
func ProtoToEntity(req *pb.CreateSensorRequest) *sensor.Sensor {
	return &sensor.Sensor{
		Name:        req.Name,
		Description: req.Description,
		Type:        sensor.SensorType(req.Type),
		Location: &sensor.Coordinates{
			Latitude:  req.Location.Latitude,
			Longitude: req.Location.Longitude,
			Altitude:  req.Location.Altitude,
		},
		Metadata: req.Metadata,
		OwnerID:  req.OwnerId,
	}
}

// EntityToProto converts entity Sensor to protobuf Sensor
func EntityToProto(sensorEntity *sensor.Sensor) *pb.Sensor {
	// TEMPORARY DEBUG: Print what we're converting
	fmt.Printf("DEBUG EntityToProto: input entity version = %d\n", sensorEntity.Version)
	
	result := &pb.Sensor{
		Id:          sensorEntity.ID,
		Name:        sensorEntity.Name,
		Description: sensorEntity.Description,
		Type:        pb.SensorType(sensorEntity.Type),
		Status:      pb.SensorStatus(sensorEntity.Status),
		Location: &pb.Coordinates{
			Latitude:  sensorEntity.Location.Latitude,
			Longitude: sensorEntity.Location.Longitude,
			Altitude:  sensorEntity.Location.Altitude,
		},
		CreatedAt:       timestamppb.New(sensorEntity.CreatedAt),
		UpdatedAt:       timestamppb.New(sensorEntity.UpdatedAt),
		LastSeen:        timestamppb.New(sensorEntity.LastSeen),
		Metadata:        sensorEntity.Metadata,
		BatteryLevel:    sensorEntity.BatteryLevel,
		FirmwareVersion: sensorEntity.FirmwareVersion,
		OwnerId:         sensorEntity.OwnerID,
		Version:         sensorEntity.Version, // Include version for optimistic locking
	}
	
	// TEMPORARY DEBUG: Print what we created 
	fmt.Printf("DEBUG EntityToProto: result proto version = %d\n", result.Version)
	
	return result
}

// ProtoUpdateToEntity converts protobuf UpdateSensorRequest to entity SensorUpdates
func ProtoUpdateToEntity(req *pb.UpdateSensorRequest) *sensor.SensorUpdates {
	updates := &sensor.SensorUpdates{
		ID:              req.Id,
		Name:            stringPointer(req.Name),
		Description:     stringPointer(req.Description),
		Status:          (*sensor.SensorStatus)(&req.Status),
		BatteryLevel:    float64Pointer(req.BatteryLevel),
		FirmwareVersion: stringPointer(req.FirmwareVersion),
		Metadata:        req.Metadata,
		ExpectedVersion: req.Version, // Required for optimistic locking
	}

	if req.Location != nil {
		updates.Location = &sensor.Coordinates{
			Latitude:  req.Location.Latitude,
			Longitude: req.Location.Longitude,
			Altitude:  req.Location.Altitude,
		}
	}

	return updates
}

// ProtoLocationUpdateToEntity converts protobuf UpdateSensorLocationRequest to entity SensorUpdates
func ProtoLocationUpdateToEntity(req *pb.UpdateSensorLocationRequest) *sensor.SensorUpdates {
	updates := &sensor.SensorUpdates{
		ID: req.Id,
		Location: &sensor.Coordinates{
			Latitude:  req.Location.Latitude,
			Longitude: req.Location.Longitude,
			Altitude:  req.Location.Altitude,
		},
	}

	if req.BatteryLevel > 0 {
		updates.BatteryLevel = float64Pointer(req.BatteryLevel)
	}

	return updates
}

// ProtoFiltersToEntity converts protobuf filters to entity SensorFilters
func ProtoFiltersToEntity(req *pb.ListSensorsRequest) *sensor.SensorFilters {
	filters := &sensor.SensorFilters{
		OwnerID:      req.OwnerId,
		NamePrefix:   req.NamePrefix,
		UpdatedAfter: req.UpdatedAfter.AsTime(),
		SortBy:       req.SortBy,
		SortOrder:    sensor.SortOrder(req.SortOrder),
	}

	// Convert status filters
	if req.Statuses != nil {
		filters.Statuses = make([]sensor.SensorStatus, len(req.Statuses))
		for i, status := range req.Statuses {
			filters.Statuses[i] = sensor.SensorStatus(status)
		}
	}

	// Convert type filters
	if req.Types != nil {
		filters.Types = make([]sensor.SensorType, len(req.Types))
		for i, sensorType := range req.Types {
			filters.Types[i] = sensor.SensorType(sensorType)
		}
	}

	// Convert bounding box
	if req.BoundingBox != nil {
		filters.BoundingBox = &sensor.BoundingBox{
			Southwest: &sensor.Coordinates{
				Latitude:  req.BoundingBox.Southwest.Latitude,
				Longitude: req.BoundingBox.Southwest.Longitude,
			},
			Northeast: &sensor.Coordinates{
				Latitude:  req.BoundingBox.Northeast.Latitude,
				Longitude: req.BoundingBox.Northeast.Longitude,
			},
		}
	}

	// Convert pagination
	if req.Pagination != nil {
		filters.PageSize = req.Pagination.PageSize
		filters.PageToken = req.Pagination.PageToken
	}

	return filters
}

// ProtoSearchFiltersToEntity converts protobuf search filters to entity SensorFilters
func ProtoSearchFiltersToEntity(req *pb.SearchSensorsRequest) *sensor.SensorFilters {
	filters := &sensor.SensorFilters{
		OwnerID: req.OwnerId,
	}

	// Convert status filters
	if req.Statuses != nil {
		filters.Statuses = make([]sensor.SensorStatus, len(req.Statuses))
		for i, status := range req.Statuses {
			filters.Statuses[i] = sensor.SensorStatus(status)
		}
	}

	// Convert type filters
	if req.Types != nil {
		filters.Types = make([]sensor.SensorType, len(req.Types))
		for i, sensorType := range req.Types {
			filters.Types[i] = sensor.SensorType(sensorType)
		}
	}

	// Convert pagination
	if req.Pagination != nil {
		filters.PageSize = req.Pagination.PageSize
		filters.PageToken = req.Pagination.PageToken
	}

	return filters
}

// ProtoSpatialQueryToEntity converts protobuf spatial query to entity SpatialQuery
func ProtoSpatialQueryToEntity(req *pb.SearchSensorsRequest) *sensor.SpatialQuery {
	query := &sensor.SpatialQuery{}

	switch queryType := req.Query.(type) {
	case *pb.SearchSensorsRequest_BoundingBox:
		query.BoundingBox = &sensor.BoundingBox{
			Southwest: &sensor.Coordinates{
				Latitude:  queryType.BoundingBox.Southwest.Latitude,
				Longitude: queryType.BoundingBox.Southwest.Longitude,
			},
			Northeast: &sensor.Coordinates{
				Latitude:  queryType.BoundingBox.Northeast.Latitude,
				Longitude: queryType.BoundingBox.Northeast.Longitude,
			},
		}
	case *pb.SearchSensorsRequest_RadiusSearch:
		query.RadiusSearch = &sensor.RadiusSearch{
			Center: &sensor.Coordinates{
				Latitude:  queryType.RadiusSearch.Center.Latitude,
				Longitude: queryType.RadiusSearch.Center.Longitude,
			},
			RadiusMeters: queryType.RadiusSearch.RadiusMeters,
		}
	case *pb.SearchSensorsRequest_PolygonSearch:
		vertices := make([]*sensor.Coordinates, len(queryType.PolygonSearch.Vertices))
		for i, v := range queryType.PolygonSearch.Vertices {
			vertices[i] = &sensor.Coordinates{
				Latitude:  v.Latitude,
				Longitude: v.Longitude,
			}
		}
		query.PolygonSearch = &sensor.PolygonSearch{
			Vertices: vertices,
		}
	}

	return query
}

// EntityListToProto converts entity SensorListResult to protobuf response
func EntityListToProto(result *sensor.SensorListResult) *pb.SensorList {
	sensors := make([]*pb.Sensor, len(result.Sensors))
	for i, s := range result.Sensors {
		sensors[i] = EntityToProto(s)
	}

	return &pb.SensorList{
		Sensors: sensors,
		Pagination: &pb.PaginationResponse{
			NextPageToken: result.NextPageToken,
			TotalCount:    safeInt64ToInt32(result.TotalCount),
			HasMore:       result.HasMore,
		},
	}
}

// Helper functions for pointer conversions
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

// safeInt64ToInt32 safely converts int64 to int32, capping at MaxInt32 to prevent overflow
func safeInt64ToInt32(value int64) int32 {
	const maxInt32 = 2147483647
	const minInt32 = -2147483648

	if value > maxInt32 {
		return maxInt32
	}
	if value < minInt32 {
		return minInt32
	}
	return int32(value)
}

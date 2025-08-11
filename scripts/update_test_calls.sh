#!/bin/bash

# Update all function calls in the test file
sed -i '' 's/FuzzValidSensorName()/generateValidSensorName()/g' /Users/andrewdeandrade/code/cc-explore/internal/biz/sensor_test.go
sed -i '' 's/FuzzValidDescription()/generateValidDescription()/g' /Users/andrewdeandrade/code/cc-explore/internal/biz/sensor_test.go  
sed -i '' 's/FuzzValidSensorType()/generateValidSensorType()/g' /Users/andrewdeandrade/code/cc-explore/internal/biz/sensor_test.go
sed -i '' 's/FuzzValidCoordinates()/generateValidCoordinates()/g' /Users/andrewdeandrade/code/cc-explore/internal/biz/sensor_test.go
sed -i '' 's/FuzzValidOwnerID()/generateValidOwnerID()/g' /Users/andrewdeandrade/code/cc-explore/internal/biz/sensor_test.go
sed -i '' 's/FuzzValidMetadata()/generateValidMetadata()/g' /Users/andrewdeandrade/code/cc-explore/internal/biz/sensor_test.go
sed -i '' 's/FuzzValidSensorID()/generateValidSensorID()/g' /Users/andrewdeandrade/code/cc-explore/internal/biz/sensor_test.go
sed -i '' 's/FuzzValidSensor()/generateValidSensor()/g' /Users/andrewdeandrade/code/cc-explore/internal/biz/sensor_test.go
sed -i '' 's/FuzzValidBoundingBox()/generateValidBoundingBox()/g' /Users/andrewdeandrade/code/cc-explore/internal/biz/sensor_test.go
sed -i '' 's/FuzzInvalidSensorName(/generateInvalidSensorName(/g' /Users/andrewdeandrade/code/cc-explore/internal/biz/sensor_test.go
sed -i '' 's/FuzzInvalidSensorType(/generateInvalidSensorType(/g' /Users/andrewdeandrade/code/cc-explore/internal/biz/sensor_test.go
sed -i '' 's/FuzzInvalidCoordinates(/generateInvalidCoordinates(/g' /Users/andrewdeandrade/code/cc-explore/internal/biz/sensor_test.go
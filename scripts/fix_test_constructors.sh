#!/bin/bash

# Fix all SensorUsecase constructor calls in tests
sed -i '' 's/uc := &SensorUsecase{repo: repo}/uc := NewSensorUsecase(repo, nil)/g' /Users/andrewdeandrade/code/cc-explore/internal/biz/sensor_test.go
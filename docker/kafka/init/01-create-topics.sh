#!/bin/bash
# GridTelemetry Kafka Topic Creation Script
# This script creates Kafka topics based on the specifications in topics.yaml
#
# Usage: ./01-create-topics.sh [environment]
# Environment: development (default), staging, production

set -euo pipefail

# Configuration
KAFKA_BOOTSTRAP_SERVER=${KAFKA_BOOTSTRAP_SERVER:-kafka:9092}
ENVIRONMENT=${1:-development}
TOPICS_CONFIG_FILE=${TOPICS_CONFIG_FILE:-/kafka-config/topics.yaml}
MAX_RETRIES=30
RETRY_INTERVAL=2

echo "=== GridTelemetry Kafka Topic Setup ==="
echo "Environment: $ENVIRONMENT"
echo "Kafka Bootstrap Server: $KAFKA_BOOTSTRAP_SERVER"
echo "Topics Configuration: $TOPICS_CONFIG_FILE"

# Wait for Kafka to be ready
wait_for_kafka() {
    echo "Waiting for Kafka to be ready..."
    for i in $(seq 1 $MAX_RETRIES); do
        if kafka-topics --bootstrap-server "$KAFKA_BOOTSTRAP_SERVER" --list &>/dev/null; then
            echo "Kafka is ready!"
            return 0
        fi
        echo "Attempt $i/$MAX_RETRIES: Kafka not ready, waiting ${RETRY_INTERVAL}s..."
        sleep $RETRY_INTERVAL
    done
    
    echo "ERROR: Kafka failed to become ready after $MAX_RETRIES attempts"
    return 1
}

# Parse YAML and create topics
create_topics() {
    echo "Creating Kafka topics for environment: $ENVIRONMENT"
    
    # Note: In a production setup, you would use a proper YAML parser
    # For now, we'll define the topics directly based on our specification
    
    # Topic: gridtelemetry-logs
    echo "Creating topic: gridtelemetry-logs"
    kafka-topics --bootstrap-server "$KAFKA_BOOTSTRAP_SERVER" \
        --create \
        --if-not-exists \
        --topic gridtelemetry-logs \
        --partitions 3 \
        --replication-factor 1 \
        --config retention.ms=604800000 \
        --config cleanup.policy=delete \
        --config compression.type=snappy \
        --config segment.ms=3600000
    
    # Topic: gridtelemetry-sensor-events  
    echo "Creating topic: gridtelemetry-sensor-events"
    kafka-topics --bootstrap-server "$KAFKA_BOOTSTRAP_SERVER" \
        --create \
        --if-not-exists \
        --topic gridtelemetry-sensor-events \
        --partitions 6 \
        --replication-factor 1 \
        --config retention.ms=2592000000 \
        --config cleanup.policy=delete \
        --config compression.type=lz4 \
        --config segment.ms=3600000
    
    # Topic: gridtelemetry-audit
    echo "Creating topic: gridtelemetry-audit"
    kafka-topics --bootstrap-server "$KAFKA_BOOTSTRAP_SERVER" \
        --create \
        --if-not-exists \
        --topic gridtelemetry-audit \
        --partitions 2 \
        --replication-factor 1 \
        --config retention.ms=7776000000 \
        --config cleanup.policy=delete \
        --config compression.type=gzip \
        --config segment.ms=86400000
    
    # Topic: gridtelemetry-metrics
    echo "Creating topic: gridtelemetry-metrics"
    kafka-topics --bootstrap-server "$KAFKA_BOOTSTRAP_SERVER" \
        --create \
        --if-not-exists \
        --topic gridtelemetry-metrics \
        --partitions 3 \
        --replication-factor 1 \
        --config retention.ms=1209600000 \
        --config cleanup.policy=delete \
        --config compression.type=snappy \
        --config segment.ms=3600000
}

# Verify topics were created
verify_topics() {
    echo "Verifying created topics..."
    
    expected_topics=("gridtelemetry-logs" "gridtelemetry-sensor-events" "gridtelemetry-audit" "gridtelemetry-metrics")
    
    for topic in "${expected_topics[@]}"; do
        if kafka-topics --bootstrap-server "$KAFKA_BOOTSTRAP_SERVER" --describe --topic "$topic" &>/dev/null; then
            echo "✓ Topic '$topic' exists"
        else
            echo "✗ Topic '$topic' missing"
            return 1
        fi
    done
    
    echo "All topics verified successfully!"
}

# List all topics for debugging
list_topics() {
    echo "Current Kafka topics:"
    kafka-topics --bootstrap-server "$KAFKA_BOOTSTRAP_SERVER" --list
}

# Main execution
main() {
    wait_for_kafka
    create_topics
    verify_topics
    list_topics
    
    echo "=== Kafka Topic Setup Complete ==="
}

# Run main function
main "$@"
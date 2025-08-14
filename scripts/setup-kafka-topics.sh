#!/bin/bash
# GridTelemetry Kafka Topics Setup Script
# This script can be used by E2E tests and CI/CD pipelines to ensure Kafka topics exist
#
# Usage: ./setup-kafka-topics.sh [environment] [bootstrap-server]
# Environment: development (default), staging, production
# Bootstrap Server: localhost:9092 (default for external access)

set -euo pipefail

# Script configuration
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(dirname "$SCRIPT_DIR")"
KAFKA_INIT_DIR="$PROJECT_ROOT/docker/kafka/init"

# Parameters
ENVIRONMENT=${1:-development}
KAFKA_BOOTSTRAP_SERVER=${2:-localhost:9092}

echo "=== GridTelemetry Kafka Topics Setup ==="
echo "Environment: $ENVIRONMENT"
echo "Bootstrap Server: $KAFKA_BOOTSTRAP_SERVER"

# Check if kafka-topics command is available
if ! command -v kafka-topics >/dev/null 2>&1; then
    echo "ERROR: kafka-topics command not found"
    echo "Please ensure Kafka client tools are installed or use Docker:"
    echo "  docker run --rm --network host confluentinc/cp-kafka:7.4.0 kafka-topics --bootstrap-server $KAFKA_BOOTSTRAP_SERVER --list"
    exit 1
fi

# Export environment variables for the setup script
export KAFKA_BOOTSTRAP_SERVER
export ENVIRONMENT

# Run the topic creation script
if [[ -x "$KAFKA_INIT_DIR/01-create-topics.sh" ]]; then
    "$KAFKA_INIT_DIR/01-create-topics.sh" "$ENVIRONMENT"
else
    echo "ERROR: Topic creation script not found or not executable: $KAFKA_INIT_DIR/01-create-topics.sh"
    exit 1
fi

echo "=== Kafka Topics Setup Complete ==="

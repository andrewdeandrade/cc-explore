#!/bin/bash
# GridTelemetry Kafka Environment Setup
# This script sets up Kafka topics for different environments
#
# Usage: ./00-setup-environment.sh [environment] [bootstrap-server]
# Environment: development (default), staging, production
# Bootstrap Server: kafka:9092 (default)

set -euo pipefail

# Default values
ENVIRONMENT=${1:-development}
KAFKA_BOOTSTRAP_SERVER=${2:-kafka:9092}
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

echo "=== GridTelemetry Kafka Environment Setup ==="
echo "Environment: $ENVIRONMENT"
echo "Bootstrap Server: $KAFKA_BOOTSTRAP_SERVER"
echo "Script Directory: $SCRIPT_DIR"

# Source the topic creation script
export KAFKA_BOOTSTRAP_SERVER
export ENVIRONMENT

# Run topic creation
"$SCRIPT_DIR/01-create-topics.sh" "$ENVIRONMENT"

echo "=== Environment Setup Complete for $ENVIRONMENT ==="

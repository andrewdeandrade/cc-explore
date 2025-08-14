#!/bin/bash

# Source all credential environment files for docker-compose
# This script exports all variables from .env.* files so they're available
# for docker-compose variable interpolation

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]:-$0}")" && pwd)"
PROJECT_ROOT="$(dirname "$SCRIPT_DIR")"

# Source all .env files (except .env.example)
for env_file in "$PROJECT_ROOT"/.env.*; do
    if [[ -f "$env_file" && ! "$env_file" =~ \.env\.example$ ]]; then
        echo "Sourcing: $(basename "$env_file")"
        # Export all variables from the file
        set -a  # automatically export all variables
        source "$env_file"
        set +a  # stop auto-exporting
    fi
done

echo "All credential environment variables exported for docker-compose"

#!/bin/bash

# GridTelemetry Secret Manager Setup Script
# This script creates and manages secrets in Google Cloud Secret Manager

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Helper functions
print_status() {
    echo -e "${BLUE}[SECRETS]${NC} $1"
}

print_success() {
    echo -e "${GREEN}[SUCCESS]${NC} $1"
}

print_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

print_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

show_help() {
    echo "GridTelemetry Secret Manager Setup Script"
    echo ""
    echo "Usage: $0 [command] [options]"
    echo ""
    echo "Commands:"
    echo "  create        Create all required secrets in Secret Manager"
    echo "  update        Update existing secrets with new values"
    echo "  list          List all GridTelemetry secrets"
    echo "  get           Get a specific secret value"
    echo "  delete        Delete all GridTelemetry secrets"
    echo "  test          Test secret access"
    echo "  help          Show this help message"
    echo ""
    echo "Environment Variables:"
    echo "  GOOGLE_CLOUD_PROJECT    Google Cloud project ID (required)"
    echo "  ENVIRONMENT             Environment (production, staging, development)"
    echo ""
    echo "Examples:"
    echo "  export GOOGLE_CLOUD_PROJECT=my-project-id"
    echo "  $0 create"
    echo "  $0 get gridtelemetry-db-password"
    echo ""
}

check_prerequisites() {
    print_status "Checking prerequisites..."

    # Check if gcloud is installed
    if ! command -v gcloud &> /dev/null; then
        print_error "gcloud CLI not found. Please install Google Cloud SDK."
        exit 1
    fi

    # Check if PROJECT_ID is set
    if [ -z "$GOOGLE_CLOUD_PROJECT" ]; then
        print_error "GOOGLE_CLOUD_PROJECT environment variable is required."
        print_error "Set it with: export GOOGLE_CLOUD_PROJECT=your-project-id"
        exit 1
    fi

    # Check if user is authenticated
    if ! gcloud auth list --filter=status:ACTIVE --format="value(account)" | head -1 > /dev/null; then
        print_error "No active gcloud authentication found."
        print_error "Run: gcloud auth login"
        exit 1
    fi

    print_success "Prerequisites check passed"
}

enable_secret_manager_api() {
    print_status "Enabling Secret Manager API..."

    if gcloud services enable secretmanager.googleapis.com --project="$GOOGLE_CLOUD_PROJECT"; then
        print_success "Secret Manager API enabled"
    else
        print_error "Failed to enable Secret Manager API"
        exit 1
    fi
}

create_secrets() {
    print_status "Creating secrets in Google Secret Manager..."

    local environment="${ENVIRONMENT:-production}"
    local secrets=(
        "gridtelemetry-db-user"
        "gridtelemetry-db-password"
        "gridtelemetry-admin-password"
        "gridtelemetry-jwt-secret"
        "gridtelemetry-api-key"
    )

    enable_secret_manager_api

    for secret in "${secrets[@]}"; do
        print_status "Creating secret: $secret"

        if gcloud secrets describe "$secret" --project="$GOOGLE_CLOUD_PROJECT" &>/dev/null; then
            print_warning "Secret $secret already exists, skipping creation"
        else
            if gcloud secrets create "$secret" --project="$GOOGLE_CLOUD_PROJECT" \
                --labels="environment=$environment,service=gridtelemetry"; then
                print_success "Created secret: $secret"
            else
                print_error "Failed to create secret: $secret"
                exit 1
            fi
        fi
    done

    print_success "All secrets created successfully"
    print_status "Next steps:"
    echo "1. Set secret values with: $0 update"
    echo "2. Grant access to service accounts with appropriate IAM roles"
}

update_secrets() {
    print_status "Updating secret values..."

    # Generate secure random values or prompt for input
    local db_user="${DB_USER:-gridtelemetry_service}"
    local db_password
    local admin_password
    local jwt_secret
    local api_key

    # Generate secure passwords if not provided
    if [ -z "$DB_PASSWORD" ]; then
        db_password=$(openssl rand -base64 32)
        print_status "Generated secure database password"
    else
        db_password="$DB_PASSWORD"
    fi

    if [ -z "$ADMIN_PASSWORD" ]; then
        admin_password=$(openssl rand -base64 32)
        print_status "Generated secure admin password"
    else
        admin_password="$ADMIN_PASSWORD"
    fi

    if [ -z "$JWT_SECRET" ]; then
        jwt_secret=$(openssl rand -base64 64)
        print_status "Generated secure JWT secret"
    else
        jwt_secret="$JWT_SECRET"
    fi

    if [ -z "$API_KEY" ]; then
        api_key=$(openssl rand -base64 32)
        print_status "Generated secure API key"
    else
        api_key="$API_KEY"
    fi

    # Update secrets
    echo -n "$db_user" | gcloud secrets versions add gridtelemetry-db-user --data-file=- --project="$GOOGLE_CLOUD_PROJECT"
    echo -n "$db_password" | gcloud secrets versions add gridtelemetry-db-password --data-file=- --project="$GOOGLE_CLOUD_PROJECT"
    echo -n "$admin_password" | gcloud secrets versions add gridtelemetry-admin-password --data-file=- --project="$GOOGLE_CLOUD_PROJECT"
    echo -n "$jwt_secret" | gcloud secrets versions add gridtelemetry-jwt-secret --data-file=- --project="$GOOGLE_CLOUD_PROJECT"
    echo -n "$api_key" | gcloud secrets versions add gridtelemetry-api-key --data-file=- --project="$GOOGLE_CLOUD_PROJECT"

    print_success "All secrets updated successfully"

    print_status "Secret Summary:"
    echo "  Database User: $db_user"
    echo "  Database Password: [HIDDEN] (${#db_password} characters)"
    echo "  Admin Password: [HIDDEN] (${#admin_password} characters)"
    echo "  JWT Secret: [HIDDEN] (${#jwt_secret} characters)"
    echo "  API Key: [HIDDEN] (${#api_key} characters)"
}

list_secrets() {
    print_status "Listing GridTelemetry secrets..."

    gcloud secrets list --project="$GOOGLE_CLOUD_PROJECT" --filter="labels.service:gridtelemetry" \
        --format="table(name,createTime,labels.environment)"
}

get_secret() {
    local secret_name="$1"

    if [ -z "$secret_name" ]; then
        print_error "Secret name is required"
        echo "Usage: $0 get <secret-name>"
        exit 1
    fi

    print_status "Getting secret: $secret_name"

    if gcloud secrets versions access latest --secret="$secret_name" --project="$GOOGLE_CLOUD_PROJECT"; then
        print_success "Retrieved secret: $secret_name"
    else
        print_error "Failed to retrieve secret: $secret_name"
        exit 1
    fi
}

delete_secrets() {
    print_warning "This will delete ALL GridTelemetry secrets!"
    read -p "Are you sure you want to continue? (yes/no): " -r

    if [[ $REPLY =~ ^[Yy][Ee][Ss]$ ]]; then
        print_status "Deleting GridTelemetry secrets..."

        local secrets
        secrets=$(gcloud secrets list --project="$GOOGLE_CLOUD_PROJECT" --filter="labels.service:gridtelemetry" --format="value(name)")

        for secret in $secrets; do
            print_status "Deleting secret: $secret"
            if gcloud secrets delete "$secret" --project="$GOOGLE_CLOUD_PROJECT" --quiet; then
                print_success "Deleted secret: $secret"
            else
                print_error "Failed to delete secret: $secret"
            fi
        done

        print_success "Secret cleanup completed"
    else
        print_status "Secret deletion cancelled"
    fi
}

test_secrets() {
    print_status "Testing secret access..."

    local test_secrets=("gridtelemetry-db-user" "gridtelemetry-db-password")

    for secret in "${test_secrets[@]}"; do
        print_status "Testing access to: $secret"
        if gcloud secrets versions access latest --secret="$secret" --project="$GOOGLE_CLOUD_PROJECT" > /dev/null 2>&1; then
            print_success "✓ Can access: $secret"
        else
            print_error "✗ Cannot access: $secret"
        fi
    done
}

# Main script logic
case "${1:-help}" in
    help)
        show_help
        ;;
    create)
        check_prerequisites
        create_secrets
        ;;
    update)
        check_prerequisites
        update_secrets
        ;;
    list)
        check_prerequisites
        list_secrets
        ;;
    get)
        check_prerequisites
        get_secret "$2"
        ;;
    delete)
        check_prerequisites
        delete_secrets
        ;;
    test)
        check_prerequisites
        test_secrets
        ;;
    *)
        print_error "Unknown command: $1"
        show_help
        exit 1
        ;;
esac

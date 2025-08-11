#!/bin/bash

# Google Cloud Platform Initial Setup Script
# This script sets up the GCP project and enables required services

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
BOLD='\033[1m'
NC='\033[0m' # No Color

# Helper functions
print_status() {
    echo -e "${BLUE}[GCP-SETUP]${NC} $1"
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

# Configuration
PROJECT_ID=${GOOGLE_CLOUD_PROJECT:-""}
BILLING_ACCOUNT_ID=${GOOGLE_CLOUD_BILLING_ACCOUNT:-""}
REGION=${GKE_REGION:-"us-central1"}

# Function to show help
show_help() {
    echo "Google Cloud Platform Setup Script for GridTelemetry"
    echo ""
    echo "Usage: $0 [options]"
    echo ""
    echo "Environment Variables:"
    echo "  GOOGLE_CLOUD_PROJECT         Google Cloud project ID (required)"
    echo "  GOOGLE_CLOUD_BILLING_ACCOUNT Billing account ID (optional)"
    echo "  GKE_REGION                   GKE region (default: us-central1)"
    echo ""
    echo "This script will:"
    echo "  1. Create or configure the Google Cloud project"
    echo "  2. Enable required APIs"
    echo "  3. Set up IAM roles and service accounts"
    echo "  4. Configure default settings"
    echo ""
    echo "Prerequisites:"
    echo "  - gcloud CLI installed and authenticated"
    echo "  - Billing account (if creating new project)"
    echo ""
}

# Function to check prerequisites
check_prerequisites() {
    print_status "Checking prerequisites..."
    
    # Check if gcloud is installed
    if ! command -v gcloud &> /dev/null; then
        print_error "gcloud CLI not found. Please install Google Cloud SDK."
        exit 1
    fi
    
    # Check if user is authenticated
    if ! gcloud auth list --filter=status:ACTIVE --format="value(account)" | grep -q .; then
        print_error "No active gcloud authentication found."
        print_error "Please run: gcloud auth login"
        exit 1
    fi
    
    # Check if PROJECT_ID is set
    if [ -z "$PROJECT_ID" ]; then
        print_error "GOOGLE_CLOUD_PROJECT environment variable is required."
        print_error "Set it with: export GOOGLE_CLOUD_PROJECT=your-project-id"
        exit 1
    fi
    
    print_success "Prerequisites check passed"
}

# Function to setup project
setup_project() {
    print_status "Setting up Google Cloud project: $PROJECT_ID"
    
    # Check if project exists
    if gcloud projects describe "$PROJECT_ID" &>/dev/null; then
        print_success "Project $PROJECT_ID already exists"
    else
        print_status "Creating new project: $PROJECT_ID"
        
        if [ -z "$BILLING_ACCOUNT_ID" ]; then
            print_warning "No billing account specified. You'll need to link one manually."
            gcloud projects create "$PROJECT_ID"
        else
            gcloud projects create "$PROJECT_ID"
            gcloud billing projects link "$PROJECT_ID" --billing-account="$BILLING_ACCOUNT_ID"
        fi
        
        print_success "Project $PROJECT_ID created"
    fi
    
    # Set default project
    gcloud config set project "$PROJECT_ID"
    print_success "Default project set to $PROJECT_ID"
}

# Function to enable required APIs
enable_apis() {
    print_status "Enabling required Google Cloud APIs..."
    
    local apis=(
        "container.googleapis.com"
        "cloudbuild.googleapis.com"
        "containerregistry.googleapis.com"
        "monitoring.googleapis.com"
        "logging.googleapis.com"
        "cloudtrace.googleapis.com"
        "compute.googleapis.com"
        "iam.googleapis.com"
        "cloudresourcemanager.googleapis.com"
        "serviceusage.googleapis.com"
        "stackdriver.googleapis.com"
    )
    
    for api in "${apis[@]}"; do
        print_status "Enabling $api..."
        gcloud services enable "$api"
    done
    
    print_success "All required APIs enabled"
}

# Function to setup IAM
setup_iam() {
    print_status "Setting up IAM roles and service accounts..."
    
    # Create service account for GridTelemetry
    local service_account="gridtelemetry-service"
    local service_account_email="${service_account}@${PROJECT_ID}.iam.gserviceaccount.com"
    
    if ! gcloud iam service-accounts describe "$service_account_email" &>/dev/null; then
        print_status "Creating service account: $service_account"
        gcloud iam service-accounts create "$service_account" \
            --display-name="GridTelemetry Service Account" \
            --description="Service account for GridTelemetry application"
        
        # Grant necessary roles to the service account
        local roles=(
            "roles/monitoring.metricWriter"
            "roles/logging.logWriter"
            "roles/cloudtrace.agent"
            "roles/cloudsql.client"
        )
        
        for role in "${roles[@]}"; do
            print_status "Granting role $role to service account..."
            gcloud projects add-iam-policy-binding "$PROJECT_ID" \
                --member="serviceAccount:$service_account_email" \
                --role="$role"
        done
        
        print_success "Service account created and configured"
    else
        print_success "Service account already exists"
    fi
    
    # Create service account for GKE nodes
    local gke_service_account="gke-nodes"
    local gke_service_account_email="${gke_service_account}@${PROJECT_ID}.iam.gserviceaccount.com"
    
    if ! gcloud iam service-accounts describe "$gke_service_account_email" &>/dev/null; then
        print_status "Creating GKE service account: $gke_service_account"
        gcloud iam service-accounts create "$gke_service_account" \
            --display-name="GKE Nodes Service Account" \
            --description="Service account for GKE cluster nodes"
        
        # Grant necessary roles for GKE nodes
        local gke_roles=(
            "roles/logging.logWriter"
            "roles/monitoring.metricWriter"
            "roles/monitoring.viewer"
            "roles/stackdriver.resourceMetadata.writer"
        )
        
        for role in "${gke_roles[@]}"; do
            print_status "Granting role $role to GKE service account..."
            gcloud projects add-iam-policy-binding "$PROJECT_ID" \
                --member="serviceAccount:$gke_service_account_email" \
                --role="$role"
        done
        
        print_success "GKE service account created and configured"
    else
        print_success "GKE service account already exists"
    fi
}

# Function to configure default settings
configure_defaults() {
    print_status "Configuring default settings..."
    
    # Set default region and zone
    gcloud config set compute/region "$REGION"
    gcloud config set compute/zone "${REGION}-c"
    
    # Set default cluster for kubectl (will be created later)
    gcloud config set container/cluster "gridtelemetry-cluster"
    
    print_success "Default settings configured"
}

# Function to create initial resources
create_initial_resources() {
    print_status "Creating initial resources..."
    
    # Create a VPC network for better security (optional)
    local network_name="gridtelemetry-network"
    if ! gcloud compute networks describe "$network_name" &>/dev/null; then
        print_status "Creating VPC network: $network_name"
        gcloud compute networks create "$network_name" --subnet-mode=auto
        
        # Create firewall rules
        gcloud compute firewall-rules create "${network_name}-allow-internal" \
            --network="$network_name" \
            --allow=tcp,udp,icmp \
            --source-ranges=10.0.0.0/8
        
        print_success "VPC network created"
    else
        print_success "VPC network already exists"
    fi
    
    # Reserve static IP for ingress
    if ! gcloud compute addresses describe gridtelemetry-ip --global &>/dev/null; then
        print_status "Creating static IP for ingress..."
        gcloud compute addresses create gridtelemetry-ip --global
        local static_ip=$(gcloud compute addresses describe gridtelemetry-ip --global --format="value(address)")
        print_success "Static IP created: $static_ip"
    else
        print_success "Static IP already exists"
    fi
}

# Function to show setup summary
show_summary() {
    print_success "Google Cloud Platform setup completed!"
    echo ""
    print_status "Setup Summary:"
    echo "  Project ID: $PROJECT_ID"
    echo "  Region: $REGION"
    echo "  Zone: ${REGION}-c"
    echo ""
    
    # Show static IP
    if gcloud compute addresses describe gridtelemetry-ip --global &>/dev/null; then
        local static_ip=$(gcloud compute addresses describe gridtelemetry-ip --global --format="value(address)")
        echo "  Static IP: $static_ip"
    fi
    
    # Show service accounts
    echo ""
    print_status "Service Accounts Created:"
    gcloud iam service-accounts list --filter="email~gridtelemetry"
    
    echo ""
    print_status "Next Steps:"
    echo "  1. Run the deployment script to create the GKE cluster:"
    echo "     ./scripts/deploy.sh setup"
    echo ""
    echo "  2. Build and deploy the application:"
    echo "     ./scripts/deploy.sh deploy"
    echo ""
    echo "  3. Configure DNS to point to the static IP:"
    local static_ip=$(gcloud compute addresses describe gridtelemetry-ip --global --format="value(address)" 2>/dev/null || echo "NOT_CREATED")
    echo "     api.gridtelemetry.com  -> $static_ip"
    echo "     grpc.gridtelemetry.com -> $static_ip"
}

# Main execution
main() {
    if [[ "${1:-}" == "help" || "${1:-}" == "--help" || "${1:-}" == "-h" ]]; then
        show_help
        exit 0
    fi
    
    print_status "Starting Google Cloud Platform setup for GridTelemetry..."
    
    check_prerequisites
    setup_project
    enable_apis
    setup_iam
    configure_defaults
    create_initial_resources
    show_summary
    
    print_success "GCP setup completed successfully!"
}

# Run main function
main "$@"
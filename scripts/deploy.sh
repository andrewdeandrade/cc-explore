#!/bin/bash

# GridTelemetry Google Cloud Deployment Script
# This script handles complete deployment to Google Kubernetes Engine (GKE)

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
BOLD='\033[1m'
NC='\033[0m' # No Color

# Configuration - these should be set via environment variables
PROJECT_ID=${GOOGLE_CLOUD_PROJECT:-""}
CLUSTER_NAME=${GKE_CLUSTER_NAME:-"gridtelemetry-cluster"}
REGION=${GKE_REGION:-"us-central1"}
ZONE=${GKE_ZONE:-"us-central1-c"}
IMAGE_TAG=${IMAGE_TAG:-"latest"}
ENVIRONMENT=${ENVIRONMENT:-"production"}

# Helper functions
print_status() {
    echo -e "${BLUE}[DEPLOY]${NC} $1"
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

# Function to show help
show_help() {
    echo "GridTelemetry Google Cloud Deployment Script"
    echo ""
    echo "Usage: $0 [command] [options]"
    echo ""
    echo "Commands:"
    echo "  setup         Setup GKE cluster and enable required APIs"
    echo "  build         Build and push Docker image to GCR"
    echo "  deploy        Deploy to Kubernetes cluster"
    echo "  update        Update existing deployment"
    echo "  rollback      Rollback to previous deployment"
    echo "  status        Check deployment status"
    echo "  logs          Show application logs"
    echo "  cleanup       Delete cluster and resources"
    echo "  help          Show this help message"
    echo ""
    echo "Environment Variables:"
    echo "  GOOGLE_CLOUD_PROJECT    Google Cloud project ID (required)"
    echo "  GKE_CLUSTER_NAME        GKE cluster name (default: gridtelemetry-cluster)"
    echo "  GKE_REGION              GKE region (default: us-central1)"
    echo "  GKE_ZONE                GKE zone (default: us-central1-c)"
    echo "  IMAGE_TAG               Docker image tag (default: latest)"
    echo "  ENVIRONMENT             Deployment environment (default: production)"
    echo ""
    echo "Examples:"
    echo "  export GOOGLE_CLOUD_PROJECT=my-project-id"
    echo "  $0 setup"
    echo "  $0 build"
    echo "  $0 deploy"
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
    
    # Check if kubectl is installed
    if ! command -v kubectl &> /dev/null; then
        print_error "kubectl not found. Please install kubectl."
        exit 1
    fi
    
    # Check if docker is installed
    if ! command -v docker &> /dev/null; then
        print_error "Docker not found. Please install Docker."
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

# Function to setup GKE cluster
setup_cluster() {
    print_status "Setting up GKE cluster..."
    
    # Set the project
    gcloud config set project "$PROJECT_ID"
    
    # Enable required APIs
    print_status "Enabling required Google Cloud APIs..."
    gcloud services enable container.googleapis.com
    gcloud services enable cloudbuild.googleapis.com
    gcloud services enable containerregistry.googleapis.com
    gcloud services enable monitoring.googleapis.com
    gcloud services enable logging.googleapis.com
    gcloud services enable cloudtrace.googleapis.com
    
    # Create GKE cluster
    print_status "Creating GKE cluster: $CLUSTER_NAME"
    if ! gcloud container clusters describe "$CLUSTER_NAME" --zone="$ZONE" &>/dev/null; then
        gcloud container clusters create "$CLUSTER_NAME" \
            --zone="$ZONE" \
            --num-nodes=3 \
            --node-locations="$ZONE" \
            --machine-type=e2-standard-4 \
            --disk-type=pd-ssd \
            --disk-size=50GB \
            --enable-autorepair \
            --enable-autoupgrade \
            --enable-autoscaling \
            --min-nodes=1 \
            --max-nodes=10 \
            --enable-network-policy \
            --enable-ip-alias \
            --network=default \
            --subnetwork=default \
            --cluster-version=latest \
            --enable-stackdriver-kubernetes \
            --enable-pod-security-policy \
            --enable-shielded-nodes \
            --shielded-secure-boot \
            --shielded-integrity-monitoring
        
        print_success "GKE cluster created successfully"
    else
        print_success "GKE cluster already exists"
    fi
    
    # Get cluster credentials
    print_status "Getting cluster credentials..."
    gcloud container clusters get-credentials "$CLUSTER_NAME" --zone="$ZONE"
    
    # Create static IP for ingress
    print_status "Creating static IP address..."
    if ! gcloud compute addresses describe gridtelemetry-ip --global &>/dev/null; then
        gcloud compute addresses create gridtelemetry-ip --global
        print_success "Static IP created"
    else
        print_success "Static IP already exists"
    fi
    
    # Show static IP
    STATIC_IP=$(gcloud compute addresses describe gridtelemetry-ip --global --format="value(address)")
    print_success "Static IP address: $STATIC_IP"
    
    print_success "Cluster setup completed"
}

# Function to build and push Docker image
build_and_push() {
    print_status "Building and pushing Docker image..."
    
    cd "$PROJECT_ROOT"
    
    # Configure Docker to use gcloud as a credential helper
    gcloud auth configure-docker
    
    # Build the Docker image using Bazel
    print_status "Building Docker image with Bazel..."
    bazel build //cmd/gridtelemetry-service:gridtelemetry-service-image
    
    # Tag the image for GCR
    IMAGE_NAME="gcr.io/$PROJECT_ID/gridtelemetry:$IMAGE_TAG"
    docker tag bazel/cmd/gridtelemetry-service:gridtelemetry-service-image "$IMAGE_NAME"
    
    # Push to Google Container Registry
    print_status "Pushing image to GCR..."
    docker push "$IMAGE_NAME"
    
    print_success "Docker image built and pushed: $IMAGE_NAME"
}

# Function to deploy to Kubernetes
deploy_to_k8s() {
    print_status "Deploying to Kubernetes..."
    
    cd "$PROJECT_ROOT/k8s"
    
    # Update kustomization with correct project ID and image tag
    print_status "Updating Kustomization configuration..."
    sed -i.bak "s/PROJECT_ID/$PROJECT_ID/g" kustomization.yaml
    sed -i.bak "s/latest/$IMAGE_TAG/g" kustomization.yaml
    
    # Apply Kubernetes manifests using Kustomize
    print_status "Applying Kubernetes manifests..."
    kubectl apply -k .
    
    # Wait for deployments to be ready
    print_status "Waiting for deployments to be ready..."
    kubectl -n gridtelemetry rollout status deployment/postgres-deployment --timeout=300s
    kubectl -n gridtelemetry rollout status deployment/redis-deployment --timeout=300s
    kubectl -n gridtelemetry rollout status deployment/gridtelemetry-deployment --timeout=300s
    kubectl -n gridtelemetry rollout status deployment/prometheus-deployment --timeout=300s
    kubectl -n gridtelemetry rollout status deployment/grafana-deployment --timeout=300s
    
    print_success "Deployment completed successfully"
    
    # Show deployment status
    print_status "Deployment status:"
    kubectl -n gridtelemetry get pods
    kubectl -n gridtelemetry get services
    kubectl -n gridtelemetry get ingress
}

# Function to update existing deployment
update_deployment() {
    print_status "Updating deployment..."
    
    cd "$PROJECT_ROOT/k8s"
    
    # Update kustomization with correct project ID and image tag
    sed -i.bak "s/PROJECT_ID/$PROJECT_ID/g" kustomization.yaml
    sed -i.bak "s/latest/$IMAGE_TAG/g" kustomization.yaml
    
    # Apply updated manifests
    kubectl apply -k .
    
    # Restart deployments to pick up new images
    kubectl -n gridtelemetry rollout restart deployment/gridtelemetry-deployment
    
    # Wait for rollout to complete
    kubectl -n gridtelemetry rollout status deployment/gridtelemetry-deployment --timeout=300s
    
    print_success "Deployment updated successfully"
}

# Function to rollback deployment
rollback_deployment() {
    print_status "Rolling back deployment..."
    
    kubectl -n gridtelemetry rollout undo deployment/gridtelemetry-deployment
    kubectl -n gridtelemetry rollout status deployment/gridtelemetry-deployment --timeout=300s
    
    print_success "Deployment rolled back successfully"
}

# Function to check deployment status
check_status() {
    print_status "Checking deployment status..."
    
    echo ""
    print_status "Pods:"
    kubectl -n gridtelemetry get pods
    
    echo ""
    print_status "Services:"
    kubectl -n gridtelemetry get services
    
    echo ""
    print_status "Ingress:"
    kubectl -n gridtelemetry get ingress
    
    echo ""
    print_status "HPA:"
    kubectl -n gridtelemetry get hpa
    
    echo ""
    print_status "PDB:"
    kubectl -n gridtelemetry get pdb
}

# Function to show application logs
show_logs() {
    print_status "Showing application logs..."
    
    # Get the first gridtelemetry pod
    POD_NAME=$(kubectl -n gridtelemetry get pods -l app.kubernetes.io/name=gridtelemetry -o jsonpath='{.items[0].metadata.name}')
    
    if [ -n "$POD_NAME" ]; then
        print_status "Showing logs for pod: $POD_NAME"
        kubectl -n gridtelemetry logs "$POD_NAME" -c gridtelemetry --follow
    else
        print_error "No gridtelemetry pods found"
        exit 1
    fi
}

# Function to cleanup resources
cleanup_resources() {
    print_warning "This will delete the entire cluster and all resources!"
    read -p "Are you sure you want to continue? (yes/no): " -r
    
    if [[ $REPLY =~ ^[Yy][Ee][Ss]$ ]]; then
        print_status "Cleaning up resources..."
        
        # Delete Kubernetes namespace (this will delete all resources in the namespace)
        kubectl delete namespace gridtelemetry --ignore-not-found=true
        
        # Delete the GKE cluster
        gcloud container clusters delete "$CLUSTER_NAME" --zone="$ZONE" --quiet
        
        # Delete static IP
        gcloud compute addresses delete gridtelemetry-ip --global --quiet
        
        # Delete Docker images from GCR
        gcloud container images delete "gcr.io/$PROJECT_ID/gridtelemetry:$IMAGE_TAG" --force-delete-tags --quiet || true
        
        print_success "Cleanup completed"
    else
        print_status "Cleanup cancelled"
    fi
}

# Function to run health checks
health_check() {
    print_status "Running health checks..."
    
    # Check if pods are running
    if ! kubectl -n gridtelemetry get pods | grep -q "Running"; then
        print_error "Some pods are not running"
        kubectl -n gridtelemetry get pods
        exit 1
    fi
    
    # Check if services are accessible
    print_status "Checking service health..."
    kubectl -n gridtelemetry exec deployment/gridtelemetry-deployment -- curl -f http://localhost:8000/health || {
        print_error "Health check failed"
        exit 1
    }
    
    print_success "Health checks passed"
}

# Main script logic
case "${1:-help}" in
    help)
        show_help
        ;;
    setup)
        check_prerequisites
        setup_cluster
        ;;
    build)
        check_prerequisites
        build_and_push
        ;;
    deploy)
        check_prerequisites
        build_and_push
        deploy_to_k8s
        health_check
        ;;
    update)
        check_prerequisites
        build_and_push
        update_deployment
        health_check
        ;;
    rollback)
        check_prerequisites
        rollback_deployment
        ;;
    status)
        check_status
        ;;
    logs)
        show_logs
        ;;
    cleanup)
        cleanup_resources
        ;;
    health)
        health_check
        ;;
    *)
        print_error "Unknown command: $1"
        show_help
        exit 1
        ;;
esac
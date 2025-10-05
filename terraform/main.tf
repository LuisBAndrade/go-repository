terraform {
  required_providers {
    google = {
      source  = "hashicorp/google"
      version = "~> 5.0"
    }
  }
  required_version = ">= 1.0"
}

provider "google" {
  project = var.project_id
  region  = var.region
}

# VPC Network
resource "google_compute_network" "vpc" {
  name                    = "${var.project_name}-vpc"
  auto_create_subnetworks = false
}

# Subnet
resource "google_compute_subnetwork" "subnet" {
  name          = "${var.project_name}-subnet"
  ip_cidr_range = "10.0.0.0/24"
  region        = var.region
  network       = google_compute_network.vpc.id

  secondary_ip_range {
    range_name    = "services-range"
    ip_cidr_range = "10.1.0.0/24"
  }

  secondary_ip_range {
    range_name    = "pod-ranges"
    ip_cidr_range = "10.2.0.0/16"
  }
}

# GKE Cluster
resource "google_container_cluster" "primary" {
  name     = "${var.project_name}-gke"
  location = "us-central1-c"

  remove_default_node_pool = true
  initial_node_count       = 1

  network    = google_compute_network.vpc.name
  subnetwork = google_compute_subnetwork.subnet.name

  ip_allocation_policy {
    cluster_secondary_range_name  = "pod-ranges"
    services_secondary_range_name = "services-range"
  }
}

# Node Pool
resource "google_container_node_pool" "primary_nodes" {
  name       = "${var.project_name}-node-pool"
  location   = "us-central1-c"
  cluster    = google_container_cluster.primary.name
  node_count = 2

  node_config {
    preemptible  = true
    machine_type = "e2-medium"
    disk_size_gb = 30
    disk_type = "pd-standard"

    oauth_scopes = [
      "https://www.googleapis.com/auth/cloud-platform"
    ]

    labels = {
      env = var.environment
    }

    tags = ["gke-node", "${var.project_name}-gke"]
  }

  autoscaling {
    min_node_count = 1
    max_node_count = 3
  }
}

resource "google_artifact_registry_repository" "web_crawler" {
    location = var.region
    repository_id = "web-crawler"
    description = "Docker repository for web crawler application"
    format = "Docker"

    cleanup_policies {
        id = "delete-old-images"
        action = "DELETE"
        condition {
            tag_state = "UNTAGGED"
            older_than = "2592000s"
        }
    }
}
resource "google_artifact_registry_repository_iam_member" "cicd_writer" {
    location = google_artifact_registry_repository.web_crawler.location
    repository = google_artifact_registry_repository.web_crawler.name
    role = "roles/artifactregistry.writer"
    member = "serviceAccount:crawler-cicd@go-web-crawler-24.iam.gserviceaccount.com"
}
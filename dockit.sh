#!/usr/bin/env bash
set -euo pipefail

echo "=== Building social-network images ==="

echo "Building backend..."
docker build -t social-network-backend:latest -f backend/Dockerfile .

echo "Building frontend..."
docker build -t social-network-frontend:latest -f frontend/Dockerfile frontend/

echo ""
echo "=== Build complete ==="
echo ""
echo "To run: docker compose up -d"
echo "Or manually:"
echo "  docker run -d -p 8080:8080 --name sn-backend social-network-backend:latest"
echo "  docker run -d -p 3000:3000 --name sn-frontend social-network-frontend:latest"

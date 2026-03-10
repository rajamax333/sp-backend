#!/bin/bash

# SP Shop Backend - Docker Setup Script
# This script helps you set up Docker for local development

set -e

echo "🐳 SP Shop Backend - Docker Setup"
echo "=================================="
echo ""

# Check if Docker is installed
if ! command -v docker &> /dev/null; then
    echo "❌ Docker is not installed!"
    echo "Please install Docker Desktop from: https://www.docker.com/products/docker-desktop"
    exit 1
fi

echo "✅ Docker is installed"

# Check if Docker is running
if ! docker info &> /dev/null; then
    echo "❌ Docker is not running!"
    echo "Please start Docker Desktop and try again"
    exit 1
fi

echo "✅ Docker is running"
echo ""

# Check if .env exists
if [ -f .env ]; then
    echo "⚠️  .env file already exists"
    read -p "Do you want to overwrite it? (y/N): " -n 1 -r
    echo
    if [[ ! $REPLY =~ ^[Yy]$ ]]; then
        echo "Keeping existing .env file"
    else
        cp .env.docker .env
        echo "✅ Created new .env file from template"
    fi
else
    cp .env.docker .env
    echo "✅ Created .env file from template"
fi

echo ""
echo "📝 Please update the following in your .env file:"
echo "   - JWT_SECRET (change to a strong random value)"
echo "   - DB_PASSWORD (change to a strong password)"
echo "   - ALLOWED_ORIGINS (add your frontend URL)"
echo ""

read -p "Press Enter to continue after updating .env file..."

echo ""
echo "🚀 Starting Docker containers..."
echo ""

# Build and start containers
docker-compose up -d

echo ""
echo "⏳ Waiting for services to be ready..."
sleep 5

# Check if backend is healthy
echo ""
echo "🔍 Checking backend health..."
if curl -f http://localhost:8080/health &> /dev/null; then
    echo "✅ Backend is healthy!"
else
    echo "⚠️  Backend health check failed. Checking logs..."
    docker-compose logs backend
    exit 1
fi

echo ""
echo "🎉 Setup complete!"
echo ""
echo "Your backend is running at: http://localhost:8080"
echo "Health check: http://localhost:8080/health"
echo ""
echo "Useful commands:"
echo "  docker-compose logs -f backend  # View logs"
echo "  docker-compose down             # Stop services"
echo "  docker-compose up -d            # Start services"
echo ""
echo "📚 See QUICK_START_DOCKER.md for more information"
echo ""


#!/bin/bash

# DevDumbieWall Build Script
# Automates the build process for the application

set -e

echo "======================================"
echo "DevDumbieWall Build Script"
echo "======================================"
echo ""

# Check if Wails is installed
if ! command -v wails &> /dev/null; then
    echo "Error: Wails is not installed!"
    echo "Install it with: go install github.com/wailsapp/wails/v2/cmd/wails@latest"
    exit 1
fi

# Check if Node.js is installed
if ! command -v npm &> /dev/null; then
    echo "Error: npm is not installed!"
    echo "Please install Node.js from https://nodejs.org/"
    exit 1
fi

echo "Step 1: Installing Go dependencies..."
go mod download
echo "✓ Go dependencies installed"
echo ""

echo "Step 2: Installing frontend dependencies..."
cd frontend
npm install
cd ..
echo "✓ Frontend dependencies installed"
echo ""

echo "Step 3: Running Wails doctor..."
wails doctor
echo ""

echo "======================================"
echo "Setup Complete!"
echo "======================================"
echo ""
echo "To run in development mode:"
echo "  wails dev"
echo ""
echo "To build for production:"
echo "  wails build"
echo ""

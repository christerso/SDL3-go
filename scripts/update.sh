#!/bin/bash
# SDL3 API Update Script for Linux/macOS
# Automatically updates SDL3 Go bindings from the latest SDL3 documentation

set -e  # Exit on any error

echo "SDL3 Go Bindings Update Tool"
echo "============================="
echo

# Check if Go is installed
if ! command -v go &> /dev/null; then
    echo "Error: Go is not installed or not in PATH"
    echo "Please install Go 1.22 or later and try again"
    exit 1
fi

echo "Go version:"
go version
echo

# Change to scripts directory
cd "$(dirname "$0")"

echo "Updating SDL3 API data from wiki..."
if ! go run update-api.go update; then
    echo "Error: Failed to update API data"
    exit 1
fi

echo
echo "Generating Go bindings..."
if ! go run update-api.go generate; then
    echo "Error: Failed to generate bindings"
    exit 1
fi

echo
echo "============================="
echo "SDL3 API update completed successfully!"
echo
echo "Updated files are in the parent directory."
echo "Remember to test the updated bindings before committing."
echo
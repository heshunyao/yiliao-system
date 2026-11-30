#!/bin/bash
cd "$(dirname "$0")/.."
echo "Starting User Service..."
go run cmd/main.go

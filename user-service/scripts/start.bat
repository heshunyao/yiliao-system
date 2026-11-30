@echo off
cd /d %~dp0
echo Starting User Service...
go run cmd/main.go

@echo off
REM SDL3 API Update Script for Windows
REM Automatically updates SDL3 Go bindings from the latest SDL3 documentation

echo SDL3 Go Bindings Update Tool
echo =============================
echo.

REM Check if Go is installed
go version >nul 2>&1
if errorlevel 1 (
    echo Error: Go is not installed or not in PATH
    echo Please install Go 1.22 or later and try again
    pause
    exit /b 1
)

echo Go version:
go version
echo.

REM Change to scripts directory
cd /d "%~dp0"

echo Updating SDL3 API data from wiki...
go run update-api.go update
if errorlevel 1 (
    echo Error: Failed to update API data
    pause
    exit /b 1
)

echo.
echo Generating Go bindings...
go run update-api.go generate
if errorlevel 1 (
    echo Error: Failed to generate bindings
    pause
    exit /b 1
)

echo.
echo =============================
echo SDL3 API update completed successfully!
echo.
echo Updated files are in the parent directory.
echo Remember to test the updated bindings before committing.
echo.
pause
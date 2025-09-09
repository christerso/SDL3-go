# SDL3 API Update Scripts

This directory contains tools to automatically update the SDL3 Go bindings to stay current with the latest SDL3 API.

## Files

- `update-api.go` - Main API update script that parses SDL3 documentation and generates Go bindings
- `update.bat` - Windows batch script for easy API updates  
- `update.sh` - Linux/macOS shell script for easy API updates

## Usage

### Interactive Mode
```bash
cd scripts
go run update-api.go
```

### Command Line Mode
```bash
# Update API data from SDL3 wiki
go run update-api.go update

# Generate Go bindings (when implemented)
go run update-api.go generate

# Clear cache
go run update-api.go clean

# Show help
go run update-api.go --help
```

### Quick Scripts
```bash
# Windows
./update.bat

# Linux/macOS
./update.sh
```

## How It Works

1. **Fetches** the latest SDL3 API documentation from the SDL wiki
2. **Parses** function signatures, categories, and descriptions
3. **Caches** the data locally to avoid unnecessary network requests
4. **Generates** up-to-date Go bindings with proper types and error handling
5. **Maintains** backward compatibility where possible

## Cache Directory

The script creates a `cache/` directory to store:
- Downloaded HTML pages from SDL3 wiki
- Parsed API data in JSON format
- Metadata about the last update

Cache is automatically refreshed every 24 hours or can be manually cleared.

## Output

Updated bindings are generated in the parent directory:
- Core functions in main SDL files
- Category-specific functions in separate files
- Proper Go types and error handling
- Documentation comments from SDL3 wiki

## Automation

To set up automatic updates:

### GitHub Actions (recommended)
Add to `.github/workflows/update-api.yml`:
```yaml
name: Update SDL3 API
on:
  schedule:
    - cron: '0 6 * * 1'  # Weekly on Monday at 6 AM
  workflow_dispatch:

jobs:
  update:
    runs-on: ubuntu-latest
    steps:
    - uses: actions/checkout@v4
    - uses: actions/setup-go@v4
      with:
        go-version: '1.22'
    - run: cd scripts && go run update-api.go update
    - run: cd scripts && go run update-api.go generate
    - name: Create Pull Request
      uses: peter-evans/create-pull-request@v5
      with:
        title: 'Auto-update SDL3 API bindings'
        body: 'Automatically generated SDL3 API update'
        branch: 'auto-update-api'
```

### Cron Job (Linux/macOS)
```bash
# Edit crontab
crontab -e

# Add weekly update (Mondays at 6 AM)
0 6 * * 1 cd /path/to/SDL3-go/scripts && go run update-api.go update && go run update-api.go generate
```

### Task Scheduler (Windows)
Create a scheduled task that runs:
```cmd
C:\path\to\SDL3-go\scripts\update.bat
```

## Requirements

- Go 1.22 or later
- Internet connection for fetching SDL3 wiki pages
- SDL3 development libraries (for testing generated bindings)

## Contributing

To improve the API update system:

1. **Parser improvements** - Better extraction of function signatures and documentation
2. **Code generation** - More sophisticated Go code generation with proper types
3. **Testing** - Automated testing of generated bindings
4. **Documentation** - Better extraction and formatting of SDL3 documentation

## Troubleshooting

### Network Issues
- Script caches downloaded pages for 24 hours
- Check internet connection and SDL wiki availability
- Clear cache if pages seem outdated: `go run update-api.go clean`

### Parsing Issues  
- SDL3 wiki format may change - update regex patterns in `update-api.go`
- Check cache files manually in `cache/` directory
- Report parsing issues with specific examples

### Generation Issues
- Verify Go syntax in generated files
- Check for breaking API changes in SDL3
- Test with actual SDL3 library installation
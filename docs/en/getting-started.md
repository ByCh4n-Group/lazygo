# Getting Started

## Requirements

- Go 1.21+
- Make (optional)

## Installation

```bash
# Clone the repository
git clone https://github.com/user/lazy_go.git
cd lazy_go

# Download dependencies
go mod download

# Build
make build
# or
go build -o bin/lazy_go ./cmd/lazy_go
```

## Usage

```bash
# Show help
./bin/lazy_go --help

# Show version
./bin/lazy_go --version

# Change language
./bin/lazy_go --lang=tr

# Verbose mode
./bin/lazy_go --verbose
```

## Make Commands

```bash
make build          # Build the application
make run            # Build and run
make test           # Run tests
make test-coverage  # Generate coverage report
make lint           # Run linter
make fmt            # Format code
make clean          # Clean build files
make cross-build    # Build for all platforms
make help           # Show all commands
```

## Quick Customization

1. Change module name in `go.mod`
2. Update import paths in all Go files
3. Modify `internal/app/app.go` for your logic
4. Add translations in `assets/locales/`

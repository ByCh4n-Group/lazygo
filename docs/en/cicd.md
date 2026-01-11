# CI/CD Pipeline

## Overview

This template includes two GitHub Actions workflows:

1. **CI** (`ci.yml`) - Runs on every push and PR
2. **Release** (`release.yml`) - Runs when a release is created

## CI Pipeline

Triggered on:
- Push to `main`/`master`
- Pull requests to `main`/`master`

### Jobs

| Job | Description |
|-----|-------------|
| `test` | Runs unit tests with race detection and coverage |
| `lint` | Runs golangci-lint for code quality |
| `build` | Builds the binary to verify compilation |

## Release Pipeline

Triggered when a GitHub release is created.

### What It Does

1. Builds binaries for all platforms:
   - Linux (amd64, arm64)
   - macOS (amd64, arm64)
   - Windows (amd64)

2. Creates archives:
   - `.tar.gz` for Linux/macOS
   - `.zip` for Windows

3. Uploads to GitHub Releases

4. Generates SHA256 checksums

### Creating a Release

```bash
# Create and push a tag
git tag v1.0.0
git push origin v1.0.0

# Go to GitHub → Releases → Create new release
# Select the tag, add release notes, publish
# Actions will automatically build and upload binaries
```

### Binary Naming

Format: `lazy_go-{version}-{os}-{arch}{ext}`

Examples:
- `lazy_go-v1.0.0-linux-amd64.tar.gz`
- `lazy_go-v1.0.0-darwin-arm64.tar.gz`
- `lazy_go-v1.0.0-windows-amd64.zip`

## Version Injection

Version info is injected at build time via `-ldflags`:

```bash
go build -ldflags "-X main.Version=v1.0.0 -X main.BuildDate=2024-01-01 -X main.GitCommit=abc123"
```

This is handled automatically by the Makefile and release workflow.

## Local Cross-Compilation

```bash
# Build for all platforms locally
make cross-build

# Binaries will be in dist/
ls dist/
```

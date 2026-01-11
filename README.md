# Lazy Go Template

A minimal Go CLI template with internationalization, embedded assets, and CI/CD workflows.

Features

- Internationalization (i18n) using embedded JSON files.
- Embedded assets with Go's embed package.
- Clear project layout (cmd/, pkg/, internal/, assets/).
- CI and release automation via GitHub Actions.
- Common CLI flags: `--help`, `--version`, `--lang`, `--verbose`.

Quick Start

Requirements: Go 1.21+.

Clone, build, and run:

```bash
git clone https://github.com/user/lazy_go.git
cd lazy_go

# Install dependencies
go mod download

# Build
make build
# or
go build -o bin/lazy_go ./cmd/lazy_go

# Run
./bin/lazy_go --help
```

Basic Usage

- Show help: `./bin/lazy_go --help`
- Show version: `./bin/lazy_go --version`
- Set language: `./bin/lazy_go --lang=tr`
- Verbose output: `./bin/lazy_go --verbose`

Development

Common Make targets:
- `make build` - build the binary
- `make run` - build and run
- `make test` - run tests
- `make lint` - run linter
- `make cross-build` - build for multiple platforms

Internationalization

Translation files live in `assets/locales/` as JSON files. English text is used as the message key. To add a new language, add `assets/locales/xx.json` and rebuild.

CI / Release

- CI: tests, linting, and build run on push and pull requests.
- Release: building and uploading binaries to GitHub Releases on new releases.

Supported platforms

- Linux (amd64, arm64)
- macOS (amd64, arm64)
- Windows (amd64)

# MIT License

This project is licensed under the MIT License. See `[LICENSE](LICENSE)` for details.

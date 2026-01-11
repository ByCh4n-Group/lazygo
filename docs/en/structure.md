# Project Structure

```
lazy_go/
├── cmd/
│   └── lazy_go/
│       └── main.go           # Application entrypoint
├── internal/
│   └── app/
│       └── app.go            # Main application logic
├── pkg/
│   ├── flags/
│   │   └── flags.go          # CLI flag management
│   └── i18n/
│       └── i18n.go           # Multi-language support
├── assets/
│   ├── embed.go              # EmbedFS definitions
│   └── locales/
│       ├── en.json           # English translations
│       └── tr.json           # Turkish translations
├── .github/
│   └── workflows/
│       ├── ci.yml            # CI pipeline
│       └── release.yml       # CD/Release pipeline
├── docs/
│   ├── README.md             # Documentation index
│   ├── en/                   # English docs
│   └── tr/                   # Turkish docs
├── Makefile                  # Build commands
├── go.mod                    # Go module definition
└── README.md                 # Project readme
```

## Directory Purposes

### `cmd/`
Contains application entrypoints. Each subdirectory is a separate binary. The `main.go` here should be minimal - just parse flags and call `internal/app`.

### `internal/`
Private application code. Cannot be imported by other projects. Put your main business logic here.

### `pkg/`
Public libraries that can be imported by other projects. Contains reusable components like `flags` and `i18n`.

### `assets/`
Embedded files (translations, templates, static files). Uses Go's `embed` package to compile into the binary.

### `.github/workflows/`
CI/CD pipeline definitions for GitHub Actions.

### `docs/`
Project documentation in multiple languages.

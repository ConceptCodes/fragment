# Fragment - Go Web Application

A Go web application built with Templ, Tailwind CSS, and HTMX.

## Prerequisites

- Go 1.21+
- Bun (for Tailwind CSS)
- PostgreSQL

## Setup

1. Install dependencies:
```bash
go mod download
go install github.com/a-h/templ/cmd/templ@latest
go install github.com/air-verse/air@latest
```

2. Set up your environment variables:
```bash
cp .env.example .env
# Edit .env with your database credentials
```

## Development

### Available Commands

- **`make build`** - Build the complete application (CSS + Templ + Go binary)
- **`make start`** - Build and run the server (production-like)
- **`make dev`** - Start development server with hot reload (Air)
- **`make test`** - Run all tests
- **`make templ`** - Generate Templ files only
- **`make css`** - Build Tailwind CSS only
- **`make css-watch`** - Watch and rebuild CSS on changes
- **`make clean`** - Remove all build artifacts

### Development Workflow

For the best development experience, use:

```bash
make dev
```

This will:
- Watch for changes in `.go`, `.templ`, and `.html` files
- Automatically regenerate Templ files
- Rebuild and restart the server
- Keep your development flow smooth

The server will be available at `http://localhost:8080`

### Production Build

```bash
make build
make start
```

## Project Structure

```
.
├── cmd/           # Application entry points
├── config/        # Configuration files
├── internal/      # Private application code
│   ├── handler/   # HTTP handlers
│   ├── middleware/# HTTP middleware
│   └── repository/# Data access layer
├── pkg/           # Public libraries
├── public/        # Static assets
├── views/         # Templ templates
└── main.go        # Application entry point
```

## Tech Stack

- **Backend**: Go with Gorilla Mux
- **Templates**: Templ
- **Styling**: Tailwind CSS v4
- **Database**: PostgreSQL with GORM
- **Hot Reload**: Air
- **Logging**: Zerolog

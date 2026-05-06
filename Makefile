.PHONY: build test start dev templ css css-watch clean

# Build the application (CSS + Templ + Go binary)
build:
	@echo "Building Tailwind CSS..."
	@bunx @tailwindcss/cli -i public/input.css -o public/output.css
	@echo "Generating Templ files..."
	@go run github.com/a-h/templ/cmd/templ@v0.3.977 generate
	@echo "Building Go binary..."
	@go build -o bin/fragment-go main.go
	@echo "✓ Build complete!"

# Run tests
test:
	@go test -v ./...

# Start the server (production-like)
start: build
	@echo "Starting server..."
	@./bin/fragment-go

# Development mode with hot reload (Air + Templ watch)
dev:
	@echo "Starting development server with Air..."
	@$(shell go env GOPATH)/bin/air

# Generate Templ files only
templ:
	@go run github.com/a-h/templ/cmd/templ@v0.3.977 generate

# Build CSS only
css:
	@bunx @tailwindcss/cli -i public/input.css -o public/output.css

# Watch CSS for changes
css-watch:
	@bunx @tailwindcss/cli -i public/input.css -o public/output.css --watch

# Clean build artifacts
clean:
	@rm -rf bin/ tmp/ public/output.css
	@echo "✓ Cleaned build artifacts"

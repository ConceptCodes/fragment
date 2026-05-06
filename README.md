# Fragment - Collaborative IDE

A high-performance, real-time collaborative coding environment built with Go, Templ + HTMX, and WebAssembly.

![Fragment](./public/preview.png)

## Features

- **Real-time Collaboration**: Multi-user coding with live cursor tracking and presence.
- **AI Code Completion**: WebGPU-accelerated autocomplete using Qwen2.5-Coder-1.5B (~1GB, browser-cached).
- **WebAssembly Runtime**: Secure client-side execution of Go code.
- **Integrated Terminal**: Browser-based terminal with command history.
- **File Explorer**: Full file tree management for multi-file projects.
- **Live Chat**: Integrated team chat for session participants.
- **Session Persistence**: Automatic saving of code, file tree, and chat history.
- **Shareable Sessions**: One-click link sharing with "live" status indicators.

## Tech Stack

- **Backend**: Go 1.24+ (Gorilla Mux)
- **Database**: PostgreSQL with GORM
- **Frontend**: Templ (Server-Side Rendering) + Tailwind CSS v4
- **AI/ML**: Transformers.js + WebGPU (Qwen2.5-Coder-1.5B)
- **Real-time**: Gorilla WebSocket
- **Runtime**: WebAssembly (WASM)
- **Dev Tools**: Air (Hot Reload), Docker (Sandboxed Compilation)

## Prerequisites

- Go 1.24+
- Bun (for Tailwind CSS)
- PostgreSQL
- Docker (for secure compilation)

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

3. Start the local database:
```bash
docker compose up -d postgres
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

## AI Code Completion

Fragment includes browser-native AI code completion powered by **Qwen2.5-Coder-1.5B** with **WebGPU acceleration**.

### Requirements
- Chrome 113+ or Edge 113+ (WebGPU support)
- ~1GB download on first use (cached thereafter)
- Dedicated or integrated GPU

### Usage
1. Open any coding session
2. Wait for AI status indicator (🤖) to show "Ready" in the header
3. Start typing - autocomplete suggestions appear as ghost text
4. Press **Tab** to accept or **Esc** to dismiss
5. Click the toggle button to enable/disable

### How It Works
- Runs 100% in your browser (no server, private by default)
- Context-aware completions using surrounding code
- ~100-500ms latency after warmup
- Supports Go, Python, JavaScript, and TypeScript

### Configuration
Edit `public/js/autocomplete-config.js` to adjust:
- Trigger delay, max tokens, temperature
- Context size, stop sequences per language

### Metrics & Analytics
View autocomplete statistics in the browser console:
```javascript
// Get completion metrics
autocompleteService.getMetrics()
// Returns: { totalCompletions, acceptedCompletions, dismissedCompletions, 
//            averageLatency, acceptanceRate, lastUsed }
```

Metrics tracked:
- Total completions generated
- Acceptance rate (accepted vs. dismissed)
- Average latency per completion
- Last used timestamp

All preferences and metrics are saved to localStorage and persist across sessions.

## Client-Side Execution

Fragment does not expose a server-side code compilation endpoint. Runtime execution is browser-local:

- JavaScript runs in the browser runtime.
- TypeScript is handled client-side before execution.
- Python runs through Pyodide.
- Go source must be compiled by a shipped browser compiler bundle that registers `window.fragmentGoCompiler.compile(code)` and returns a WebAssembly binary as an `ArrayBuffer`, typed array, `Blob`, `Response`, or `{ wasm | bytes | binary }` object.

The backend serves collaboration, persistence, auth, and health APIs only; user source code is not posted to a compile API.

## Railway Deployment

Fragment is configured for Railway deployment with WebSocket support and auto-scaling.

### Prerequisites

- Railway CLI: `npm install -g @railway/cli`
- Railway account with authentication: `railway login`

### Staging Deployment

1. **Quick Deploy (Recommended)**:
```bash
./scripts/deploy-staging.sh
```

2. **Manual Deploy**:
```bash
# Initialize Railway project (first time only)
railway init
railway link

# Deploy to staging environment
railway up --environment staging

# Check deployment status
railway status
railway logs --environment staging

# Get staging URL
railway domain --environment staging
```

### Configuration

The project includes Railway-specific configuration:

- `railway.toml`: Build and deployment settings
- `.railwayignore`: Excludes unnecessary files
- `Dockerfile`: Multi-stage build for production
- WebSocket support with TCP proxy enabled
- Auto-scaling: 2-4 instances for high availability

### Environment Variables

Railway automatically provides:
- `DATABASE_URL`: PostgreSQL connection
- `REDIS_URL`: Redis connection  
- `PORT`: Application port ( Railway assigns )
- `RAILWAY_PUBLIC_DOMAIN`: Public URL
- `RAILWAY_DEPLOYMENT_DRAINING_SECONDS`: Graceful shutdown timeout

### Health Checks

The application exposes:
- `/health`: Basic health check
- `/health/ready`: Readiness probe (database, Redis)
- WebSocket endpoint: `/ws/{session-id}`

### Verification

After deployment:

1. **Health Checks**:
```bash
# Get staging URL
STAGING_URL=$(railway domain --environment staging)

# Test health endpoints
curl -i $STAGING_URL/health
curl -i $STAGING_URL/health/ready
```

2. **WebSocket Test**:
```bash
# Test WebSocket upgrade
curl -i -N -H "Connection: Upgrade" \
     -H "Upgrade: websocket" \
     -H "Sec-WebSocket-Key: test" \
     -H "Sec-WebSocket-Version: 13" \
     $STAGING_URL/ws/test-session
```

3. **Manual Testing**:
- Open staging URL in browser
- Create a coding session
- Test WebSocket collaboration
- Verify AI autocomplete functionality

### Scaling Configuration

The `railway.toml` configures:
- **Min instances**: 2 (high availability)
- **Max instances**: 4 (cost efficiency)
- **Target CPU**: 70%
- **Target Memory**: 80%
- **Graceful shutdown**: 30 seconds (WebSocket cleanup)

### Production Deployment

To deploy to production:
```bash
railway up --environment production
```

**⚠️ Always test thoroughly in staging before production deployment.**

## Project Structure

```
.
├── cmd/                    # Application entry points
├── config/                 # Configuration files
├── internal/               # Private application code
│   ├── handler/            # HTTP handlers (views, session APIs, health)
│   ├── middleware/         # HTTP middleware
│   ├── models/             # Database models
│   ├── repository/         # Data access layer
│   └── websocket/          # Real-time hub and handlers
├── pkg/                    # Public libraries (Storage, etc.)
├── public/                 # Static assets (WASM runtime, JS)
├── views/                  # Templ templates
│   ├── components/         # Reusable UI components (Editor, Terminal, Chat)
│   └── layouts/            # Page layouts
└── main.go                 # Application entry point
```

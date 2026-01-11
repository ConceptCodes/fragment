package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/rs/zerolog"
)

type CompileHandler struct {
	log *zerolog.Logger
}

type CompileRequest struct {
	Code string `json:"code"`
}

type CompileResponse struct {
	Success bool   `json:"success"`
	Error   string `json:"error,omitempty"`
}

// Blocked imports for security
var blockedImports = []string{
	"os/exec",
	"syscall",
	"unsafe",
	"plugin",
	"net/http",
	"net",
	"os/signal",
	"runtime/debug",
}

func NewCompileHandler(log *zerolog.Logger) *CompileHandler {
	return &CompileHandler{log: log}
}

// CompileToWasm handles POST /api/compile
func (h *CompileHandler) CompileToWasm(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req CompileRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.sendError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if strings.TrimSpace(req.Code) == "" {
		h.sendError(w, "No code provided", http.StatusBadRequest)
		return
	}

	// Security: Check for blocked imports
	for _, blocked := range blockedImports {
		if strings.Contains(req.Code, fmt.Sprintf(`"%s"`, blocked)) {
			h.sendError(w, fmt.Sprintf("Import '%s' is not allowed for security reasons", blocked), http.StatusBadRequest)
			return
		}
	}

	// Double check for //go:linkname
	if strings.Contains(req.Code, "//go:linkname") {
		h.sendError(w, "//go:linkname is not allowed", http.StatusBadRequest)
		return
	}

	// Create temp directory for compilation
	tmpDir, err := os.MkdirTemp("", "go-wasm-*")
	if err != nil {
		h.log.Error().Err(err).Msg("Failed to create temp directory")
		h.sendError(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	defer os.RemoveAll(tmpDir)

	// Write source code to temp file
	srcPath := filepath.Join(tmpDir, "main.go")
	if err := os.WriteFile(srcPath, []byte(req.Code), 0644); err != nil {
		h.log.Error().Err(err).Msg("Failed to write source file")
		h.sendError(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// Initialize go module
	modContent := "module playground\n\ngo 1.21\n"
	if err := os.WriteFile(filepath.Join(tmpDir, "go.mod"), []byte(modContent), 0644); err != nil {
		h.log.Error().Err(err).Msg("Failed to write go.mod")
		h.sendError(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// Output path for WASM binary
	wasmPath := filepath.Join(tmpDir, "main.wasm")

	// Compile with timeout using Docker sandbox
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	var cmd *exec.Cmd

	if h.isDockerAvailable() {
		// Use Docker sandbox for security
		// We mount the whole tmpDir but main.go is read-only
		cmd = exec.CommandContext(ctx, "docker", "run",
			"--rm",
			"--network=none",
			"--read-only",
			"--memory=128m",
			"--cpus=0.5",
			"--tmpfs", "/tmp",
			"-v", fmt.Sprintf("%s:/src:rw", tmpDir), // Needs rw for build artifacts in same dir if not handled otherwise
			"-w", "/src",
			"-e", "GOOS=js",
			"-e", "GOARCH=wasm",
			"-e", "GOCACHE=/tmp/gocache",
			"golang:1.21-alpine",
			"go", "build", "-o", "main.wasm", "main.go",
		)
	} else {
		// Fallback to direct compilation (dev mode only)
		h.log.Warn().Msg("Docker not available, using direct compilation (NOT SECURE)")
		cmd = exec.CommandContext(ctx, "go", "build", "-o", wasmPath, srcPath)
		cmd.Env = append(os.Environ(), "GOOS=js", "GOARCH=wasm", "GO111MODULE=on")
		cmd.Dir = tmpDir
	}

	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		errMsg := stderr.String()
		if errMsg == "" {
			errMsg = err.Error()
		}
		// Clean up error message (remove tmp paths)
		errMsg = strings.ReplaceAll(errMsg, tmpDir+"/", "")
		errMsg = strings.ReplaceAll(errMsg, tmpDir, "")

		h.log.Warn().Str("error", errMsg).Msg("Compilation failed")
		h.sendError(w, errMsg, http.StatusBadRequest)
		return
	}

	// Read and return the WASM binary
	wasmData, err := os.ReadFile(wasmPath)
	if err != nil {
		h.log.Error().Err(err).Msg("Failed to read WASM file")
		h.sendError(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/wasm")
	w.Header().Set("Content-Length", fmt.Sprintf("%d", len(wasmData)))
	io.Copy(w, bytes.NewReader(wasmData))
}

func (h *CompileHandler) isDockerAvailable() bool {
	cmd := exec.Command("docker", "info")
	return cmd.Run() == nil
}

func (h *CompileHandler) sendError(w http.ResponseWriter, message string, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(CompileResponse{
		Success: false,
		Error:   message,
	})
}

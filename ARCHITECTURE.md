# RestLab Architecture

This document describes the Go backend architecture for RestLab, a lightweight, fast, and feature-rich API client application (Postman alternative).

## Project Structure

RestLab follows a standard Go project layout to ensure clean separation of concerns, testability, and maintainability.

```
restlab/
├── cmd/
│   └── restlab/           # Alternative entry point (if scaling beyond main.go in root)
├── internal/              # Private application and library code
│   ├── app/               # Main Wails application lifecycle and bindings
│   │   └── app.go         # App struct and startup logic
│   ├── curl/              # cURL parser utility
│   │   ├── parser.go      # Logic to parse cURL strings to internal models
│   │   └── parser_test.go # Tests for cURL parsing
│   ├── models/            # Core domain models
│   │   └── request.go     # Go representations of API requests/responses
│   ├── client/            # HTTP client execution
│   │   └── executor.go    # Logic to execute HTTP requests (GET, POST, etc.)
│   └── storage/           # Local storage for collections/history (e.g., SQLite or JSON)
│       └── collections.go # Logic for saving/loading collections
├── frontend/              # Wails frontend application (React/Svelte/Vue)
│   ├── src/               # UI source code
│   └── dist/              # Compiled frontend assets embedded into Go
├── pkg/                   # Public libraries (if we extract generic components later)
├── build/                 # Wails build artifacts and configuration
├── .github/
│   └── workflows/         # CI/CD pipelines
│       └── build.yml      # Automated GitHub Actions build for Windows/macOS/Linux
├── main.go                # Wails application entry point
├── wails.json             # Wails project configuration
└── go.mod                 # Go module definition
```

## Core Components

1.  **`main.go` / `internal/app`**: Initializes the Wails runtime. Configured with a frameless window and a dark monochromatic background (`#1b2636`) for a sleek, developer-friendly aesthetic. Provides Go bindings to the frontend.
2.  **`internal/models`**: Defines structural representations of HTTP elements:
    *   `Request`: HTTP method, URL, headers, query parameters, body, auth.
    *   `Response`: Status code, headers, body, latency, size.
3.  **`internal/curl`**: A dedicated utility to bridge the gap between external tooling and RestLab. Capable of parsing raw `curl` command line strings into `models.Request` objects for seamless importing.
4.  **`frontend/`**: The visual layer, built using web technologies, communicating with Go via Wails bindings.

## Design Philosophy

*   **Minimalist & Fast**: Avoid heavy frameworks where standard Go libraries suffice.
*   **Clean Architecture**: UI logic remains in `frontend/`, while all HTTP handling, parsing, and storage remain strictly in Go (`internal/`).
*   **Self-Contained**: The final build is a single executable binary containing both the Go backend and the compiled frontend assets.

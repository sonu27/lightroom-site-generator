# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

This is a Go-based static site generator that creates a personal photography website from Adobe Lightroom albums. The application uses the Adobe Lightroom API to fetch album and photo data, then generates a complete static website with gallery functionality.

## Architecture

The project follows a clean Go module structure:

- **`cmd/`**: Entry points for the two main executables
  - `login/`: OAuth2 authentication flow with Adobe Lightroom
  - `generate/`: Main site generation process
- **`internal/`**: Private application packages
  - `config/`: Application configuration management
  - `fetcher/`: Adobe Lightroom API data fetching logic
  - `generator/`: Static site generation engine with Go templates
  - `lightroom/`: Adobe Lightroom API client with OAuth2 support
  - `view/`: Go HTML templates (`.gohtml`) and source static assets
- **`static/`**: Generated output directory for the final static website

## Core Development Commands

### Authentication
```bash
go run ./cmd/login
```
Initiates OAuth2 flow with Adobe Lightroom. Saves tokens to `.token.json`.

### Site Generation
```bash
go run ./cmd/generate
```
Fetches data from Lightroom API and generates static site in `static/` directory.

### Build Commands
```bash
go mod tidy                    # Clean up dependencies
go build ./cmd/generate        # Build generator binary
go build ./cmd/login           # Build login binary
```

### Testing
The project currently has no test files.

## Configuration

The application uses environment variables and `.env` file for configuration:

**Required for Login:**
- `LIGHTROOM_CLIENT_ID`: Adobe Lightroom API client ID
- `LIGHTROOM_CLIENT_SECRET`: Adobe Lightroom API client secret

**Required for Generation:**
- Either `LIGHTROOM_BEARER_TOKEN` or the complete OAuth2 set above
- `LIGHTROOM_REFRESH_TOKEN`: Stored after login
- `LIGHTROOM_TOKEN_EXPIRY`: Token expiration time

**Optional:**
- `LIGHTROOM_OUTPUT_DIR`: Output directory (default: "site")
- `LIGHTROOM_SITE_TITLE`: Website title (default: "Photography Portfolio")
- `LIGHTROOM_CATALOG_ID`: Specific catalog ID to use
- `LIGHTROOM_FORCE_REDOWNLOAD`: Force redownload all images

## Key Technical Details

- **Language:** Go 1.24+
- **Templating:** Go's `html/template` package
- **HTTP Client:** Custom client with 30-second timeouts and connection pooling
- **Authentication:** OAuth2 with automatic token refresh
- **Data Flow:** API → JSON cache → Template generation → Static files
- **Security:** Self-signed certificates for local OAuth2 callback server

## Important Files

- `.token.json`: OAuth2 tokens (auto-generated, should not be committed)
- `api-resp.json`: Cached API response data
- `site-data.json`: Static site metadata
- `.env`: Local environment configuration (should not be committed)

## Typical Workflow

1. Set up Adobe Lightroom API credentials in `.env`
2. Run `go run ./cmd/login` to authenticate
3. Run `go run ./cmd/generate` to create the static site
4. Generated site will be in `static/` directory

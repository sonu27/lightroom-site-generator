# Gemini Agent Context: Lightroom Site Generator

This project is a Go-based static site generator that creates a personal photography website from Adobe Lightroom albums.

## Key Technologies

- **Language:** Go
- **Templating:** Go's `html/template` package
- **Styling:** Plain CSS

## Project Structure

- `cmd/`: Contains the two main entry points for the application.
  - `login/`: Handles the OAuth2 authentication flow with Adobe Lightroom.
  - `generate/`: Fetches album and asset data from Lightroom and generates the static HTML files.
- `internal/`: Contains all the core application logic.
  - `config/`: Manages application configuration.
  - `fetcher/`: Logic for fetching data from Lightroom.
  - `generator/`: Core logic for generating the static site from templates and data.
  - `lightroom/`: A client for interacting with the Adobe Lightroom API.
  - `view/`: Contains the Go HTML templates (`.gohtml`) and source static assets (CSS, JS) for the website.
- `static/`: The **output directory** for the generated static website. The content of this directory is the final, published site.

## Core Commands

- **To log in and authorize the application with Lightroom:**
  ```bash
  go run ./cmd/login
  ```
- **To generate the static website:**
  ```bash
  go run ./cmd/generate
  ```
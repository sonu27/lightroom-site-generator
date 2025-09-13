package main

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"fmt"
	"math/big"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"

	"lightroom-site/internal/lightroom"

	"github.com/joho/godotenv"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

const (
	EnvClientID     = "LIGHTROOM_CLIENT_ID"
	EnvClientSecret = "LIGHTROOM_CLIENT_SECRET"

	callbackPort = 3000
	callbackPath = "/admin/sync/oauth/callback"
)

// getEnv returns the environment variable value or the provided default
func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}

// openBrowser opens the specified URL in the default browser
func openBrowser(url string) error {
	var err error

	switch runtime.GOOS {
	case "linux":
		err = exec.Command("xdg-open", url).Start()
	case "windows":
		err = exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
	case "darwin":
		err = exec.Command("open", url).Start()
	default:
		err = fmt.Errorf("unsupported platform")
	}

	if err != nil {
		return err
	}

	return nil
}

// generateSelfSignedCert generates a self-signed certificate for local development
func generateSelfSignedCert() (string, string, error) {
	// Create a temporary directory to store the certificate and key
	tempDir, err := os.MkdirTemp("", "lightroom-oauth")
	if err != nil {
		return "", "", fmt.Errorf("failed to create temp directory: %w", err)
	}

	certPath := filepath.Join(tempDir, "cert.pem")
	keyPath := filepath.Join(tempDir, "key.pem")

	// Generate a private key
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return "", "", fmt.Errorf("failed to generate private key: %w", err)
	}

	// Create a certificate template
	serialNumber, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
	if err != nil {
		return "", "", fmt.Errorf("failed to generate serial number: %w", err)
	}

	notBefore := time.Now()
	notAfter := notBefore.Add(24 * time.Hour) // Valid for 24 hours

	template := x509.Certificate{
		SerialNumber: serialNumber,
		Subject: pkix.Name{
			Organization: []string{"Lightroom Site Local Development"},
			CommonName:   "localhost",
		},
		NotBefore:             notBefore,
		NotAfter:              notAfter,
		KeyUsage:              x509.KeyUsageKeyEncipherment | x509.KeyUsageDigitalSignature,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
		DNSNames:              []string{"localhost"},
	}

	// Create the certificate
	derBytes, err := x509.CreateCertificate(rand.Reader, &template, &template, &privateKey.PublicKey, privateKey)
	if err != nil {
		return "", "", fmt.Errorf("failed to create certificate: %w", err)
	}

	// Write the certificate to a file
	certOut, err := os.Create(certPath)
	if err != nil {
		return "", "", fmt.Errorf("failed to open cert.pem for writing: %w", err)
	}
	if err := pem.Encode(certOut, &pem.Block{Type: "CERTIFICATE", Bytes: derBytes}); err != nil {
		certOut.Close()
		return "", "", fmt.Errorf("failed to write data to cert.pem: %w", err)
	}
	certOut.Close()

	// Write the private key to a file
	keyOut, err := os.OpenFile(keyPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0600)
	if err != nil {
		return "", "", fmt.Errorf("failed to open key.pem for writing: %w", err)
	}
	privBytes := x509.MarshalPKCS1PrivateKey(privateKey)
	if err := pem.Encode(keyOut, &pem.Block{Type: "RSA PRIVATE KEY", Bytes: privBytes}); err != nil {
		keyOut.Close()
		return "", "", fmt.Errorf("failed to write data to key.pem: %w", err)
	}
	keyOut.Close()

	return certPath, keyPath, nil
}

func main() {
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr})

	// Load the .env file if it exists
	if err := godotenv.Load(); err != nil {
		log.Debug().Msg("No .env file found or error loading it (continuing with environment variables)")
	} else {
		log.Debug().Msg("Loaded configuration from .env file")
	}

	// Get client credentials from the environment
	clientID := getEnv(EnvClientID, "")
	clientSecret := getEnv(EnvClientSecret, "")

	if clientID == "" || clientSecret == "" {
		log.Fatal().Msg("Client ID and Client Secret are required. Set them in .env file or as environment variables.")
	}

	// Create HTTP client
	hc := &http.Client{
		Timeout: 30 * time.Second,
	}

	// Create Lightroom client
	lightroomConfig := lightroom.Config{
		ClientID:     clientID,
		ClientSecret: clientSecret,
	}
	client := lightroom.NewClient(hc, lightroomConfig)

	// Generate random state for CSRF protection
	state, err := lightroom.GenerateRandomState()
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to generate random state")
	}

	// Generate a self-signed certificate for HTTPS
	certPath, keyPath, err := generateSelfSignedCert()
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to generate self-signed certificate")
	}
	defer os.RemoveAll(filepath.Dir(certPath)) // Clean up the temporary directory when done

	// Define redirect URI (using HTTPS)
	redirectURI := fmt.Sprintf("https://localhost:%d%s", callbackPort, callbackPath)

	// Generate authorization URL
	authURL := client.GetAuthorizationURL(redirectURI, state)

	// Create a channel to receive the authorization code
	codeChan := make(chan string, 1)
	errChan := make(chan error, 1)

	// Create server context with cancellation
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Configure TLS
	tlsConfig := &tls.Config{
		MinVersion: tls.VersionTLS12,
	}

	// Start the HTTPS server to handle the callback
	server := &http.Server{
		Addr:      fmt.Sprintf(":%d", callbackPort),
		TLSConfig: tlsConfig,
	}

	// Define the callback handler
	http.HandleFunc(callbackPath, func(w http.ResponseWriter, r *http.Request) {
		// Verify state parameter to prevent CSRF
		if r.URL.Query().Get("state") != state {
			http.Error(w, "Invalid state parameter", http.StatusBadRequest)
			errChan <- fmt.Errorf("invalid state parameter")
			return
		}

		// Get the authorization code
		code := r.URL.Query().Get("code")
		if code == "" {
			http.Error(w, "Missing authorization code", http.StatusBadRequest)
			errChan <- fmt.Errorf("missing authorization code")
			return
		}

		// Send success message to the browser
		w.Header().Set("Content-Type", "text/html")
		w.Write([]byte(`
			<html>
				<body>
					<h1>Authentication Successful</h1>
					<p>You can now close this window and return to the command line.</p>
				</body>
			</html>
		`))

		// Send the code to the main goroutine
		codeChan <- code

		// Shutdown the server
		go func() {
			time.Sleep(1 * time.Second)
			cancel()
		}()
	})

	// Start the HTTPS server in a goroutine
	go func() {
		log.Info().Msgf("Starting HTTPS server on port %d", callbackPort)
		if err := server.ListenAndServeTLS(certPath, keyPath); err != nil && err != http.ErrServerClosed {
			errChan <- err
		}
	}()

	// Open the authorization URL in the browser
	log.Info().Msgf("Opening browser to authorize application...")
	log.Info().Msg("NOTE: You may see a security warning in your browser because we're using a self-signed certificate.")
	log.Info().Msg("This is expected and safe for local development. Please proceed to the site anyway.")

	if err := openBrowser(authURL); err != nil {
		log.Warn().Err(err).Msg("Failed to open browser automatically")
		log.Info().Msgf("Please open the following URL in your browser:\n%s", authURL)
		log.Info().Msg("NOTE: You will see a security warning because we're using a self-signed certificate.")
		log.Info().Msg("This is expected and safe for local development. Please proceed to the site anyway.")
	}

	// Wait for the authorisation code or error
	var code string
	select {
	case code = <-codeChan:
		log.Info().Msg("Received authorization code")
	case err := <-errChan:
		log.Fatal().Err(err).Msg("Error during authorization")
	case <-time.After(5 * time.Minute):
		log.Fatal().Msg("Timeout waiting for authorization")
	}

	// Shutdown the server
	go func() {
		if err := server.Shutdown(ctx); err != nil {
			log.Error().Err(err).Msg("Error shutting down server")
		}
	}()

	// Exchange the authorisation code for tokens
	if err := client.ExchangeCodeForToken(code, redirectURI); err != nil {
		log.Fatal().Err(err).Msg("Failed to exchange authorization code for tokens")
	}

	// Save the token information
	tokenPath := ".token.json"
	if err := lightroom.SaveTokenInfo(client.GetConfig(), tokenPath); err != nil {
		log.Fatal().Err(err).Msg("Failed to save token information")
	}

	log.Info().Msg("Authentication successful! Token information saved.")
}

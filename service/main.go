package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"omi-pixel-service/web"

	"github.com/ghchinoy/mcpkit/netsec"
	"github.com/ghchinoy/mcpkit/transport"
)

const placeholderGCPProjectID = "your-gcp-project-id"

func isPlaceholderProjectID(projectID string) bool {
	return strings.EqualFold(strings.TrimSpace(projectID), placeholderGCPProjectID)
}

func isEnvTrue(key string) bool {
	v := strings.TrimSpace(os.Getenv(key))
	return strings.EqualFold(v, "true") || v == "1"
}

func parsePositiveIntEnv(key string, fallback int) int {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback
	}
	v, err := strconv.Atoi(raw)
	if err != nil || v <= 0 {
		log.Printf("Warning: Ignoring invalid %s=%q; using default %d", key, raw, fallback)
		return fallback
	}
	return v
}

func initStoreAndAuth(
	ctx context.Context,
	projectID string,
	database string,
	authDisabled bool,
	newFirestore func(context.Context, string, string) (Store, error),
	newAuth func(context.Context, string, Store, bool) (*Authenticator, error),
) (Store, *Authenticator, error) {
	return initStoreAndAuthWithOptions(ctx, projectID, database, authDisabled, false, newFirestore, newAuth)
}

func initStoreAndAuthWithOptions(
	ctx context.Context,
	projectID string,
	database string,
	authDisabled bool,
	allowCloudWithoutAuth bool,
	newFirestore func(context.Context, string, string) (Store, error),
	newAuth func(context.Context, string, Store, bool) (*Authenticator, error),
) (Store, *Authenticator, error) {
	trimmedProjectID := strings.TrimSpace(projectID)

	var store Store
	if !authDisabled {
		if trimmedProjectID == "" {
			return nil, nil, fmt.Errorf("GOOGLE_CLOUD_PROJECT must be set when AUTH_DISABLED is false")
		}
		if isPlaceholderProjectID(trimmedProjectID) {
			return nil, nil, fmt.Errorf("GOOGLE_CLOUD_PROJECT is still set to placeholder %q; set your GCP project ID in infra/.env or run 'make run-local-noauth' for offline development", placeholderGCPProjectID)
		}
		fsStore, err := newFirestore(ctx, trimmedProjectID, database)
		if err != nil {
			return nil, nil, fmt.Errorf("failed to initialize Firestore store: %w", err)
		}
		if fsStore == nil {
			return nil, nil, fmt.Errorf("failed to initialize Firestore store: nil store returned")
		}
		log.Printf("Initialized Google Cloud Firestore store for project %q", trimmedProjectID)
		store = fsStore
	} else {
		store = NewMemoryStore()
		if !allowCloudWithoutAuth {
			if trimmedProjectID != "" {
				log.Println("AUTH_DISABLED=true: using isolated in-memory store (set ALLOW_CLOUD_WITHOUT_AUTH=true to opt in to Firestore).")
			} else {
				log.Println("AUTH_DISABLED=true: using isolated in-memory store.")
			}
		} else if trimmedProjectID == "" {
			log.Println("GOOGLE_CLOUD_PROJECT not set. Using in-memory store (AUTH_DISABLED=true).")
		} else if isPlaceholderProjectID(trimmedProjectID) {
			return nil, nil, fmt.Errorf("GOOGLE_CLOUD_PROJECT is set to placeholder %q; set a real GCP project ID when using ALLOW_CLOUD_WITHOUT_AUTH=true", placeholderGCPProjectID)
		} else if fsStore, err := newFirestore(ctx, trimmedProjectID, database); err != nil || fsStore == nil {
			log.Printf("Warning: Failed to initialize Firestore (%v). Falling back to in-memory store (AUTH_DISABLED=true).", err)
		} else {
			log.Printf("Initialized Google Cloud Firestore store for project %q (ALLOW_CLOUD_WITHOUT_AUTH=true)", trimmedProjectID)
			store = fsStore
		}
	}

	authenticator, err := newAuth(ctx, trimmedProjectID, store, authDisabled)
	if err != nil {
		_ = store.Close()
		return nil, nil, fmt.Errorf("failed to initialize Firebase Auth: %w", err)
	}
	if authenticator == nil {
		_ = store.Close()
		return nil, nil, fmt.Errorf("failed to initialize Firebase Auth: nil authenticator returned")
	}
	if !authDisabled {
		log.Printf("Firebase Authentication initialized (Project: %s, Allowlist Collection: authorized_users)", trimmedProjectID)
	}

	return store, authenticator, nil
}

func initAudioStore(
	ctx context.Context,
	gcsBucket string,
	authDisabled bool,
	allowCloudWithoutAuth bool,
	newGCS func(context.Context, string) (AudioStore, error),
) AudioStore {
	trimmedBucket := strings.TrimSpace(gcsBucket)
	if authDisabled && !allowCloudWithoutAuth {
		log.Println("AUTH_DISABLED=true: using NoopAudioStore (set ALLOW_CLOUD_WITHOUT_AUTH=true to opt in to Cloud Storage).")
		return &NoopAudioStore{}
	}
	if trimmedBucket == "" {
		log.Println("GCS_BUCKET not set. Audio will be processed inline without bucket persistence.")
		return &NoopAudioStore{}
	}
	if strings.Contains(strings.ToLower(trimmedBucket), placeholderGCPProjectID) {
		log.Printf("Warning: Ignoring placeholder GCS_BUCKET %q. Audio will be processed inline without bucket persistence.", trimmedBucket)
		return &NoopAudioStore{}
	}
	gStore, err := newGCS(ctx, trimmedBucket)
	if err != nil || gStore == nil {
		log.Printf("Warning: Failed to initialize GCS store (%v). Audio will be processed inline.", err)
		return &NoopAudioStore{}
	}
	log.Printf("Initialized Google Cloud Storage audio store (Bucket: %s)", trimmedBucket)
	return gStore
}

func buildWebConfig(projectID string, authDisabled bool, getenv func(string) string) web.WebConfig {
	if authDisabled {
		return web.WebConfig{AuthDisabled: true}
	}
	webConfig := web.DefaultWebConfig
	trimmedProjectID := strings.TrimSpace(projectID)
	if trimmedProjectID != "" && !isPlaceholderProjectID(trimmedProjectID) {
		webConfig.ProjectID = trimmedProjectID
		webConfig.AuthDomain = fmt.Sprintf("%s.firebaseapp.com", trimmedProjectID)
		webConfig.StorageBucket = fmt.Sprintf("%s.firebasestorage.app", trimmedProjectID)
	}
	if v := getenv("FIREBASE_API_KEY"); v != "" {
		webConfig.APIKey = v
	}
	if v := getenv("FIREBASE_APP_ID"); v != "" {
		webConfig.AppID = v
	}
	if v := getenv("FIREBASE_MESSAGING_SENDER_ID"); v != "" {
		webConfig.MessagingSenderID = v
	}
	if v := getenv("FIREBASE_AUTH_DOMAIN"); v != "" {
		webConfig.AuthDomain = v
	}
	if v := getenv("FIREBASE_STORAGE_BUCKET"); v != "" {
		webConfig.StorageBucket = v
	}
	return webConfig
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	projectID := os.Getenv("GOOGLE_CLOUD_PROJECT")
	database := os.Getenv("FIRESTORE_DATABASE")
	location := os.Getenv("GOOGLE_CLOUD_LOCATION")
	if location == "" {
		location = "global"
	}
	geminiModel := os.Getenv("GEMINI_MODEL")
	if geminiModel == "" {
		geminiModel = "gemini-transcribe-1"
	}
	liveModel := os.Getenv("GEMINI_LIVE_MODEL")
	if liveModel == "" {
		liveModel = "gemini-transcribe-live-1"
	}
	transcribeLocation := os.Getenv("TRANSCRIBE_LOCATION")
	if transcribeLocation == "" {
		if UsesInteractionsAPI(geminiModel) || UsesInteractionsAPI(liveModel) {
			transcribeLocation = "us"
		} else {
			transcribeLocation = location
		}
	}
	titleModel := os.Getenv("TITLE_MODEL")
	if titleModel == "" {
		titleModel = DefaultTitleModel
	}
	summaryModel := os.Getenv("SUMMARY_MODEL")
	if summaryModel == "" {
		summaryModel = DefaultSummaryModel
	}

	gcsBucket := os.Getenv("GCS_BUCKET")

	ctx := context.Background()

	authDisabled := isEnvTrue("AUTH_DISABLED")
	allowCloudWithoutAuth := isEnvTrue("ALLOW_CLOUD_WITHOUT_AUTH")

	store, authenticator, err := initStoreAndAuthWithOptions(
		ctx,
		projectID,
		database,
		authDisabled,
		allowCloudWithoutAuth,
		func(ctx context.Context, proj, db string) (Store, error) {
			fsStore, err := NewFirestoreStore(ctx, proj, db)
			if err != nil {
				return nil, err
			}
			return fsStore, nil
		},
		NewAuthenticator,
	)
	if err != nil {
		log.Fatalf("Fatal startup error: %v", err)
	}
	defer func() {
		if err := store.Close(); err != nil {
			log.Printf("Warning: Failed to close store: %v", err)
		}
	}()

	audioStore := initAudioStore(ctx, gcsBucket, authDisabled, allowCloudWithoutAuth, func(ctx context.Context, bucket string) (AudioStore, error) {
		return NewGCSStore(ctx, bucket)
	})
	defer func() {
		if err := audioStore.Close(); err != nil {
			log.Printf("Warning: Failed to close audio store: %v", err)
		}
	}()

	vertexAuth, err := NewVertexAuth(ctx)
	if err != nil {
		log.Printf("Warning: Failed to initialize Vertex AI ADC credentials (%v). Live proxy and diarization will fail until ADC is available.", err)
	}
	if err == nil {
		log.Printf("Vertex AI ADC initialized (Project: %s, Location: %s)", projectID, location)
	}

	maxAsyncJobs := parsePositiveIntEnv("MAX_ASYNC_JOBS", defaultMaxAsyncJobs)
	maxLiveSessions := parsePositiveIntEnv("MAX_LIVE_SESSIONS", defaultMaxLiveSessions)
	maxResolveDuplicateIDs := parsePositiveIntEnv("MAX_RESOLVE_DUPLICATE_IDS", defaultMaxResolveDuplicateIDs)
	allowedOrigins := parseAllowedOrigins(os.Getenv("ALLOWED_ORIGINS"))
	if len(allowedOrigins) > 0 {
		log.Printf("Configured allowed CORS/WebSocket origins: %v", allowedOrigins)
	}

	geminiClient := NewGeminiClient(vertexAuth, projectID, location, geminiModel, titleModel, summaryModel)
	geminiClient.SetTranscribeLocation(transcribeLocation)
	liveProxy := NewLiveProxy(vertexAuth, projectID, transcribeLocation, liveModel)
	liveProxy.SetPersistence(store, audioStore)
	liveProxy.SetMaxLiveSessions(maxLiveSessions)
	liveProxy.SetAllowedOrigins(allowedOrigins)

	log.Printf("Gemini Transcribe configured: Batch=%s, Live=%s (TranscribeLoc=%s), Title=%s, Summary=%s (VertexLoc=%s)",
		geminiModel, liveModel, transcribeLocation, titleModel, summaryModel, location)

	spaTmpl, err := web.ParseTemplates()
	if err != nil {
		log.Fatalf("Failed to parse HTML templates: %v", err)
	}

	webConfig := buildWebConfig(projectID, authDisabled, os.Getenv)

	webDevDir := strings.TrimSpace(os.Getenv("WEB_DEV_DIR"))
	if webDevDir != "" {
		log.Printf("Web SPA dev live-reload enabled from %q", webDevDir)
	}

	mcpEnabled := isEnvTrue("MCP_ENABLED")
	trustedProxyHops := 1 // Default to 1 hop for Cloud Run behind Google Front End
	if rawHops := strings.TrimSpace(os.Getenv("TRUSTED_PROXY_HOPS")); rawHops != "" {
		if parsedHops, err := netsec.ParseTrustedProxyHops(rawHops); err != nil {
			log.Printf("Warning: %v; using default %d", err, trustedProxyHops)
		} else {
			trustedProxyHops = parsedHops
		}
	}

	server := NewServer(store, audioStore, geminiClient, liveProxy, authenticator, spaTmpl, webConfig)
	server.SetMaxAsyncJobs(maxAsyncJobs)
	server.SetMaxResolveDuplicateIDs(maxResolveDuplicateIDs)
	server.SetAllowedOrigins(allowedOrigins)
	server.SetWebDevDir(webDevDir)
	if mcpEnabled {
		server.SetMCPEnabled(true)
		server.SetMCPTrustedProxyHops(trustedProxyHops)
		server.SetMCPAllowLoopbackOrigins(authDisabled)
		if pubBase := strings.TrimSpace(os.Getenv("PUBLIC_BASE_URL")); pubBase != "" {
			server.SetMCPPublicBaseURL(pubBase)
		}
		if staticClients := parseStaticMCPOAuthClients(os.Getenv("MCP_OAUTH_CLIENTS_JSON")); len(staticClients) > 0 {
			server.SetMCPStaticOAuthClients(staticClients)
		}
		log.Printf("Read-only MCP server + OAuth 2.1 AS enabled on /mcp, /sse, /oauth/*, and /.well-known/* (trusted_proxy_hops=%d)", trustedProxyHops)
	}

	var httpServer *http.Server
	if mcpEnabled {
		httpServer = transport.NewHTTPServer(":"+port, server.Routes())
	} else {
		httpServer = &http.Server{
			Addr:         ":" + port,
			Handler:      server.Routes(),
			ReadTimeout:  60 * time.Second,
			WriteTimeout: 600 * time.Second, // Allow sufficient time for long Gemini audio processing
			IdleTimeout:  120 * time.Second,
		}
	}

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	go func() {
		log.Printf("Omi-Pixel Service v%s listening on port %s", Version, port)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server listen error: %v", err)
		}
	}()

	<-stop
	log.Println("Shutting down server...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}
	server.WaitForBackgroundJobs()
	liveProxy.WaitForFallbackJobs()

	log.Println("Server exited gracefully.")
}

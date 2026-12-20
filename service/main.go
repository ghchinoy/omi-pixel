package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"omi-pixel-service/web"
)

func initStoreAndAuth(
	ctx context.Context,
	projectID string,
	database string,
	authDisabled bool,
	newFirestore func(context.Context, string, string) (Store, error),
	newAuth func(context.Context, string, Store, bool) (*Authenticator, error),
) (Store, *Authenticator, error) {
	trimmedProjectID := strings.TrimSpace(projectID)

	var store Store
	if !authDisabled {
		if trimmedProjectID == "" {
			return nil, nil, fmt.Errorf("GOOGLE_CLOUD_PROJECT must be set when AUTH_DISABLED is false")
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
		if trimmedProjectID == "" {
			log.Println("GOOGLE_CLOUD_PROJECT not set. Using in-memory store (AUTH_DISABLED=true).")
		} else if fsStore, err := newFirestore(ctx, trimmedProjectID, database); err != nil || fsStore == nil {
			log.Printf("Warning: Failed to initialize Firestore (%v). Falling back to in-memory store (AUTH_DISABLED=true).", err)
		} else {
			log.Printf("Initialized Google Cloud Firestore store for project %q", trimmedProjectID)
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
		titleModel = "gemini-3.5-flash-lite"
	}
	summaryModel := os.Getenv("SUMMARY_MODEL")
	if summaryModel == "" {
		summaryModel = "gemini-4-hydrogen"
	}

	gcsBucket := os.Getenv("GCS_BUCKET")

	ctx := context.Background()

	authDisabled := os.Getenv("AUTH_DISABLED") == "true" || os.Getenv("AUTH_DISABLED") == "1"

	store, authenticator, err := initStoreAndAuth(
		ctx,
		projectID,
		database,
		authDisabled,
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

	var audioStore AudioStore = &NoopAudioStore{}
	if gcsBucket == "" {
		log.Println("GCS_BUCKET not set. Audio will be processed inline without bucket persistence.")
	} else if gStore, err := NewGCSStore(ctx, gcsBucket); err != nil {
		log.Printf("Warning: Failed to initialize GCS store (%v). Audio will be processed inline.", err)
	} else {
		log.Printf("Initialized Google Cloud Storage audio store (Bucket: %s)", gcsBucket)
		audioStore = gStore
		defer func() {
			if err := audioStore.Close(); err != nil {
				log.Printf("Warning: Failed to close audio store: %v", err)
			}
		}()
	}

	vertexAuth, err := NewVertexAuth(ctx)
	if err != nil {
		log.Printf("Warning: Failed to initialize Vertex AI ADC credentials (%v). Live proxy and diarization will fail until ADC is available.", err)
	}
	if err == nil {
		log.Printf("Vertex AI ADC initialized (Project: %s, Location: %s)", projectID, location)
	}

	geminiClient := NewGeminiClient(vertexAuth, projectID, location, geminiModel, titleModel, summaryModel)
	geminiClient.SetTranscribeLocation(transcribeLocation)
	liveProxy := NewLiveProxy(vertexAuth, projectID, transcribeLocation, liveModel)
	liveProxy.SetPersistence(store, audioStore)

	log.Printf("Gemini Transcribe configured: Batch=%s, Live=%s (TranscribeLoc=%s), Title=%s, Summary=%s (VertexLoc=%s)",
		geminiModel, liveModel, transcribeLocation, titleModel, summaryModel, location)

	spaTmpl, err := web.ParseTemplates()
	if err != nil {
		log.Fatalf("Failed to parse HTML templates: %v", err)
	}

	webConfig := web.DefaultWebConfig
	webConfig.AuthDisabled = authDisabled
	if projectID != "" {
		webConfig.ProjectID = projectID
		webConfig.AuthDomain = fmt.Sprintf("%s.firebaseapp.com", projectID)
		webConfig.StorageBucket = fmt.Sprintf("%s.firebasestorage.app", projectID)
	}
	if v := os.Getenv("FIREBASE_API_KEY"); v != "" {
		webConfig.APIKey = v
	}
	if v := os.Getenv("FIREBASE_APP_ID"); v != "" {
		webConfig.AppID = v
	}
	if v := os.Getenv("FIREBASE_MESSAGING_SENDER_ID"); v != "" {
		webConfig.MessagingSenderID = v
	}
	if v := os.Getenv("FIREBASE_AUTH_DOMAIN"); v != "" {
		webConfig.AuthDomain = v
	}
	if v := os.Getenv("FIREBASE_STORAGE_BUCKET"); v != "" {
		webConfig.StorageBucket = v
	}

	server := NewServer(store, audioStore, geminiClient, liveProxy, authenticator, spaTmpl, webConfig)
	httpServer := &http.Server{
		Addr:         ":" + port,
		Handler:      server.Routes(),
		ReadTimeout:  60 * time.Second,
		WriteTimeout: 600 * time.Second, // Allow sufficient time for long Gemini audio processing
		IdleTimeout:  120 * time.Second,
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
	liveProxy.Shutdown()
	liveProxy.WaitForFallbackJobs()

	log.Println("Server exited gracefully.")
}

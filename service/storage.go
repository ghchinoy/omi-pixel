package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"sync"

	"cloud.google.com/go/storage"
)

var ErrAudioNotFound = errors.New("audio not found")

func isAudioNotFoundError(err error) bool {
	return errors.Is(err, ErrAudioNotFound) || errors.Is(err, storage.ErrObjectNotExist)
}

// AudioStore defines the interface for persisting and retrieving recorded session WAV audio.
type AudioStore interface {
	UploadWAV(ctx context.Context, sessionID string, wavBytes []byte) (string, error)
	StatWAV(ctx context.Context, sessionID string) (int64, error)
	DownloadWAV(ctx context.Context, sessionID string) (io.ReadCloser, int64, error)
	DeleteWAV(ctx context.Context, sessionID string) error
	Close() error
}

// GCSStore persists session audio to a Google Cloud Storage bucket.
type GCSStore struct {
	client *storage.Client
	bucket string
}

// NewGCSStore creates a new GCS-backed audio store.
func NewGCSStore(ctx context.Context, bucket string) (*GCSStore, error) {
	if bucket == "" {
		return nil, fmt.Errorf("gcs bucket name is empty")
	}

	client, err := storage.NewClient(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize gcs client: %w", err)
	}

	return &GCSStore{
		client: client,
		bucket: bucket,
	}, nil
}

// UploadWAV uploads WAV audio to gs://{bucket}/sessions/{sessionID}/audio.wav
func (g *GCSStore) UploadWAV(ctx context.Context, sessionID string, wavBytes []byte) (string, error) {
	if g == nil || g.client == nil {
		return "", fmt.Errorf("gcs store is not initialized")
	}

	objectPath := fmt.Sprintf("sessions/%s/audio.wav", sessionID)
	obj := g.client.Bucket(g.bucket).Object(objectPath)

	w := obj.NewWriter(ctx)
	w.ContentType = "audio/wav"
	w.Metadata = map[string]string{
		"session_id": sessionID,
	}

	if _, err := w.Write(wavBytes); err != nil {
		_ = w.Close()
		return "", fmt.Errorf("failed writing to gcs object %s: %w", objectPath, err)
	}

	if err := w.Close(); err != nil {
		return "", fmt.Errorf("failed closing gcs object %s: %w", objectPath, err)
	}

	gsURI := fmt.Sprintf("gs://%s/%s", g.bucket, objectPath)
	log.Printf("[GCSStore] Uploaded %d bytes to %s", len(wavBytes), gsURI)
	return gsURI, nil
}

// StatWAV fetches object metadata for gs://{bucket}/sessions/{sessionID}/audio.wav without downloading its contents.
func (g *GCSStore) StatWAV(ctx context.Context, sessionID string) (int64, error) {
	if g == nil || g.client == nil {
		return 0, fmt.Errorf("gcs store is not initialized")
	}

	objectPath := fmt.Sprintf("sessions/%s/audio.wav", sessionID)
	attrs, err := g.client.Bucket(g.bucket).Object(objectPath).Attrs(ctx)
	if err != nil {
		if errors.Is(err, storage.ErrObjectNotExist) {
			return 0, fmt.Errorf("%w: audio object not found: %w", ErrAudioNotFound, err)
		}
		return 0, fmt.Errorf("failed fetching attrs for %s: %w", objectPath, err)
	}

	return attrs.Size, nil
}

// DownloadWAV opens a reader for gs://{bucket}/sessions/{sessionID}/audio.wav
func (g *GCSStore) DownloadWAV(ctx context.Context, sessionID string) (io.ReadCloser, int64, error) {
	if g == nil || g.client == nil {
		return nil, 0, fmt.Errorf("gcs store is not initialized")
	}

	objectPath := fmt.Sprintf("sessions/%s/audio.wav", sessionID)
	obj := g.client.Bucket(g.bucket).Object(objectPath)

	reader, err := obj.NewReader(ctx)
	if err != nil {
		if errors.Is(err, storage.ErrObjectNotExist) {
			return nil, 0, fmt.Errorf("%w: audio object not found: %w", ErrAudioNotFound, err)
		}
		return nil, 0, fmt.Errorf("failed creating reader for %s: %w", objectPath, err)
	}

	return reader, reader.Attrs.Size, nil
}

func (g *GCSStore) DeleteWAV(ctx context.Context, sessionID string) error {
	if g == nil || g.client == nil {
		return nil
	}
	objectPath := fmt.Sprintf("sessions/%s/audio.wav", sessionID)
	err := g.client.Bucket(g.bucket).Object(objectPath).Delete(ctx)
	if err != nil && !errors.Is(err, storage.ErrObjectNotExist) {
		return fmt.Errorf("failed deleting gcs object %s: %w", objectPath, err)
	}
	return nil
}

func (g *GCSStore) Close() error {
	if g != nil && g.client != nil {
		return g.client.Close()
	}
	return nil
}

// NoopAudioStore provides a bounded in-memory fallback audio store when GCS is not configured.
const maxInMemoryAudioSessions = 20

type NoopAudioStore struct {
	mu    sync.RWMutex
	files map[string][]byte
	order []string
}

func (n *NoopAudioStore) UploadWAV(_ context.Context, sessionID string, wavBytes []byte) (string, error) {
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.files == nil {
		n.files = make(map[string][]byte)
	}
	if _, exists := n.files[sessionID]; !exists {
		if len(n.order) >= maxInMemoryAudioSessions {
			evictID := n.order[0]
			n.order = n.order[1:]
			delete(n.files, evictID)
		}
		n.order = append(n.order, sessionID)
	}
	copied := make([]byte, len(wavBytes))
	copy(copied, wavBytes)
	n.files[sessionID] = copied
	return fmt.Sprintf("memory://sessions/%s/audio.wav", sessionID), nil
}

func (n *NoopAudioStore) StatWAV(_ context.Context, sessionID string) (int64, error) {
	n.mu.RLock()
	defer n.mu.RUnlock()
	if n.files != nil {
		if data, ok := n.files[sessionID]; ok {
			return int64(len(data)), nil
		}
	}
	return 0, fmt.Errorf("%w in memory store", ErrAudioNotFound)
}

func (n *NoopAudioStore) DownloadWAV(_ context.Context, sessionID string) (io.ReadCloser, int64, error) {
	n.mu.RLock()
	defer n.mu.RUnlock()
	if n.files != nil {
		if data, ok := n.files[sessionID]; ok {
			return io.NopCloser(bytes.NewReader(data)), int64(len(data)), nil
		}
	}
	return nil, 0, fmt.Errorf("%w in memory store", ErrAudioNotFound)
}

func (n *NoopAudioStore) DeleteWAV(_ context.Context, sessionID string) error {
	n.mu.Lock()
	defer n.mu.Unlock()
	delete(n.files, sessionID)
	for i, id := range n.order {
		if id == sessionID {
			n.order = append(n.order[:i], n.order[i+1:]...)
			break
		}
	}
	return nil
}

func (n *NoopAudioStore) Close() error {
	return nil
}

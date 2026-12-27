package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"

	"cloud.google.com/go/storage"
	"google.golang.org/api/googleapi"
)

var (
	ErrAudioNotFound       = errors.New("audio not found")
	ErrRangeNotSatisfiable = errors.New("range not satisfiable")
)

// RangeNotSatisfiableError indicates a requested byte range falls outside the stored object bounds.
// TotalSize is the known object size in bytes, or -1 if unavailable.
type RangeNotSatisfiableError struct {
	TotalSize int64
	Err       error
}

func (e *RangeNotSatisfiableError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s (total=%d): %v", ErrRangeNotSatisfiable.Error(), e.TotalSize, e.Err)
	}
	return fmt.Sprintf("%s (total=%d)", ErrRangeNotSatisfiable.Error(), e.TotalSize)
}

func (e *RangeNotSatisfiableError) Unwrap() error {
	return ErrRangeNotSatisfiable
}

// AudioRange describes the resolved byte slice returned by AudioStore.DownloadWAVRange.
type AudioRange struct {
	Start     int64
	Length    int64
	TotalSize int64
}

func isAudioNotFoundError(err error) bool {
	return errors.Is(err, ErrAudioNotFound) || errors.Is(err, storage.ErrObjectNotExist)
}

// parseContentRangeTotal extracts the total object size from an HTTP Content-Range header
// (e.g. "bytes */4096" or "bytes 0-1023/4096"). Returns -1 if not present or unparseable.
func parseContentRangeTotal(header string) int64 {
	_, totalStr, ok := strings.Cut(strings.TrimSpace(header), "/")
	if !ok || totalStr == "" || totalStr == "*" {
		return -1
	}
	total, err := strconv.ParseInt(strings.TrimSpace(totalStr), 10, 64)
	if err != nil || total < 0 {
		return -1
	}
	return total
}

// AudioStore defines the interface for persisting and retrieving recorded session WAV audio.
type AudioStore interface {
	UploadWAV(ctx context.Context, sessionID string, wavBytes []byte) (string, error)
	StatWAV(ctx context.Context, sessionID string) (int64, error)
	DownloadWAV(ctx context.Context, sessionID string) (io.ReadCloser, int64, error)
	DownloadWAVRange(ctx context.Context, sessionID string, offset, length int64) (io.ReadCloser, AudioRange, error)
	DeleteWAV(ctx context.Context, sessionID string) error
	Close() error
}

// StreamingAudioStore is an optional extension of AudioStore that uploads WAV
// audio directly from an io.Reader without buffering the entire payload in RAM.
type StreamingAudioStore interface {
	UploadWAVReader(ctx context.Context, sessionID string, r io.Reader) (string, error)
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
	return g.UploadWAVReader(ctx, sessionID, bytes.NewReader(wavBytes))
}

// UploadWAVReader streams WAV audio from r directly to gs://{bucket}/sessions/{sessionID}/audio.wav
// without buffering the full payload in memory.
func (g *GCSStore) UploadWAVReader(ctx context.Context, sessionID string, r io.Reader) (string, error) {
	if g == nil || g.client == nil {
		return "", fmt.Errorf("gcs store is not initialized")
	}
	if r == nil {
		return "", fmt.Errorf("audio reader is nil")
	}

	objectPath := fmt.Sprintf("sessions/%s/audio.wav", sessionID)
	obj := g.client.Bucket(g.bucket).Object(objectPath)

	uploadCtx, cancelUpload := context.WithCancel(ctx)
	defer cancelUpload()

	w := obj.NewWriter(uploadCtx)
	w.ContentType = "audio/wav"
	w.Metadata = map[string]string{
		"session_id": sessionID,
	}

	n, err := io.Copy(w, r)
	if err != nil {
		cancelUpload()
		_ = w.Close()
		return "", fmt.Errorf("failed streaming to gcs object %s: %w", objectPath, err)
	}

	if err := w.Close(); err != nil {
		return "", fmt.Errorf("failed closing gcs object %s: %w", objectPath, err)
	}

	gsURI := fmt.Sprintf("gs://%s/%s", g.bucket, objectPath)
	log.Printf("[GCSStore] Uploaded %d bytes to %s", n, gsURI)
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

// DownloadWAVRange opens a range reader for gs://{bucket}/sessions/{sessionID}/audio.wav
// using a single GCS NewRangeReader request.
// Semantics match storage.ObjectHandle.NewRangeReader:
//   - offset >= 0, length > 0: reads at most length bytes starting at offset.
//   - offset >= 0, length < 0: reads from offset to EOF.
//   - offset < 0, length < 0: reads abs(offset) bytes from EOF.
func (g *GCSStore) DownloadWAVRange(ctx context.Context, sessionID string, offset, length int64) (io.ReadCloser, AudioRange, error) {
	if g == nil || g.client == nil {
		return nil, AudioRange{}, fmt.Errorf("gcs store is not initialized")
	}
	if offset < 0 && length >= 0 {
		return nil, AudioRange{}, fmt.Errorf("invalid range: negative offset %d requires negative length", offset)
	}

	objectPath := fmt.Sprintf("sessions/%s/audio.wav", sessionID)
	obj := g.client.Bucket(g.bucket).Object(objectPath)

	if offset >= 0 && length == 0 {
		attrs, err := obj.Attrs(ctx)
		if err != nil {
			if errors.Is(err, storage.ErrObjectNotExist) {
				return nil, AudioRange{}, fmt.Errorf("%w: audio object not found: %w", ErrAudioNotFound, err)
			}
			return nil, AudioRange{}, fmt.Errorf("failed reading attrs for %s: %w", objectPath, err)
		}
		return nil, AudioRange{}, &RangeNotSatisfiableError{TotalSize: attrs.Size}
	}

	reader, err := obj.NewRangeReader(ctx, offset, length)
	if err != nil {
		if errors.Is(err, storage.ErrObjectNotExist) {
			return nil, AudioRange{}, fmt.Errorf("%w: audio object not found: %w", ErrAudioNotFound, err)
		}
		var gerr *googleapi.Error
		if errors.As(err, &gerr) && gerr.Code == http.StatusRequestedRangeNotSatisfiable {
			total := parseContentRangeTotal(gerr.Header.Get("Content-Range"))
			if total < 0 {
				if attrs, aerr := obj.Attrs(ctx); aerr == nil {
					total = attrs.Size
				}
			}
			return nil, AudioRange{}, &RangeNotSatisfiableError{TotalSize: total, Err: err}
		}
		return nil, AudioRange{}, fmt.Errorf("failed creating range reader for %s: %w", objectPath, err)
	}

	total := reader.Attrs.Size
	remain := reader.Remain()
	start := reader.Attrs.StartOffset
	if offset < 0 && start == 0 && total > 0 && remain > 0 && remain < total {
		start = total - remain
	}

	return reader, AudioRange{
		Start:     start,
		Length:    remain,
		TotalSize: total,
	}, nil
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

func (n *NoopAudioStore) UploadWAVReader(ctx context.Context, sessionID string, r io.Reader) (string, error) {
	if r == nil {
		return "", fmt.Errorf("audio reader is nil")
	}
	wavBytes, err := io.ReadAll(io.LimitReader(r, maxAudioBodyBytes+1))
	if err != nil {
		return "", fmt.Errorf("failed reading wav stream for %s: %w", sessionID, err)
	}
	if int64(len(wavBytes)) > maxAudioBodyBytes {
		return "", fmt.Errorf("wav stream exceeds maximum size of %d bytes", maxAudioBodyBytes)
	}
	return n.UploadWAV(ctx, sessionID, wavBytes)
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

func (n *NoopAudioStore) DownloadWAVRange(_ context.Context, sessionID string, offset, length int64) (io.ReadCloser, AudioRange, error) {
	if offset < 0 && length >= 0 {
		return nil, AudioRange{}, fmt.Errorf("invalid range: negative offset %d requires negative length", offset)
	}

	n.mu.RLock()
	defer n.mu.RUnlock()
	if n.files == nil {
		return nil, AudioRange{}, fmt.Errorf("%w in memory store", ErrAudioNotFound)
	}
	data, ok := n.files[sessionID]
	if !ok {
		return nil, AudioRange{}, fmt.Errorf("%w in memory store", ErrAudioNotFound)
	}

	total := int64(len(data))
	var start, end int64
	if offset < 0 {
		if total == 0 {
			return nil, AudioRange{}, &RangeNotSatisfiableError{TotalSize: 0}
		}
		suffix := -offset
		if suffix >= total {
			start = 0
		} else {
			start = total - suffix
		}
		end = total
	} else {
		if offset >= total || length == 0 {
			return nil, AudioRange{}, &RangeNotSatisfiableError{TotalSize: total}
		}
		start = offset
		if length < 0 {
			end = total
		} else {
			end = start + length
			if end > total || end < start {
				end = total
			}
		}
	}

	slice := data[start:end]
	return io.NopCloser(bytes.NewReader(slice)), AudioRange{
		Start:     start,
		Length:    int64(len(slice)),
		TotalSize: total,
	}, nil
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

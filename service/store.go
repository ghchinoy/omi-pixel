package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"maps"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"cloud.google.com/go/firestore"
	"google.golang.org/api/iterator"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type SessionStatus string

const (
	StatusRecording  SessionStatus = "recording"
	StatusProcessing SessionStatus = "processing"
	StatusCompleted  SessionStatus = "completed"
	StatusFailed     SessionStatus = "failed"

	// maxSegmentsPerSession bounds per-session segment writes to protect Cloud Run memory,
	// cap Firestore BulkWriter fan-out, and stay within 5-digit (%05d) segment document IDs.
	maxSegmentsPerSession = 10000

	// Bounded single-field created_at DESC scan limits used only as a zero-downtime
	// fallback when composite indexes are missing or CREATING (codes.FailedPrecondition).
	listSessionsFallbackScanMultiplier = 10
	listSessionsFallbackScanMinDocs    = 500
	listSessionsFallbackScanMaxDocs    = 2000
)

var (
	ErrTooManySegments = errors.New("too many segments")
	ErrSessionNotFound = errors.New("session not found")
)

func isSessionNotFoundError(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, ErrSessionNotFound) {
		return true
	}
	if st, ok := status.FromError(err); ok && st.Code() == codes.NotFound {
		return true
	}
	return false
}

type Segment struct {
	Speaker   string  `json:"speaker" firestore:"speaker"`
	SpeakerID int     `json:"speaker_id" firestore:"speaker_id"`
	Text      string  `json:"text" firestore:"text"`
	Start     float64 `json:"start" firestore:"start"`
	End       float64 `json:"end" firestore:"end"`
	IsUser    bool    `json:"is_user" firestore:"is_user"`
}

type Session struct {
	ID                    string            `json:"id" firestore:"id"`
	OwnerUID              string            `json:"owner_uid,omitempty" firestore:"owner_uid,omitempty"`
	OwnerEmail            string            `json:"owner_email,omitempty" firestore:"owner_email,omitempty"`
	SharedWith            []string          `json:"shared_with,omitempty" firestore:"shared_with,omitempty"`
	DeviceID              string            `json:"device_id" firestore:"device_id"`
	Title                 string            `json:"title" firestore:"title"`
	Summary               string            `json:"summary" firestore:"summary"`
	AudioURL              string            `json:"audio_url,omitempty" firestore:"audio_url,omitempty"`
	AudioSHA256           string            `json:"audio_sha256,omitempty" firestore:"audio_sha256,omitempty"`
	AudioBytes            int64             `json:"audio_bytes,omitempty" firestore:"audio_bytes,omitempty"`
	DuplicateOf           string            `json:"duplicate_of,omitempty" firestore:"duplicate_of,omitempty"`
	DuplicateDismissedIDs []string          `json:"duplicate_dismissed_ids,omitempty" firestore:"duplicate_dismissed_ids,omitempty"`
	SpeakerLabels         map[string]string `json:"speaker_labels,omitempty" firestore:"speaker_labels,omitempty"`
	UserSpeakerID         *int              `json:"user_speaker_id,omitempty" firestore:"user_speaker_id,omitempty"`
	HasAudio              bool              `json:"has_audio" firestore:"-"`
	Status                SessionStatus     `json:"status" firestore:"status"`
	ErrorMessage          string            `json:"error_message,omitempty" firestore:"error_message,omitempty"`
	Language              string            `json:"language" firestore:"language"`
	TranscriptionMode     string            `json:"transcription_mode,omitempty" firestore:"transcription_mode,omitempty"`
	SmartTranscript       string            `json:"smart_transcript,omitempty" firestore:"smart_transcript,omitempty"`
	HasSmartTranscript    bool              `json:"has_smart_transcript" firestore:"has_smart_transcript,omitempty"`
	DurationSeconds       float64           `json:"duration_seconds" firestore:"duration_seconds"`
	StartedAt             time.Time         `json:"started_at" firestore:"started_at"`
	FinishedAt            *time.Time        `json:"finished_at,omitempty" firestore:"finished_at,omitempty"`
	CreatedAt             time.Time         `json:"created_at" firestore:"created_at"`
	UpdatedAt             time.Time         `json:"updated_at" firestore:"updated_at"`
}

// sessionListProjectionFields is the canonical Firestore field mask applied to all
// ListSessions queries so multi-megabyte smart_transcript blobs are never transferred
// over the wire or deserialized during frequent list polling.
// Keep in sync with Session's persisted firestore tags (enforced by unit test).
var sessionListProjectionFields = []string{
	"id",
	"owner_uid",
	"owner_email",
	"shared_with",
	"device_id",
	"title",
	"summary",
	"audio_url",
	"audio_sha256",
	"audio_bytes",
	"duplicate_of",
	"duplicate_dismissed_ids",
	"speaker_labels",
	"user_speaker_id",
	"status",
	"error_message",
	"language",
	"transcription_mode",
	"has_smart_transcript",
	"duration_seconds",
	"started_at",
	"finished_at",
	"created_at",
	"updated_at",
}

// populateListSessionFlags computes derived list-view flags for a projected session
// and clears SmartTranscript so list callers match Firestore projection semantics.
// Legacy Firestore documents written before has_smart_transcript was persisted still
// infer true when transcription_mode == "smart" and status == completed.
func populateListSessionFlags(s *Session) {
	if s == nil {
		return
	}
	s.HasAudio = s.AudioURL != ""
	s.HasSmartTranscript = s.HasSmartTranscript ||
		strings.TrimSpace(s.SmartTranscript) != "" ||
		(strings.EqualFold(s.TranscriptionMode, "smart") && s.Status == StatusCompleted)
	s.SmartTranscript = ""
}

type SessionDetail struct {
	Session
	Segments []Segment `json:"segments"`
}

// SessionFilter scopes ListSessions to sessions visible to the caller:
// owned by CallerUID, shared with CallerEmail/CallerUID, or legacy (empty OwnerUID) for admins.
type SessionFilter struct {
	CallerUID   string
	CallerEmail string
	IsAdmin     bool
}

// isSharedWith reports whether the session has been explicitly shared with callerEmail or callerUID.
func isSharedWith(session *Session, callerUID, callerEmail string) bool {
	if session == nil || len(session.SharedWith) == 0 {
		return false
	}
	normUID := strings.TrimSpace(callerUID)
	normEmail := strings.ToLower(strings.TrimSpace(callerEmail))
	for _, entry := range session.SharedWith {
		normEntry := strings.ToLower(strings.TrimSpace(entry))
		if normEntry == "" {
			continue
		}
		if normEmail != "" && normEntry == normEmail {
			return true
		}
		if normUID != "" && strings.TrimSpace(entry) == normUID {
			return true
		}
	}
	return false
}

// canReadSession reports whether the caller is allowed to view a session and its transcript/audio.
// Owners have full access, users listed in SharedWith have read-only access, and admins retain
// access to legacy unmigrated sessions (empty OwnerUID) until backfilled.
func canReadSession(session *Session, callerUID, callerEmail string, isAdmin bool) bool {
	callerUID = strings.TrimSpace(callerUID)
	if session == nil || callerUID == "" {
		return false
	}
	if session.OwnerUID == "" {
		if isSharedWith(session, callerUID, callerEmail) {
			return true
		}
		return isAdmin
	}
	if session.OwnerUID == callerUID {
		return true
	}
	return isSharedWith(session, callerUID, callerEmail)
}

// canModifySession reports whether the caller is allowed to mutate, delete, reprocess,
// or manage sharing on a session. Shared viewers are read-only and cannot modify.
func canModifySession(session *Session, callerUID string, isAdmin bool) bool {
	callerUID = strings.TrimSpace(callerUID)
	if session == nil || callerUID == "" {
		return false
	}
	if session.OwnerUID == "" {
		return isAdmin
	}
	return session.OwnerUID == callerUID
}

type Store interface {
	SaveSession(ctx context.Context, session *Session) error
	GetSession(ctx context.Context, id string) (*Session, error)
	ListSessions(ctx context.Context, filter SessionFilter, limit int) ([]*Session, error)
	SaveSegments(ctx context.Context, sessionID string, segments []Segment) error
	GetSegments(ctx context.Context, sessionID string) ([]Segment, error)
	GetSessionDetail(ctx context.Context, id string) (*SessionDetail, error)
	DeleteSession(ctx context.Context, id string) error
	IsAuthorizedUser(ctx context.Context, email string) (bool, error)
	GetAuthorizedUserRole(ctx context.Context, email string) (role string, authorized bool, err error)
	Close() error
}

// MemoryStore provides an in-memory fallback
type MemoryStore struct {
	mu              sync.RWMutex
	sessions        map[string]*Session
	segments        map[string][]Segment
	authorizedUsers map[string]string
	mcpTokens       map[string]*MCPToken
	oauthCodes      map[string]*MCPOAuthCode
	oauthTokens     map[string]*MCPOAuthToken
	oauthClients    map[string]*MCPOAuthClient
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		sessions:        make(map[string]*Session),
		segments:        make(map[string][]Segment),
		authorizedUsers: make(map[string]string),
		mcpTokens:       make(map[string]*MCPToken),
		oauthCodes:      make(map[string]*MCPOAuthCode),
		oauthTokens:     make(map[string]*MCPOAuthToken),
		oauthClients:    make(map[string]*MCPOAuthClient),
	}
}

// SetAuthorizedUser adds or removes an email from the in-memory allowlist (fail-closed by default).
func (m *MemoryStore) SetAuthorizedUser(email string, authorized bool) {
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.authorizedUsers == nil {
		m.authorizedUsers = make(map[string]string)
	}
	if authorized {
		if _, exists := m.authorizedUsers[email]; !exists {
			m.authorizedUsers[email] = "member"
		}
	} else {
		delete(m.authorizedUsers, email)
	}
}

// SetUserRole authorizes an email in MemoryStore with a specific role (e.g. "admin" or "member").
func (m *MemoryStore) SetUserRole(email, role string) {
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" {
		return
	}
	role = strings.ToLower(strings.TrimSpace(role))
	if role == "" {
		role = "member"
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.authorizedUsers == nil {
		m.authorizedUsers = make(map[string]string)
	}
	m.authorizedUsers[email] = role
}

func cloneSession(s *Session) *Session {
	clone := *s
	if s.SharedWith != nil {
		clone.SharedWith = slices.Clone(s.SharedWith)
	}
	if s.DuplicateDismissedIDs != nil {
		clone.DuplicateDismissedIDs = slices.Clone(s.DuplicateDismissedIDs)
	}
	if s.SpeakerLabels != nil {
		clone.SpeakerLabels = maps.Clone(s.SpeakerLabels)
	}
	if s.UserSpeakerID != nil {
		uid := *s.UserSpeakerID
		clone.UserSpeakerID = &uid
	}
	return &clone
}

func (m *MemoryStore) SaveSession(_ context.Context, s *Session) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := time.Now().UTC()
	if s.CreatedAt.IsZero() {
		s.CreatedAt = now
	}
	s.UpdatedAt = now
	s.HasSmartTranscript = strings.TrimSpace(s.SmartTranscript) != ""
	m.sessions[s.ID] = cloneSession(s)
	return nil
}

func (m *MemoryStore) GetSession(_ context.Context, id string) (*Session, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	s, ok := m.sessions[id]
	if !ok {
		return nil, fmt.Errorf("%w: %s", ErrSessionNotFound, id)
	}
	clone := cloneSession(s)
	clone.HasAudio = clone.AudioURL != ""
	clone.HasSmartTranscript = strings.TrimSpace(clone.SmartTranscript) != ""
	return clone, nil
}

func (m *MemoryStore) ListSessions(_ context.Context, filter SessionFilter, limit int) ([]*Session, error) {
	if strings.TrimSpace(filter.CallerUID) == "" {
		return []*Session{}, nil
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	list := make([]*Session, 0, len(m.sessions))
	for _, s := range m.sessions {
		if !canReadSession(s, filter.CallerUID, filter.CallerEmail, filter.IsAdmin) {
			continue
		}
		clone := cloneSession(s)
		populateListSessionFlags(clone)
		list = append(list, clone)
	}
	// Sort newest first
	for i := 0; i < len(list); i++ {
		for j := i + 1; j < len(list); j++ {
			if list[i].CreatedAt.Before(list[j].CreatedAt) {
				list[i], list[j] = list[j], list[i]
			}
		}
	}
	if limit > 0 && len(list) > limit {
		list = list[:limit]
	}
	return list, nil
}

func (m *MemoryStore) SaveSegments(_ context.Context, sessionID string, segs []Segment) error {
	if len(segs) > maxSegmentsPerSession {
		return fmt.Errorf("%w: %d exceeds maximum of %d", ErrTooManySegments, len(segs), maxSegmentsPerSession)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	copied := make([]Segment, len(segs))
	copy(copied, segs)
	m.segments[sessionID] = copied
	return nil
}

func (m *MemoryStore) GetSegments(_ context.Context, sessionID string) ([]Segment, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	segs, ok := m.segments[sessionID]
	if !ok {
		return []Segment{}, nil
	}
	copied := make([]Segment, len(segs))
	copy(copied, segs)
	return copied, nil
}

// ApplySpeakerLabels returns a copy of segments with session-level speaker_labels
// and user_speaker_id dynamically applied, keeping stored raw segments reversible.
func ApplySpeakerLabels(session *Session, segments []Segment) []Segment {
	resolved := make([]Segment, len(segments))
	copy(resolved, segments)
	if session == nil {
		return resolved
	}
	for i := range resolved {
		if len(session.SpeakerLabels) > 0 {
			if label := strings.TrimSpace(session.SpeakerLabels[strconv.Itoa(resolved[i].SpeakerID)]); label != "" {
				resolved[i].Speaker = label
			}
		}
		if session.UserSpeakerID != nil {
			resolved[i].IsUser = (resolved[i].SpeakerID == *session.UserSpeakerID)
		}
	}
	return resolved
}

func (m *MemoryStore) GetSessionDetail(ctx context.Context, id string) (*SessionDetail, error) {
	session, err := m.GetSession(ctx, id)
	if err != nil {
		return nil, err
	}
	segments, err := m.GetSegments(ctx, id)
	if err != nil {
		return nil, err
	}
	return &SessionDetail{
		Session:  *session,
		Segments: ApplySpeakerLabels(session, segments),
	}, nil
}

func (m *MemoryStore) DeleteSession(_ context.Context, id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.sessions, id)
	delete(m.segments, id)
	return nil
}

func (m *MemoryStore) IsAuthorizedUser(ctx context.Context, email string) (bool, error) {
	_, authorized, err := m.GetAuthorizedUserRole(ctx, email)
	return authorized, err
}

func (m *MemoryStore) GetAuthorizedUserRole(_ context.Context, email string) (string, bool, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" {
		return "", false, nil
	}
	m.mu.RLock()
	role, ok := m.authorizedUsers[email]
	m.mu.RUnlock()
	if !ok {
		return "", false, nil
	}
	if role == "" {
		role = "member"
	}
	return role, true, nil
}

func (m *MemoryStore) Close() error {
	return nil
}

// FirestoreStore provides Google Cloud Firestore persistence
type FirestoreStore struct {
	client *firestore.Client
}

func NewFirestoreStore(ctx context.Context, projectID, database string) (*FirestoreStore, error) {
	if database != "" && database != "(default)" {
		client, err := firestore.NewClientWithDatabase(ctx, projectID, database)
		if err != nil {
			return nil, fmt.Errorf("failed to create firestore client: %w", err)
		}
		return &FirestoreStore{client: client}, nil
	}
	client, err := firestore.NewClient(ctx, projectID)
	if err != nil {
		return nil, fmt.Errorf("failed to create firestore client: %w", err)
	}
	return &FirestoreStore{client: client}, nil
}

func (f *FirestoreStore) SaveSession(ctx context.Context, s *Session) error {
	now := time.Now().UTC()
	if s.CreatedAt.IsZero() {
		s.CreatedAt = now
	}
	s.UpdatedAt = now
	s.HasSmartTranscript = strings.TrimSpace(s.SmartTranscript) != ""
	_, err := f.client.Collection("omi_sessions").Doc(s.ID).Set(ctx, s)
	if err != nil {
		return fmt.Errorf("failed to save session to firestore: %w", err)
	}
	return nil
}

func (f *FirestoreStore) GetSession(ctx context.Context, id string) (*Session, error) {
	doc, err := f.client.Collection("omi_sessions").Doc(id).Get(ctx)
	if err != nil {
		if status.Code(err) == codes.NotFound {
			return nil, fmt.Errorf("%w: %s: %w", ErrSessionNotFound, id, err)
		}
		return nil, fmt.Errorf("failed to get session %s from firestore: %w", id, err)
	}
	var session Session
	if err := doc.DataTo(&session); err != nil {
		return nil, fmt.Errorf("failed to parse session %s: %w", id, err)
	}
	session.HasAudio = session.AudioURL != ""
	session.HasSmartTranscript = strings.TrimSpace(session.SmartTranscript) != ""
	return &session, nil
}

// buildSessionShareKeys returns the non-empty, deduplicated lookup keys for the
// shared_with array-contains-any query: normalized lowercase email and trimmed UID.
func buildSessionShareKeys(callerUID, callerEmail string) []string {
	normUID := strings.TrimSpace(callerUID)
	normEmail := strings.ToLower(strings.TrimSpace(callerEmail))
	keys := make([]string, 0, 2)
	if normEmail != "" {
		keys = append(keys, normEmail)
	}
	if normUID != "" && normUID != normEmail {
		keys = append(keys, normUID)
	}
	return keys
}

func grpcStatusCode(err error) (codes.Code, bool) {
	var grpcStatus interface{ GRPCStatus() *status.Status }
	if errors.As(err, &grpcStatus) {
		return grpcStatus.GRPCStatus().Code(), true
	}
	return codes.OK, false
}

func isCanceledErr(err error) bool {
	if errors.Is(err, context.Canceled) {
		return true
	}
	code, ok := grpcStatusCode(err)
	return ok && code == codes.Canceled
}

func isFailedPreconditionErr(err error) bool {
	code, ok := grpcStatusCode(err)
	return ok && code == codes.FailedPrecondition
}

func fallbackScanLimit(limit int) int {
	scanLimit := limit * listSessionsFallbackScanMultiplier
	if scanLimit < listSessionsFallbackScanMinDocs {
		scanLimit = listSessionsFallbackScanMinDocs
	}
	if scanLimit > listSessionsFallbackScanMaxDocs {
		scanLimit = listSessionsFallbackScanMaxDocs
	}
	if scanLimit < limit {
		scanLimit = limit
	}
	return scanLimit
}

type sessionBranchFetcher func(ctx context.Context) ([]*Session, error)

// listSessionsParallel executes bounded session branch queries concurrently,
// canceling sibling queries on the first error, then merges, deduplicates by
// Session.ID, enforces canReadSession as defense-in-depth, populates derived
// flags, sorts by CreatedAt descending (with ID tie-breaking), and truncates to limit.
func listSessionsParallel(
	ctx context.Context,
	filter SessionFilter,
	limit int,
	branches []sessionBranchFetcher,
) ([]*Session, error) {
	if strings.TrimSpace(filter.CallerUID) == "" {
		return []*Session{}, nil
	}
	if limit <= 0 {
		limit = 50
	}
	if len(branches) == 0 {
		return []*Session{}, nil
	}

	childCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	results := make([][]*Session, len(branches))
	errs := make([]error, len(branches))

	var wg sync.WaitGroup
	wg.Add(len(branches))
	for i, fetch := range branches {
		go func(idx int, fn sessionBranchFetcher) {
			defer wg.Done()
			if fn == nil {
				return
			}
			sessions, err := fn(childCtx)
			if err != nil {
				errs[idx] = err
				cancel()
				return
			}
			results[idx] = sessions
		}(i, fetch)
	}
	wg.Wait()

	var firstErr error
	for _, err := range errs {
		if err == nil {
			continue
		}
		if !isCanceledErr(err) {
			return nil, err
		}
		if firstErr == nil {
			firstErr = err
		}
	}
	if firstErr != nil {
		return nil, firstErr
	}

	seen := make(map[string]struct{}, limit)
	merged := make([]*Session, 0, limit)
	for _, branchSessions := range results {
		for _, s := range branchSessions {
			if s == nil {
				continue
			}
			if !canReadSession(s, filter.CallerUID, filter.CallerEmail, filter.IsAdmin) {
				continue
			}
			if s.ID != "" {
				if _, dup := seen[s.ID]; dup {
					continue
				}
				seen[s.ID] = struct{}{}
			}
			populateListSessionFlags(s)
			merged = append(merged, s)
		}
	}

	slices.SortFunc(merged, func(a, b *Session) int {
		if a.CreatedAt.After(b.CreatedAt) {
			return -1
		}
		if a.CreatedAt.Before(b.CreatedAt) {
			return 1
		}
		return strings.Compare(a.ID, b.ID)
	})

	if len(merged) > limit {
		merged = merged[:limit]
	}
	return merged, nil
}

func (f *FirestoreStore) fetchSessionQuery(ctx context.Context, q firestore.Query) ([]*Session, error) {
	iter := q.Documents(ctx)
	defer iter.Stop()

	var sessions []*Session
	for {
		doc, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("error iterating sessions: %w", err)
		}
		var s Session
		if err := doc.DataTo(&s); err != nil {
			continue
		}
		if s.ID == "" && doc.Ref != nil {
			s.ID = doc.Ref.ID
		}
		sessions = append(sessions, &s)
	}
	return sessions, nil
}

// listSessionsFallbackScan performs a bounded single-field created_at DESC scan
// (using Firestore's automatic single-field index) and filters in-process with
// canReadSession. Used only as a zero-downtime fallback when composite indexes
// are missing or CREATING (codes.FailedPrecondition).
func (f *FirestoreStore) listSessionsFallbackScan(ctx context.Context, filter SessionFilter, limit int) ([]*Session, error) {
	scanLimit := fallbackScanLimit(limit)
	iter := f.client.Collection("omi_sessions").
		OrderBy("created_at", firestore.Desc).
		Select(sessionListProjectionFields...).
		Limit(scanLimit).
		Documents(ctx)
	defer iter.Stop()

	sessions := make([]*Session, 0, limit)
	for {
		doc, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("error iterating sessions (fallback scan): %w", err)
		}
		var s Session
		if err := doc.DataTo(&s); err != nil {
			continue
		}
		if s.ID == "" && doc.Ref != nil {
			s.ID = doc.Ref.ID
		}
		if !canReadSession(&s, filter.CallerUID, filter.CallerEmail, filter.IsAdmin) {
			continue
		}
		populateListSessionFlags(&s)
		sessions = append(sessions, &s)
		if len(sessions) >= limit {
			break
		}
	}
	return sessions, nil
}

func (f *FirestoreStore) ListSessions(ctx context.Context, filter SessionFilter, limit int) ([]*Session, error) {
	normUID := strings.TrimSpace(filter.CallerUID)
	if normUID == "" {
		return []*Session{}, nil
	}
	if limit <= 0 {
		limit = 50
	}

	col := f.client.Collection("omi_sessions")
	branches := make([]sessionBranchFetcher, 0, 3)

	// Owned sessions: uses (owner_uid ASC, created_at DESC) composite index.
	ownedQuery := col.Where("owner_uid", "==", normUID).
		OrderBy("created_at", firestore.Desc).
		Select(sessionListProjectionFields...).
		Limit(limit)
	branches = append(branches, func(ctx context.Context) ([]*Session, error) {
		return f.fetchSessionQuery(ctx, ownedQuery)
	})

	// Shared sessions: uses (shared_with CONTAINS, created_at DESC) composite index.
	if shareKeys := buildSessionShareKeys(normUID, filter.CallerEmail); len(shareKeys) > 0 {
		sharedQuery := col.Where("shared_with", "array-contains-any", shareKeys).
			OrderBy("created_at", firestore.Desc).
			Select(sessionListProjectionFields...).
			Limit(limit)
		branches = append(branches, func(ctx context.Context) ([]*Session, error) {
			return f.fetchSessionQuery(ctx, sharedQuery)
		})
	}

	// Admin legacy sessions with explicit empty owner_uid: uses (owner_uid ASC, created_at DESC).
	// Legacy documents that omit owner_uid entirely must be backfilled with infra/backfill-owner.sh.
	if filter.IsAdmin {
		legacyQuery := col.Where("owner_uid", "==", "").
			OrderBy("created_at", firestore.Desc).
			Select(sessionListProjectionFields...).
			Limit(limit)
		branches = append(branches, func(ctx context.Context) ([]*Session, error) {
			return f.fetchSessionQuery(ctx, legacyQuery)
		})
	}

	sessions, err := listSessionsParallel(ctx, filter, limit, branches)
	if err != nil && isFailedPreconditionErr(err) {
		log.Printf("[FirestoreStore] WARNING: ListSessions indexed query failed with FailedPrecondition (composite index missing or CREATING — run 'make setup' and verify 'make preflight'); falling back to bounded created_at DESC scan (limit=%d): %v", fallbackScanLimit(limit), err)
		return f.listSessionsFallbackScan(ctx, filter, limit)
	}
	return sessions, err
}

func (f *FirestoreStore) SaveSegments(ctx context.Context, sessionID string, segs []Segment) error {
	if len(segs) > maxSegmentsPerSession {
		return fmt.Errorf("%w: %d exceeds maximum of %d", ErrTooManySegments, len(segs), maxSegmentsPerSession)
	}
	if len(segs) == 0 {
		return nil
	}
	col := f.client.Collection("omi_sessions").Doc(sessionID).Collection("segments")
	bw := f.client.BulkWriter(ctx)
	jobs := make([]*firestore.BulkWriterJob, 0, len(segs))
	for i, seg := range segs {
		docRef := col.Doc(fmt.Sprintf("%05d", i))
		job, err := bw.Set(docRef, seg)
		if err != nil {
			bw.End()
			return fmt.Errorf("failed to enqueue segment %d write: %w", i, err)
		}
		jobs = append(jobs, job)
	}
	bw.End()
	for i, job := range jobs {
		if _, err := job.Results(); err != nil {
			return fmt.Errorf("failed to commit segment %d write: %w", i, err)
		}
	}
	return nil
}

func (f *FirestoreStore) GetSegments(ctx context.Context, sessionID string) ([]Segment, error) {
	iter := f.client.Collection("omi_sessions").Doc(sessionID).Collection("segments").
		OrderBy("start", firestore.Asc).
		Documents(ctx)
	defer iter.Stop()

	var segments []Segment
	for {
		doc, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("error iterating segments: %w", err)
		}
		var seg Segment
		if err := doc.DataTo(&seg); err != nil {
			continue
		}
		segments = append(segments, seg)
	}
	return segments, nil
}

// loadSessionDetail fetches session metadata and segments concurrently, canceling
// the sibling read on error and preserving sessionErr precedence over segmentsErr.
func loadSessionDetail(
	ctx context.Context,
	id string,
	getSession func(context.Context, string) (*Session, error),
	getSegments func(context.Context, string) ([]Segment, error),
) (*SessionDetail, error) {
	childCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	var (
		session     *Session
		sessionErr  error
		segments    []Segment
		segmentsErr error
		wg          sync.WaitGroup
	)
	wg.Add(2)
	go func() {
		defer wg.Done()
		session, sessionErr = getSession(childCtx, id)
		if sessionErr != nil {
			cancel()
		}
	}()
	go func() {
		defer wg.Done()
		segments, segmentsErr = getSegments(childCtx, id)
		if segmentsErr != nil {
			cancel()
		}
	}()
	wg.Wait()

	if sessionErr != nil && (segmentsErr == nil || !errors.Is(sessionErr, context.Canceled) || errors.Is(segmentsErr, context.Canceled)) {
		return nil, sessionErr
	}
	if segmentsErr != nil {
		return nil, segmentsErr
	}
	return &SessionDetail{
		Session:  *session,
		Segments: ApplySpeakerLabels(session, segments),
	}, nil
}

func (f *FirestoreStore) GetSessionDetail(ctx context.Context, id string) (*SessionDetail, error) {
	return loadSessionDetail(ctx, id, f.GetSession, f.GetSegments)
}

func (f *FirestoreStore) DeleteSession(ctx context.Context, id string) error {
	docRef := f.client.Collection("omi_sessions").Doc(id)
	// Delete segments subcollection first and verify all segment deletes succeed
	// before deleting the parent session document. If a segment delete fails,
	// leaving the parent document intact allows retrying DELETE /api/sessions/{id}
	// instead of returning 404 and leaving orphaned segment documents permanently.
	iter := docRef.Collection("segments").DocumentRefs(ctx)
	var bw *firestore.BulkWriter
	var segJobs []*firestore.BulkWriterJob
	for {
		segRef, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			if bw != nil {
				bw.End()
			}
			return fmt.Errorf("error listing segments for delete: %w", err)
		}
		if bw == nil {
			bw = f.client.BulkWriter(ctx)
		}
		job, err := bw.Delete(segRef)
		if err != nil {
			bw.End()
			return fmt.Errorf("failed to enqueue segment delete: %w", err)
		}
		segJobs = append(segJobs, job)
	}
	if bw != nil {
		bw.End()
		for _, job := range segJobs {
			if _, err := job.Results(); err != nil {
				return fmt.Errorf("failed to delete segment doc: %w", err)
			}
		}
	}
	if _, err := docRef.Delete(ctx); err != nil {
		return fmt.Errorf("failed to delete session %s: %w", id, err)
	}
	return nil
}

func (f *FirestoreStore) IsAuthorizedUser(ctx context.Context, email string) (bool, error) {
	_, authorized, err := f.GetAuthorizedUserRole(ctx, email)
	return authorized, err
}

func (f *FirestoreStore) GetAuthorizedUserRole(ctx context.Context, email string) (string, bool, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" {
		return "", false, nil
	}
	doc, err := f.client.Collection("authorized_users").Doc(email).Get(ctx)
	if err != nil {
		if status.Code(err) == codes.NotFound {
			return "", false, nil
		}
		return "", false, fmt.Errorf("failed to query authorized_users: %w", err)
	}
	if !doc.Exists() {
		return "", false, nil
	}
	role := "member"
	if data := doc.Data(); data != nil {
		if r, ok := data["role"].(string); ok && strings.TrimSpace(r) != "" {
			role = strings.ToLower(strings.TrimSpace(r))
		}
	}
	return role, true, nil
}

func (f *FirestoreStore) Close() error {
	return f.client.Close()
}

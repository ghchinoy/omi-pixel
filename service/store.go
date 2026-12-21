package main

import (
	"context"
	"errors"
	"fmt"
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

func isCanceledErr(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, context.Canceled) {
		return true
	}
	var grpcErr interface{ GRPCStatus() *status.Status }
	if errors.As(err, &grpcErr) && grpcErr.GRPCStatus().Code() == codes.Canceled {
		return true
	}
	return status.Code(err) == codes.Canceled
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
	Language              string            `json:"language" firestore:"language"`
	TranscriptionMode     string            `json:"transcription_mode,omitempty" firestore:"transcription_mode,omitempty"`
	SmartTranscript       string            `json:"smart_transcript,omitempty" firestore:"smart_transcript,omitempty"`
	HasSmartTranscript    bool              `json:"has_smart_transcript" firestore:"-"`
	DurationSeconds       float64           `json:"duration_seconds" firestore:"duration_seconds"`
	StartedAt             time.Time         `json:"started_at" firestore:"started_at"`
	FinishedAt            *time.Time        `json:"finished_at,omitempty" firestore:"finished_at,omitempty"`
	CreatedAt             time.Time         `json:"created_at" firestore:"created_at"`
	UpdatedAt             time.Time         `json:"updated_at" firestore:"updated_at"`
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
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		sessions:        make(map[string]*Session),
		segments:        make(map[string][]Segment),
		authorizedUsers: make(map[string]string),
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
		clone.HasAudio = clone.AudioURL != ""
		clone.HasSmartTranscript = strings.TrimSpace(clone.SmartTranscript) != ""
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

func (f *FirestoreStore) ListSessions(ctx context.Context, filter SessionFilter, limit int) ([]*Session, error) {
	if strings.TrimSpace(filter.CallerUID) == "" {
		return []*Session{}, nil
	}
	if limit <= 0 {
		limit = 50
	}
	// Query by created_at DESC (automatic single-field index — no composite index required,
	// avoiding FAILED_PRECONDITION on rollout) and filter in-process so owned sessions,
	// shared sessions, and legacy unmigrated sessions (for admins) are all returned seamlessly.
	iter := f.client.Collection("omi_sessions").
		OrderBy("created_at", firestore.Desc).
		Documents(ctx)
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
		if !canReadSession(&s, filter.CallerUID, filter.CallerEmail, filter.IsAdmin) {
			continue
		}
		s.HasAudio = s.AudioURL != ""
		s.HasSmartTranscript = strings.TrimSpace(s.SmartTranscript) != ""
		sessions = append(sessions, &s)
		if len(sessions) >= limit {
			break
		}
	}
	return sessions, nil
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

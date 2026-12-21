package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"cloud.google.com/go/firestore"
	"cloud.google.com/go/firestore/apiv1/firestorepb"
	"google.golang.org/api/option"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func TestBuildSessionShareKeys(t *testing.T) {
	tests := []struct {
		name        string
		callerUID   string
		callerEmail string
		want        []string
	}{
		{
			name:        "email_and_uid_normalized",
			callerUID:   "  uid-alice  ",
			callerEmail: "  Alice@Example.COM ",
			want:        []string{"alice@example.com", "uid-alice"},
		},
		{
			name:        "uid_only",
			callerUID:   "uid-bob",
			callerEmail: "   ",
			want:        []string{"uid-bob"},
		},
		{
			name:        "deduplicated_when_equal",
			callerUID:   "alice@example.com",
			callerEmail: "ALICE@EXAMPLE.COM",
			want:        []string{"alice@example.com"},
		},
		{
			name:        "both_blank",
			callerUID:   " ",
			callerEmail: "",
			want:        []string{},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := buildSessionShareKeys(tc.callerUID, tc.callerEmail)
			if !slices.Equal(got, tc.want) {
				t.Errorf("buildSessionShareKeys(%q, %q) = %v, want %v", tc.callerUID, tc.callerEmail, got, tc.want)
			}
		})
	}
}

func TestListSessionsParallel(t *testing.T) {
	baseTime := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)

	t.Run("deduplication_ordering_tiebreaking_flags_and_truncation", func(t *testing.T) {
		filter := SessionFilter{
			CallerUID:   "uid-alice",
			CallerEmail: "alice@example.com",
		}
		owned := func(_ context.Context) ([]*Session, error) {
			return []*Session{
				{
					ID:              "sess-tie-b",
					OwnerUID:        "uid-alice",
					CreatedAt:       baseTime.Add(3 * time.Minute),
					AudioURL:        "gs://bucket/sess-tie-b/audio.wav",
					SmartTranscript: "  clean text  ",
				},
				{
					ID:        "sess-dup",
					OwnerUID:  "uid-alice",
					SharedWith: []string{"alice@example.com"},
					CreatedAt: baseTime.Add(5 * time.Minute),
				},
				{
					ID:        "sess-old",
					OwnerUID:  "uid-alice",
					CreatedAt: baseTime.Add(1 * time.Minute),
				},
			}, nil
		}
		shared := func(_ context.Context) ([]*Session, error) {
			return []*Session{
				{
					ID:         "sess-dup",
					OwnerUID:   "uid-alice",
					SharedWith: []string{"alice@example.com"},
					CreatedAt:  baseTime.Add(5 * time.Minute),
				},
				{
					ID:         "sess-tie-a",
					OwnerUID:   "uid-bob",
					SharedWith: []string{"alice@example.com"},
					CreatedAt:  baseTime.Add(3 * time.Minute),
				},
				{
					ID:         "sess-newest",
					OwnerUID:   "uid-bob",
					SharedWith: []string{"uid-alice"},
					CreatedAt:  baseTime.Add(6 * time.Minute),
				},
			}, nil
		}

		got, err := listSessionsParallel(t.Context(), filter, 4, []sessionBranchFetcher{owned, shared})
		if err != nil {
			t.Fatalf("listSessionsParallel error = %v", err)
		}

		wantIDs := []string{"sess-newest", "sess-dup", "sess-tie-a", "sess-tie-b"}
		if len(got) != len(wantIDs) {
			t.Fatalf("len(got) = %d, want %d", len(got), len(wantIDs))
		}
		for i, wantID := range wantIDs {
			if got[i].ID != wantID {
				t.Errorf("got[%d].ID = %q, want %q", i, got[i].ID, wantID)
			}
		}
		if !got[3].HasAudio || !got[3].HasSmartTranscript {
			t.Errorf("sess-tie-b flags: HasAudio=%v HasSmartTranscript=%v, want true/true", got[3].HasAudio, got[3].HasSmartTranscript)
		}
		if got[0].HasAudio || got[0].HasSmartTranscript {
			t.Errorf("sess-newest flags: HasAudio=%v HasSmartTranscript=%v, want false/false", got[0].HasAudio, got[0].HasSmartTranscript)
		}
	})

	t.Run("defense_in_depth_visibility_member_vs_admin", func(t *testing.T) {
		branch := func(_ context.Context) ([]*Session, error) {
			return []*Session{
				{ID: "owned", OwnerUID: "uid-user", CreatedAt: baseTime.Add(3 * time.Minute)},
				{ID: "shared", OwnerUID: "uid-other", SharedWith: []string{"user@example.com"}, CreatedAt: baseTime.Add(2 * time.Minute)},
				{ID: "legacy", OwnerUID: "", CreatedAt: baseTime.Add(1 * time.Minute)},
				{ID: "unauthorized", OwnerUID: "uid-secret", CreatedAt: baseTime.Add(4 * time.Minute)},
			}, nil
		}

		memberGot, err := listSessionsParallel(t.Context(), SessionFilter{
			CallerUID:   "uid-user",
			CallerEmail: "user@example.com",
			IsAdmin:     false,
		}, 10, []sessionBranchFetcher{branch})
		if err != nil {
			t.Fatalf("member listSessionsParallel error = %v", err)
		}
		if len(memberGot) != 2 || memberGot[0].ID != "owned" || memberGot[1].ID != "shared" {
			t.Fatalf("member got = %v, want [owned, shared]", sessionIDs(memberGot))
		}

		adminGot, err := listSessionsParallel(t.Context(), SessionFilter{
			CallerUID:   "uid-user",
			CallerEmail: "user@example.com",
			IsAdmin:     true,
		}, 10, []sessionBranchFetcher{branch})
		if err != nil {
			t.Fatalf("admin listSessionsParallel error = %v", err)
		}
		if len(adminGot) != 3 || adminGot[0].ID != "owned" || adminGot[1].ID != "shared" || adminGot[2].ID != "legacy" {
			t.Fatalf("admin got = %v, want [owned, shared, legacy]", sessionIDs(adminGot))
		}
	})

	t.Run("concurrent_execution_and_sibling_cancellation_on_error", func(t *testing.T) {
		wantErr := errors.New("firestore index building")
		var inFlight, maxInFlight atomic.Int32
		var siblingCanceled atomic.Bool

		slowSibling := func(ctx context.Context) ([]*Session, error) {
			recordMaxAtomic(&maxInFlight, inFlight.Add(1))
			defer inFlight.Add(-1)
			select {
			case <-ctx.Done():
				siblingCanceled.Store(true)
				return nil, fmt.Errorf("error iterating sessions: %w", status.Error(codes.Canceled, "context canceled"))
			case <-time.After(500 * time.Millisecond):
				return nil, nil
			}
		}
		failingBranch := func(ctx context.Context) ([]*Session, error) {
			recordMaxAtomic(&maxInFlight, inFlight.Add(1))
			defer inFlight.Add(-1)
			if err := sleepWithContext(ctx, 15*time.Millisecond); err != nil {
				return nil, err
			}
			return nil, wantErr
		}

		start := time.Now()
		_, err := listSessionsParallel(t.Context(), SessionFilter{CallerUID: "uid-alice"}, 50, []sessionBranchFetcher{
			slowSibling,
			failingBranch,
		})
		elapsed := time.Since(start)

		if !errors.Is(err, wantErr) {
			t.Fatalf("err = %v, want %v", err, wantErr)
		}
		if !siblingCanceled.Load() {
			t.Errorf("expected sibling query context to be canceled immediately on error")
		}
		if maxInFlight.Load() < 2 {
			t.Errorf("maxInFlight = %d, want >= 2 (branches must execute concurrently)", maxInFlight.Load())
		}
		if elapsed > 250*time.Millisecond {
			t.Errorf("elapsed = %v, expected immediate sibling cancellation well under 500ms", elapsed)
		}
	})

	t.Run("blank_caller_uid_skips_all_branches", func(t *testing.T) {
		var called atomic.Int32
		got, err := listSessionsParallel(t.Context(), SessionFilter{CallerUID: "   "}, 50, []sessionBranchFetcher{
			func(_ context.Context) ([]*Session, error) {
				called.Add(1)
				return nil, nil
			},
		})
		if err != nil {
			t.Fatalf("err = %v", err)
		}
		if len(got) != 0 {
			t.Errorf("len(got) = %d, want 0", len(got))
		}
		if called.Load() != 0 {
			t.Errorf("branch calls = %d, want 0", called.Load())
		}
	})
}

func sessionIDs(sessions []*Session) []string {
	ids := make([]string, len(sessions))
	for i, s := range sessions {
		ids[i] = s.ID
	}
	return ids
}

type fakeStoredSession struct {
	session      Session
	explicitEmpty bool // if true and OwnerUID == "", store owner_uid: "" explicitly in Firestore fields
}

type fakeFirestoreServer struct {
	firestorepb.UnimplementedFirestoreServer

	mu             sync.Mutex
	docs           []fakeStoredSession
	byOwner        map[string][]fakeStoredSession
	byShared       map[string][]fakeStoredSession
	queries        []*firestorepb.StructuredQuery
	unfilteredScan bool
	docsRead       int64
	queryErr       func(*firestorepb.StructuredQuery) error
}

func newFakeFirestoreServer(docs []fakeStoredSession) *fakeFirestoreServer {
	sorted := make([]fakeStoredSession, len(docs))
	copy(sorted, docs)
	slices.SortFunc(sorted, func(a, b fakeStoredSession) int {
		if a.session.CreatedAt.After(b.session.CreatedAt) {
			return -1
		}
		if a.session.CreatedAt.Before(b.session.CreatedAt) {
			return 1
		}
		return strings.Compare(a.session.ID, b.session.ID)
	})

	byOwner := make(map[string][]fakeStoredSession)
	byShared := make(map[string][]fakeStoredSession)
	for _, d := range sorted {
		if d.session.OwnerUID != "" || d.explicitEmpty {
			byOwner[d.session.OwnerUID] = append(byOwner[d.session.OwnerUID], d)
		}
		for _, k := range d.session.SharedWith {
			byShared[k] = append(byShared[k], d)
		}
	}
	return &fakeFirestoreServer{
		docs:     sorted,
		byOwner:  byOwner,
		byShared: byShared,
	}
}

func (s *fakeFirestoreServer) resetStats() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.queries = nil
	s.unfilteredScan = false
	s.docsRead = 0
}

func (s *fakeFirestoreServer) stats() (queryCount int, docsRead int64, unfiltered bool, queries []*firestorepb.StructuredQuery) {
	s.mu.Lock()
	defer s.mu.Unlock()
	cp := make([]*firestorepb.StructuredQuery, len(s.queries))
	copy(cp, s.queries)
	return len(s.queries), s.docsRead, s.unfilteredScan, cp
}

func (s *fakeFirestoreServer) setQueryErr(fn func(*firestorepb.StructuredQuery) error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.queryErr = fn
}

func (s *fakeFirestoreServer) RunQuery(req *firestorepb.RunQueryRequest, stream firestorepb.Firestore_RunQueryServer) error {
	sq := req.GetStructuredQuery()

	s.mu.Lock()
	s.queries = append(s.queries, sq)
	if sq.GetWhere() == nil {
		s.unfilteredScan = true
	}
	errFn := s.queryErr
	s.mu.Unlock()

	if errFn != nil {
		if err := errFn(sq); err != nil {
			return err
		}
	}

	var matched []fakeStoredSession
	switch {
	case sq.GetWhere() == nil:
		matched = s.docs
	case sq.GetWhere().GetFieldFilter() != nil:
		ff := sq.GetWhere().GetFieldFilter()
		fieldPath := ff.GetField().GetFieldPath()
		switch ff.GetOp() {
		case firestorepb.StructuredQuery_FieldFilter_EQUAL:
			if fieldPath == "owner_uid" {
				matched = s.byOwner[ff.GetValue().GetStringValue()]
			}
		case firestorepb.StructuredQuery_FieldFilter_ARRAY_CONTAINS_ANY:
			if fieldPath == "shared_with" {
				seen := make(map[string]struct{})
				for _, v := range ff.GetValue().GetArrayValue().GetValues() {
					for _, d := range s.byShared[v.GetStringValue()] {
						if _, dup := seen[d.session.ID]; dup {
							continue
						}
						seen[d.session.ID] = struct{}{}
						matched = append(matched, d)
					}
				}
				slices.SortFunc(matched, func(a, b fakeStoredSession) int {
					if a.session.CreatedAt.After(b.session.CreatedAt) {
						return -1
					}
					if a.session.CreatedAt.Before(b.session.CreatedAt) {
						return 1
					}
					return strings.Compare(a.session.ID, b.session.ID)
				})
			}
		}
	}

	if lim := sq.GetLimit(); lim != nil && int(lim.GetValue()) < len(matched) {
		matched = matched[:int(lim.GetValue())]
	}

	s.mu.Lock()
	s.docsRead += int64(len(matched))
	s.mu.Unlock()

	for _, d := range matched {
		if err := stream.Context().Err(); err != nil {
			return status.FromContextError(err).Err()
		}
		pbDoc := sessionToProtoDoc(req.GetParent(), d)
		if err := stream.Send(&firestorepb.RunQueryResponse{
			Document: pbDoc,
			ReadTime: timestamppb.Now(),
		}); err != nil {
			return err
		}
	}
	return nil
}

func sessionToProtoDoc(parent string, d fakeStoredSession) *firestorepb.Document {
	fields := map[string]*firestorepb.Value{
		"id":         {ValueType: &firestorepb.Value_StringValue{StringValue: d.session.ID}},
		"title":      {ValueType: &firestorepb.Value_StringValue{StringValue: d.session.Title}},
		"created_at": {ValueType: &firestorepb.Value_TimestampValue{TimestampValue: timestamppb.New(d.session.CreatedAt)}},
		"updated_at": {ValueType: &firestorepb.Value_TimestampValue{TimestampValue: timestamppb.New(d.session.UpdatedAt)}},
	}
	if d.session.OwnerUID != "" || d.explicitEmpty {
		fields["owner_uid"] = &firestorepb.Value{ValueType: &firestorepb.Value_StringValue{StringValue: d.session.OwnerUID}}
	}
	if d.session.AudioURL != "" {
		fields["audio_url"] = &firestorepb.Value{ValueType: &firestorepb.Value_StringValue{StringValue: d.session.AudioURL}}
	}
	if d.session.SmartTranscript != "" {
		fields["smart_transcript"] = &firestorepb.Value{ValueType: &firestorepb.Value_StringValue{StringValue: d.session.SmartTranscript}}
	}
	if len(d.session.SharedWith) > 0 {
		arr := make([]*firestorepb.Value, len(d.session.SharedWith))
		for i, v := range d.session.SharedWith {
			arr[i] = &firestorepb.Value{ValueType: &firestorepb.Value_StringValue{StringValue: v}}
		}
		fields["shared_with"] = &firestorepb.Value{ValueType: &firestorepb.Value_ArrayValue{
			ArrayValue: &firestorepb.ArrayValue{Values: arr},
		}}
	}
	nowTS := timestamppb.New(d.session.CreatedAt)
	return &firestorepb.Document{
		Name:       fmt.Sprintf("%s/omi_sessions/%s", parent, d.session.ID),
		Fields:     fields,
		CreateTime: nowTS,
		UpdateTime: nowTS,
	}
}

func newFakeFirestoreStore(tb testing.TB, docs []fakeStoredSession) (*FirestoreStore, *fakeFirestoreServer) {
	tb.Helper()

	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		tb.Fatalf("net.Listen failed: %v", err)
	}
	srv := grpc.NewServer()
	fake := newFakeFirestoreServer(docs)
	firestorepb.RegisterFirestoreServer(srv, fake)
	go func() { _ = srv.Serve(lis) }()

	conn, err := grpc.NewClient(lis.Addr().String(), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		srv.Stop()
		_ = lis.Close()
		tb.Fatalf("grpc.NewClient failed: %v", err)
	}

	client, err := firestore.NewClient(
		context.Background(),
		"test-project",
		option.WithGRPCConn(conn),
		option.WithoutAuthentication(),
	)
	if err != nil {
		_ = conn.Close()
		srv.Stop()
		_ = lis.Close()
		tb.Fatalf("firestore.NewClient failed: %v", err)
	}

	tb.Cleanup(func() {
		_ = client.Close()
		_ = conn.Close()
		srv.Stop()
		_ = lis.Close()
	})

	return &FirestoreStore{client: client}, fake
}

func TestFirestoreStoreListSessions_BoundedIndexedQueries(t *testing.T) {
	baseTime := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	docs := []fakeStoredSession{
		{session: Session{ID: "owned-1", OwnerUID: "uid-alice", CreatedAt: baseTime.Add(5 * time.Minute), AudioURL: "gs://b/1.wav"}},
		{session: Session{ID: "owned-and-shared", OwnerUID: "uid-alice", SharedWith: []string{"alice@example.com"}, CreatedAt: baseTime.Add(4 * time.Minute)}},
		{session: Session{ID: "shared-email", OwnerUID: "uid-bob", SharedWith: []string{"alice@example.com"}, CreatedAt: baseTime.Add(6 * time.Minute), SmartTranscript: "smart"}},
		{session: Session{ID: "shared-uid", OwnerUID: "uid-bob", SharedWith: []string{"uid-alice"}, CreatedAt: baseTime.Add(3 * time.Minute)}},
		{session: Session{ID: "legacy-explicit-empty", OwnerUID: "", CreatedAt: baseTime.Add(2 * time.Minute)}, explicitEmpty: true},
		{session: Session{ID: "other-user", OwnerUID: "uid-charlie", CreatedAt: baseTime.Add(10 * time.Minute)}},
	}

	store, fake := newFakeFirestoreStore(t, docs)

	t.Run("member_runs_two_bounded_indexed_queries", func(t *testing.T) {
		fake.resetStats()
		got, err := store.ListSessions(t.Context(), SessionFilter{
			CallerUID:   "uid-alice",
			CallerEmail: "Alice@Example.com",
			IsAdmin:     false,
		}, 10)
		if err != nil {
			t.Fatalf("ListSessions error = %v", err)
		}

		qCount, docsRead, unfiltered, queries := fake.stats()
		if unfiltered {
			t.Fatalf("detected unfiltered collection scan in FirestoreStore.ListSessions")
		}
		if qCount != 2 {
			t.Fatalf("query count = %d, want 2 (owned + shared)", qCount)
		}
		if docsRead > 2*10 {
			t.Errorf("docsRead = %d, want <= %d", docsRead, 2*10)
		}
		for i, q := range queries {
			if q.GetWhere() == nil {
				t.Errorf("query[%d] missing Where filter", i)
			}
			if q.GetLimit() == nil || q.GetLimit().GetValue() != 10 {
				t.Errorf("query[%d] limit = %v, want 10", i, q.GetLimit())
			}
			if len(q.GetOrderBy()) == 0 || q.GetOrderBy()[0].GetField().GetFieldPath() != "created_at" ||
				q.GetOrderBy()[0].GetDirection() != firestorepb.StructuredQuery_DESCENDING {
				t.Errorf("query[%d] orderBy = %v, want created_at DESCENDING", i, q.GetOrderBy())
			}
		}

		wantIDs := []string{"shared-email", "owned-1", "owned-and-shared", "shared-uid"}
		if gotIDs := sessionIDs(got); !slices.Equal(gotIDs, wantIDs) {
			t.Fatalf("member sessions = %v, want %v", gotIDs, wantIDs)
		}
		if !got[0].HasSmartTranscript || !got[1].HasAudio {
			t.Errorf("expected HasSmartTranscript on shared-email and HasAudio on owned-1")
		}
	})

	t.Run("admin_runs_three_bounded_indexed_queries_including_legacy", func(t *testing.T) {
		fake.resetStats()
		got, err := store.ListSessions(t.Context(), SessionFilter{
			CallerUID:   "uid-alice",
			CallerEmail: "alice@example.com",
			IsAdmin:     true,
		}, 10)
		if err != nil {
			t.Fatalf("ListSessions error = %v", err)
		}

		qCount, docsRead, unfiltered, queries := fake.stats()
		if unfiltered {
			t.Fatalf("detected unfiltered collection scan in FirestoreStore.ListSessions")
		}
		if qCount != 3 {
			t.Fatalf("query count = %d, want 3 (owned + shared + admin legacy)", qCount)
		}
		if docsRead > 3*10 {
			t.Errorf("docsRead = %d, want <= %d", docsRead, 3*10)
		}
		for i, q := range queries {
			if q.GetWhere() == nil || q.GetLimit() == nil || q.GetLimit().GetValue() != 10 {
				t.Errorf("query[%d] must be server-filtered and limited to 10", i)
			}
		}

		wantIDs := []string{"shared-email", "owned-1", "owned-and-shared", "shared-uid", "legacy-explicit-empty"}
		if gotIDs := sessionIDs(got); !slices.Equal(gotIDs, wantIDs) {
			t.Fatalf("admin sessions = %v, want %v", gotIDs, wantIDs)
		}
	})

	t.Run("blank_caller_uid_issues_zero_queries", func(t *testing.T) {
		fake.resetStats()
		got, err := store.ListSessions(t.Context(), SessionFilter{CallerUID: "  "}, 10)
		if err != nil {
			t.Fatalf("ListSessions error = %v", err)
		}
		if len(got) != 0 {
			t.Errorf("len(got) = %d, want 0", len(got))
		}
		qCount, docsRead, _, _ := fake.stats()
		if qCount != 0 || docsRead != 0 {
			t.Errorf("expected 0 queries and 0 docsRead for blank CallerUID, got queries=%d docsRead=%d", qCount, docsRead)
		}
	})
}

func TestFirestoreStoreListSessions_FailedPreconditionFallback(t *testing.T) {
	baseTime := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	docs := []fakeStoredSession{
		{session: Session{ID: "owned-1", OwnerUID: "uid-alice", CreatedAt: baseTime.Add(5 * time.Minute), AudioURL: "gs://b/1.wav"}},
		{session: Session{ID: "shared-email", OwnerUID: "uid-bob", SharedWith: []string{"alice@example.com"}, CreatedAt: baseTime.Add(6 * time.Minute), SmartTranscript: "smart"}},
		{session: Session{ID: "legacy-omitted", OwnerUID: "", CreatedAt: baseTime.Add(2 * time.Minute)}, explicitEmpty: false},
		{session: Session{ID: "other-user", OwnerUID: "uid-charlie", CreatedAt: baseTime.Add(10 * time.Minute)}},
	}

	store, fake := newFakeFirestoreStore(t, docs)

	failSharedIndex := func(sq *firestorepb.StructuredQuery) error {
		if ff := sq.GetWhere().GetFieldFilter(); ff != nil && ff.GetField().GetFieldPath() == "shared_with" {
			return status.Error(codes.FailedPrecondition, "The query requires an index (CREATING)")
		}
		return nil
	}

	t.Run("falls_back_with_warning_when_shared_with_index_missing", func(t *testing.T) {
		fake.resetStats()
		fake.setQueryErr(failSharedIndex)
		t.Cleanup(func() { fake.setQueryErr(nil) })

		var logBuf bytes.Buffer
		prevOut := log.Writer()
		log.SetOutput(&logBuf)
		t.Cleanup(func() { log.SetOutput(prevOut) })

		got, err := store.ListSessions(t.Context(), SessionFilter{
			CallerUID:   "uid-alice",
			CallerEmail: "alice@example.com",
			IsAdmin:     false,
		}, 10)
		if err != nil {
			t.Fatalf("ListSessions error = %v, want graceful fallback", err)
		}

		wantIDs := []string{"shared-email", "owned-1"}
		if gotIDs := sessionIDs(got); !slices.Equal(gotIDs, wantIDs) {
			t.Fatalf("fallback member sessions = %v, want %v", gotIDs, wantIDs)
		}
		if !got[0].HasSmartTranscript || !got[1].HasAudio {
			t.Errorf("expected HasSmartTranscript on shared-email and HasAudio on owned-1")
		}

		logMsg := logBuf.String()
		if !strings.Contains(logMsg, "WARNING") || !strings.Contains(logMsg, "FailedPrecondition") {
			t.Errorf("expected loud warning log mentioning FailedPrecondition, got %q", logMsg)
		}

		_, _, unfiltered, queries := fake.stats()
		if !unfiltered {
			t.Fatalf("expected fallback scan query to be issued after FailedPrecondition")
		}
		var fallbackQuery *firestorepb.StructuredQuery
		for _, q := range queries {
			if q.GetWhere() == nil {
				fallbackQuery = q
			}
		}
		if fallbackQuery == nil {
			t.Fatalf("fallback query not found in recorded queries")
		}
		wantScanLimit := int32(fallbackScanLimit(10))
		if fallbackQuery.GetLimit() == nil || fallbackQuery.GetLimit().GetValue() != wantScanLimit {
			t.Errorf("fallback query limit = %v, want %d", fallbackQuery.GetLimit(), wantScanLimit)
		}
		if len(fallbackQuery.GetOrderBy()) == 0 ||
			fallbackQuery.GetOrderBy()[0].GetField().GetFieldPath() != "created_at" ||
			fallbackQuery.GetOrderBy()[0].GetDirection() != firestorepb.StructuredQuery_DESCENDING {
			t.Errorf("fallback query orderBy = %v, want created_at DESCENDING", fallbackQuery.GetOrderBy())
		}
	})

	t.Run("admin_fallback_includes_omitted_owner_uid_legacy_docs", func(t *testing.T) {
		fake.resetStats()
		fake.setQueryErr(failSharedIndex)
		t.Cleanup(func() { fake.setQueryErr(nil) })

		var logBuf bytes.Buffer
		prevOut := log.Writer()
		log.SetOutput(&logBuf)
		t.Cleanup(func() { log.SetOutput(prevOut) })

		got, err := store.ListSessions(t.Context(), SessionFilter{
			CallerUID:   "uid-alice",
			CallerEmail: "alice@example.com",
			IsAdmin:     true,
		}, 10)
		if err != nil {
			t.Fatalf("ListSessions error = %v, want graceful fallback", err)
		}

		wantIDs := []string{"shared-email", "owned-1", "legacy-omitted"}
		if gotIDs := sessionIDs(got); !slices.Equal(gotIDs, wantIDs) {
			t.Fatalf("fallback admin sessions = %v, want %v", gotIDs, wantIDs)
		}
	})

	t.Run("non_failed_precondition_error_does_not_fallback", func(t *testing.T) {
		fake.resetStats()
		fake.setQueryErr(func(sq *firestorepb.StructuredQuery) error {
			if ff := sq.GetWhere().GetFieldFilter(); ff != nil && ff.GetField().GetFieldPath() == "shared_with" {
				return status.Error(codes.PermissionDenied, "permission denied")
			}
			return nil
		})
		t.Cleanup(func() { fake.setQueryErr(nil) })

		_, err := store.ListSessions(t.Context(), SessionFilter{
			CallerUID:   "uid-alice",
			CallerEmail: "alice@example.com",
			IsAdmin:     false,
		}, 10)
		if err == nil {
			t.Fatalf("expected error on PermissionDenied, got nil")
		}
		if code, ok := grpcStatusCode(err); !ok || code != codes.PermissionDenied {
			t.Errorf("error code = (%v, %v), want (PermissionDenied, true); err=%v", code, ok, err)
		}
		_, _, unfiltered, _ := fake.stats()
		if unfiltered {
			t.Errorf("must not fall back to unfiltered scan on non-FailedPrecondition errors")
		}
	})

	t.Run("fallback_scan_limit_bounds", func(t *testing.T) {
		tests := []struct {
			limit int
			want  int
		}{
			{10, 500},
			{50, 500},
			{100, 1000},
			{500, 2000},
			{3000, 3000},
		}
		for _, tc := range tests {
			if got := fallbackScanLimit(tc.limit); got != tc.want {
				t.Errorf("fallbackScanLimit(%d) = %d, want %d", tc.limit, got, tc.want)
			}
		}
	})
}

func buildScalingDataset(otherUserCount, ownedCount, sharedCount, legacyCount int) []fakeStoredSession {
	baseTime := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	docs := make([]fakeStoredSession, 0, otherUserCount+ownedCount+sharedCount+legacyCount)

	for i := 0; i < otherUserCount; i++ {
		docs = append(docs, fakeStoredSession{
			session: Session{
				ID:        fmt.Sprintf("other-%05d", i),
				OwnerUID:  fmt.Sprintf("uid-other-%d", i%50),
				CreatedAt: baseTime.Add(time.Duration(100000+i) * time.Second),
			},
		})
	}
	for i := 0; i < ownedCount; i++ {
		docs = append(docs, fakeStoredSession{
			session: Session{
				ID:        fmt.Sprintf("owned-%03d", i),
				OwnerUID:  "uid-alice",
				CreatedAt: baseTime.Add(time.Duration(i) * time.Second),
			},
		})
	}
	for i := 0; i < sharedCount; i++ {
		docs = append(docs, fakeStoredSession{
			session: Session{
				ID:         fmt.Sprintf("shared-%03d", i),
				OwnerUID:   "uid-bob",
				SharedWith: []string{"alice@example.com"},
				CreatedAt:  baseTime.Add(time.Duration(i) * time.Second),
			},
		})
	}
	for i := 0; i < legacyCount; i++ {
		docs = append(docs, fakeStoredSession{
			session: Session{
				ID:        fmt.Sprintf("legacy-%03d", i),
				OwnerUID:  "",
				CreatedAt: baseTime.Add(time.Duration(i) * time.Second),
			},
			explicitEmpty: true,
		})
	}
	return docs
}

func TestFirestoreStoreListSessions_ReadWorkScalesWithLimitNotCollectionSize(t *testing.T) {
	const limit = 10

	runCheck := func(otherUserCount int, isAdmin bool) int64 {
		docs := buildScalingDataset(otherUserCount, 25, 25, 25)
		store, fake := newFakeFirestoreStore(t, docs)
		got, err := store.ListSessions(t.Context(), SessionFilter{
			CallerUID:   "uid-alice",
			CallerEmail: "alice@example.com",
			IsAdmin:     isAdmin,
		}, limit)
		if err != nil {
			t.Fatalf("ListSessions(other=%d, admin=%v) error = %v", otherUserCount, isAdmin, err)
		}
		if len(got) != limit {
			t.Fatalf("len(got) = %d, want %d", len(got), limit)
		}
		_, docsRead, unfiltered, _ := fake.stats()
		if unfiltered {
			t.Fatalf("regression: ListSessions issued an unfiltered collection scan")
		}
		maxAllowed := int64(2 * limit)
		if isAdmin {
			maxAllowed = int64(3 * limit)
		}
		if docsRead > maxAllowed {
			t.Fatalf("docsRead = %d exceeds bound %d (other=%d, admin=%v)", docsRead, maxAllowed, otherUserCount, isAdmin)
		}
		return docsRead
	}

	memberSmall := runCheck(100, false)
	memberLarge := runCheck(2000, false)
	if memberSmall != memberLarge {
		t.Errorf("member docsRead grew with other-user sessions: small=%d, large=%d", memberSmall, memberLarge)
	}

	adminSmall := runCheck(100, true)
	adminLarge := runCheck(2000, true)
	if adminSmall != adminLarge {
		t.Errorf("admin docsRead grew with other-user sessions: small=%d, large=%d", adminSmall, adminLarge)
	}
}

func BenchmarkFirestoreListSessions_Scaling(b *testing.B) {
	for _, otherCount := range []int{100, 1000, 5000} {
		b.Run(fmt.Sprintf("other_sessions_%d", otherCount), func(b *testing.B) {
			docs := buildScalingDataset(otherCount, 60, 60, 20)
			store, fake := newFakeFirestoreStore(b, docs)
			filter := SessionFilter{
				CallerUID:   "uid-alice",
				CallerEmail: "alice@example.com",
				IsAdmin:     false,
			}
			ctx := context.Background()

			fake.resetStats()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				got, err := store.ListSessions(ctx, filter, 50)
				if err != nil {
					b.Fatalf("ListSessions failed: %v", err)
				}
				if len(got) != 50 {
					b.Fatalf("len(got) = %d, want 50", len(got))
				}
			}
			b.StopTimer()

			_, docsRead, unfiltered, _ := fake.stats()
			if unfiltered {
				b.Fatalf("regression: unfiltered collection scan detected")
			}
			b.ReportMetric(float64(docsRead)/float64(b.N), "docs_read/op")
		})
	}
}

package main

import (
	"context"
	"fmt"
	"net"
	"reflect"
	"slices"
	"strings"
	"sync"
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

func TestSessionListProjectionFieldsMatchesSessionStruct(t *testing.T) {
	sessionType := reflect.TypeOf(Session{})

	var expectedPersisted []string
	var sawHasSmartTranscript bool
	var sawSmartTranscript bool

	for i := 0; i < sessionType.NumField(); i++ {
		field := sessionType.Field(i)
		if !field.IsExported() {
			continue
		}
		tag := field.Tag.Get("firestore")
		if tag == "-" {
			if field.Name == "HasSmartTranscript" {
				t.Fatalf("Session.HasSmartTranscript must be persisted (firestore:\"has_smart_transcript,omitempty\"), not firestore:\"-\"")
			}
			continue
		}
		name := strings.Split(tag, ",")[0]
		if name == "" {
			name = field.Name
		}
		switch field.Name {
		case "SmartTranscript":
			sawSmartTranscript = true
			if name != "smart_transcript" {
				t.Fatalf("Session.SmartTranscript firestore field = %q, want %q", name, "smart_transcript")
			}
			continue
		case "HasSmartTranscript":
			sawHasSmartTranscript = true
			if name != "has_smart_transcript" {
				t.Fatalf("Session.HasSmartTranscript firestore field = %q, want %q", name, "has_smart_transcript")
			}
		}
		expectedPersisted = append(expectedPersisted, name)
	}

	if !sawSmartTranscript {
		t.Fatal("Session struct missing SmartTranscript field")
	}
	if !sawHasSmartTranscript {
		t.Fatal("Session struct missing HasSmartTranscript field")
	}

	seen := make(map[string]struct{}, len(sessionListProjectionFields))
	got := make([]string, 0, len(sessionListProjectionFields))
	for _, fieldPath := range sessionListProjectionFields {
		if fieldPath == "smart_transcript" {
			t.Fatal("sessionListProjectionFields must NOT include \"smart_transcript\"")
		}
		if _, dup := seen[fieldPath]; dup {
			t.Errorf("duplicate field %q in sessionListProjectionFields", fieldPath)
		}
		seen[fieldPath] = struct{}{}
		got = append(got, fieldPath)
	}

	slices.Sort(expectedPersisted)
	slices.Sort(got)

	if !slices.Equal(got, expectedPersisted) {
		var missing, extra []string
		for _, want := range expectedPersisted {
			if !slices.Contains(got, want) {
				missing = append(missing, want)
			}
		}
		for _, actual := range got {
			if !slices.Contains(expectedPersisted, actual) {
				extra = append(extra, actual)
			}
		}
		t.Fatalf("sessionListProjectionFields drift from Session struct: missing=%v extra=%v (got=%v want=%v)", missing, extra, got, expectedPersisted)
	}
}

func TestMemoryStoreListSessions_ProjectionAndSmartFlags(t *testing.T) {
	ctx := t.Context()
	store := NewMemoryStore()
	baseTime := time.Date(2026, 7, 1, 10, 0, 0, 0, time.UTC)
	largeSmart := strings.Repeat("Smart transcript prose sentence. ", 4096)

	t.Run("save_persists_flag_list_strips_body_get_preserves_body", func(t *testing.T) {
		s := &Session{
			ID:                "mem-smart-1",
			OwnerUID:          "uid-alice",
			Title:             "Smart Session",
			Status:            StatusCompleted,
			TranscriptionMode: "smart",
			SmartTranscript:   largeSmart,
			CreatedAt:         baseTime.Add(5 * time.Minute),
		}
		if err := store.SaveSession(ctx, s); err != nil {
			t.Fatalf("SaveSession error = %v", err)
		}
		if !s.HasSmartTranscript {
			t.Fatal("SaveSession did not set HasSmartTranscript = true on saved session")
		}

		// Metadata-only update round-tripped through GetSession must preserve HasSmartTranscript & SmartTranscript.
		loaded, err := store.GetSession(ctx, "mem-smart-1")
		if err != nil {
			t.Fatalf("GetSession error = %v", err)
		}
		if loaded.SmartTranscript != largeSmart || !loaded.HasSmartTranscript {
			t.Fatalf("GetSession lost SmartTranscript or HasSmartTranscript")
		}
		loaded.SpeakerLabels = map[string]string{"0": "Alice"}
		if err := store.SaveSession(ctx, loaded); err != nil {
			t.Fatalf("metadata SaveSession error = %v", err)
		}

		list, err := store.ListSessions(ctx, SessionFilter{CallerUID: "uid-alice"}, 10)
		if err != nil {
			t.Fatalf("ListSessions error = %v", err)
		}
		if len(list) != 1 {
			t.Fatalf("len(list) = %d, want 1", len(list))
		}
		if list[0].SmartTranscript != "" {
			t.Errorf("ListSessions returned %d bytes of SmartTranscript, want empty string", len(list[0].SmartTranscript))
		}
		if !list[0].HasSmartTranscript {
			t.Errorf("ListSessions HasSmartTranscript = false, want true")
		}
		if list[0].SpeakerLabels["0"] != "Alice" {
			t.Errorf("ListSessions SpeakerLabels = %v, want Alice", list[0].SpeakerLabels)
		}

		// Ensure ListSessions did not mutate stored SmartTranscript.
		detail, err := store.GetSessionDetail(ctx, "mem-smart-1")
		if err != nil {
			t.Fatalf("GetSessionDetail error = %v", err)
		}
		if detail.SmartTranscript != largeSmart {
			t.Errorf("GetSessionDetail SmartTranscript len = %d, want %d", len(detail.SmartTranscript), len(largeSmart))
		}
	})

	t.Run("verbatim_whitespace_and_reprocess_clear_flag", func(t *testing.T) {
		v := &Session{
			ID:                 "mem-verbatim-1",
			OwnerUID:           "uid-bob",
			Status:             StatusCompleted,
			TranscriptionMode:  "verbatim",
			SmartTranscript:    "   \n\t ",
			HasSmartTranscript: true, // stale flag must be recomputed to false on SaveSession
			CreatedAt:          baseTime.Add(4 * time.Minute),
		}
		if err := store.SaveSession(ctx, v); err != nil {
			t.Fatalf("SaveSession error = %v", err)
		}
		if v.HasSmartTranscript {
			t.Fatal("SaveSession failed to clear stale HasSmartTranscript for whitespace SmartTranscript")
		}

		list, err := store.ListSessions(ctx, SessionFilter{CallerUID: "uid-bob"}, 10)
		if err != nil {
			t.Fatalf("ListSessions error = %v", err)
		}
		if len(list) != 1 || list[0].HasSmartTranscript || list[0].SmartTranscript != "" {
			t.Fatalf("got HasSmartTranscript=%v SmartTranscript=%q, want false / empty", list[0].HasSmartTranscript, list[0].SmartTranscript)
		}
	})

	t.Run("legacy_smart_fallback_only_when_completed", func(t *testing.T) {
		// Seed directly into MemoryStore map to simulate legacy persisted documents
		// that predate has_smart_transcript without SmartTranscript loaded.
		store.mu.Lock()
		store.sessions["legacy-smart-done"] = &Session{
			ID:                "legacy-smart-done",
			OwnerUID:          "uid-legacy",
			Status:            StatusCompleted,
			TranscriptionMode: "SMART",
			CreatedAt:         baseTime.Add(3 * time.Minute),
		}
		store.sessions["legacy-smart-processing"] = &Session{
			ID:                "legacy-smart-processing",
			OwnerUID:          "uid-legacy",
			Status:            StatusProcessing,
			TranscriptionMode: "smart",
			CreatedAt:         baseTime.Add(2 * time.Minute),
		}
		store.sessions["legacy-smart-failed"] = &Session{
			ID:                "legacy-smart-failed",
			OwnerUID:          "uid-legacy",
			Status:            StatusFailed,
			TranscriptionMode: "smart",
			CreatedAt:         baseTime.Add(1 * time.Minute),
		}
		store.mu.Unlock()

		list, err := store.ListSessions(ctx, SessionFilter{CallerUID: "uid-legacy"}, 10)
		if err != nil {
			t.Fatalf("ListSessions error = %v", err)
		}
		if len(list) != 3 {
			t.Fatalf("len(list) = %d, want 3", len(list))
		}
		byID := make(map[string]*Session, len(list))
		for _, item := range list {
			byID[item.ID] = item
		}
		if !byID["legacy-smart-done"].HasSmartTranscript {
			t.Error("legacy-smart-done HasSmartTranscript = false, want true")
		}
		if byID["legacy-smart-processing"].HasSmartTranscript {
			t.Error("legacy-smart-processing HasSmartTranscript = true, want false")
		}
		if byID["legacy-smart-failed"].HasSmartTranscript {
			t.Error("legacy-smart-failed HasSmartTranscript = true, want false")
		}
	})
}

// projectionFakeFirestoreServer honors StructuredQuery.Select field masking and records
// Commit writes so tests verify exact wire-level Firestore projection and persistence.
type projectionFakeFirestoreServer struct {
	firestorepb.UnimplementedFirestoreServer

	mu         sync.Mutex
	docs       map[string]*firestorepb.Document
	queries    []*firestorepb.StructuredQuery
	committed  map[string]*firestorepb.Document
	queryErrFn func(*firestorepb.StructuredQuery) error
}

func newProjectionFakeFirestoreServer(initial map[string]*firestorepb.Document) *projectionFakeFirestoreServer {
	docs := make(map[string]*firestorepb.Document, len(initial))
	for k, v := range initial {
		docs[k] = v
	}
	return &projectionFakeFirestoreServer{
		docs:      docs,
		committed: make(map[string]*firestorepb.Document),
	}
}

func (s *projectionFakeFirestoreServer) Commit(_ context.Context, req *firestorepb.CommitRequest) (*firestorepb.CommitResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	results := make([]*firestorepb.WriteResult, len(req.GetWrites()))
	now := timestamppb.Now()
	for i, w := range req.GetWrites() {
		if doc := w.GetUpdate(); doc != nil {
			parts := strings.Split(doc.GetName(), "/")
			id := parts[len(parts)-1]
			cp := &firestorepb.Document{
				Name:       doc.GetName(),
				Fields:     make(map[string]*firestorepb.Value, len(doc.GetFields())),
				CreateTime: now,
				UpdateTime: now,
			}
			for k, v := range doc.GetFields() {
				cp.Fields[k] = v
			}
			s.docs[id] = cp
			s.committed[id] = cp
		}
		results[i] = &firestorepb.WriteResult{UpdateTime: now}
	}
	return &firestorepb.CommitResponse{
		WriteResults: results,
		CommitTime:   now,
	}, nil
}

func (s *projectionFakeFirestoreServer) GetDocument(_ context.Context, req *firestorepb.GetDocumentRequest) (*firestorepb.Document, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	parts := strings.Split(req.GetName(), "/")
	id := parts[len(parts)-1]
	doc, ok := s.docs[id]
	if !ok {
		return nil, status.Error(codes.NotFound, "not found")
	}
	return doc, nil
}

func (s *projectionFakeFirestoreServer) BatchGetDocuments(req *firestorepb.BatchGetDocumentsRequest, stream firestorepb.Firestore_BatchGetDocumentsServer) error {
	s.mu.Lock()
	docs := make(map[string]*firestorepb.Document, len(s.docs))
	for k, v := range s.docs {
		docs[k] = v
	}
	s.mu.Unlock()

	now := timestamppb.Now()
	for _, name := range req.GetDocuments() {
		parts := strings.Split(name, "/")
		id := parts[len(parts)-1]
		doc, ok := docs[id]
		if !ok {
			if err := stream.Send(&firestorepb.BatchGetDocumentsResponse{
				Result:   &firestorepb.BatchGetDocumentsResponse_Missing{Missing: name},
				ReadTime: now,
			}); err != nil {
				return err
			}
			continue
		}
		if err := stream.Send(&firestorepb.BatchGetDocumentsResponse{
			Result:   &firestorepb.BatchGetDocumentsResponse_Found{Found: doc},
			ReadTime: now,
		}); err != nil {
			return err
		}
	}
	return nil
}

func (s *projectionFakeFirestoreServer) RunQuery(req *firestorepb.RunQueryRequest, stream firestorepb.Firestore_RunQueryServer) error {
	sq := req.GetStructuredQuery()

	s.mu.Lock()
	s.queries = append(s.queries, sq)
	errFn := s.queryErrFn
	allDocs := make([]*firestorepb.Document, 0, len(s.docs))
	for _, d := range s.docs {
		allDocs = append(allDocs, d)
	}
	s.mu.Unlock()

	if errFn != nil {
		if err := errFn(sq); err != nil {
			return err
		}
	}

	var matched []*firestorepb.Document
	for _, doc := range allDocs {
		if matchesStructuredWhere(doc, sq.GetWhere()) {
			matched = append(matched, doc)
		}
	}

	slices.SortFunc(matched, func(a, b *firestorepb.Document) int {
		at := a.GetFields()["created_at"].GetTimestampValue().AsTime()
		bt := b.GetFields()["created_at"].GetTimestampValue().AsTime()
		if at.After(bt) {
			return -1
		}
		if at.Before(bt) {
			return 1
		}
		return strings.Compare(a.GetName(), b.GetName())
	})

	if lim := sq.GetLimit(); lim != nil && int(lim.GetValue()) < len(matched) {
		matched = matched[:int(lim.GetValue())]
	}

	// Enforce real Firestore field-mask projection on returned documents.
	var allowed map[string]struct{}
	if sel := sq.GetSelect(); sel != nil && len(sel.GetFields()) > 0 {
		allowed = make(map[string]struct{}, len(sel.GetFields()))
		for _, f := range sel.GetFields() {
			allowed[f.GetFieldPath()] = struct{}{}
		}
	}

	for _, doc := range matched {
		if err := stream.Context().Err(); err != nil {
			return status.FromContextError(err).Err()
		}
		projectedFields := make(map[string]*firestorepb.Value, len(doc.GetFields()))
		for k, v := range doc.GetFields() {
			if allowed != nil {
				if _, ok := allowed[k]; !ok {
					continue
				}
			}
			projectedFields[k] = v
		}
		out := &firestorepb.Document{
			Name:       doc.GetName(),
			Fields:     projectedFields,
			CreateTime: doc.GetCreateTime(),
			UpdateTime: doc.GetUpdateTime(),
		}
		if err := stream.Send(&firestorepb.RunQueryResponse{
			Document: out,
			ReadTime: timestamppb.Now(),
		}); err != nil {
			return err
		}
	}
	return nil
}

func matchesStructuredWhere(doc *firestorepb.Document, where *firestorepb.StructuredQuery_Filter) bool {
	if where == nil {
		return true
	}
	ff := where.GetFieldFilter()
	if ff == nil {
		return true
	}
	fieldPath := ff.GetField().GetFieldPath()
	val, exists := doc.GetFields()[fieldPath]
	switch ff.GetOp() {
	case firestorepb.StructuredQuery_FieldFilter_EQUAL:
		return exists && val.GetStringValue() == ff.GetValue().GetStringValue()
	case firestorepb.StructuredQuery_FieldFilter_ARRAY_CONTAINS_ANY:
		if !exists || val.GetArrayValue() == nil {
			return false
		}
		wanted := make(map[string]struct{})
		for _, wv := range ff.GetValue().GetArrayValue().GetValues() {
			wanted[wv.GetStringValue()] = struct{}{}
		}
		for _, ev := range val.GetArrayValue().GetValues() {
			if _, ok := wanted[ev.GetStringValue()]; ok {
				return true
			}
		}
		return false
	default:
		return false
	}
}

func newProjectionFakeFirestoreStore(t *testing.T, initial map[string]*firestorepb.Document) (*FirestoreStore, *projectionFakeFirestoreServer) {
	t.Helper()

	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("net.Listen failed: %v", err)
	}
	srv := grpc.NewServer()
	fake := newProjectionFakeFirestoreServer(initial)
	firestorepb.RegisterFirestoreServer(srv, fake)
	go func() { _ = srv.Serve(lis) }()

	conn, err := grpc.NewClient(lis.Addr().String(), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		srv.Stop()
		_ = lis.Close()
		t.Fatalf("grpc.NewClient failed: %v", err)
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
		t.Fatalf("firestore.NewClient failed: %v", err)
	}

	t.Cleanup(func() {
		_ = client.Close()
		_ = conn.Close()
		srv.Stop()
		_ = lis.Close()
	})

	return &FirestoreStore{client: client}, fake
}

func assertQueryHasSessionListProjection(t *testing.T, label string, sq *firestorepb.StructuredQuery) {
	t.Helper()
	sel := sq.GetSelect()
	if sel == nil || len(sel.GetFields()) == 0 {
		t.Fatalf("%s: expected non-empty StructuredQuery.Select field mask", label)
	}
	got := make([]string, 0, len(sel.GetFields()))
	for _, f := range sel.GetFields() {
		fp := f.GetFieldPath()
		if fp == "smart_transcript" {
			t.Fatalf("%s: Select projection must NEVER include smart_transcript", label)
		}
		got = append(got, fp)
	}
	want := slices.Clone(sessionListProjectionFields)
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Fatalf("%s: Select projection = %v, want %v", label, got, want)
	}
}

func TestFirestoreStore_SaveAndListSessions_SelectProjection(t *testing.T) {
	ctx := t.Context()
	baseTime := time.Date(2026, 7, 1, 12, 0, 0, 0, time.UTC)
	docParent := "projects/test-project/databases/(default)/documents/omi_sessions"

	// Pre-seed legacy Firestore docs that have NO has_smart_transcript field persisted on disk.
	legacyCompletedTS := timestamppb.New(baseTime.Add(2 * time.Minute))
	legacyCompletedSmart := &firestorepb.Document{
		Name: fmt.Sprintf("%s/legacy-smart-completed", docParent),
		Fields: map[string]*firestorepb.Value{
			"id":                 {ValueType: &firestorepb.Value_StringValue{StringValue: "legacy-smart-completed"}},
			"owner_uid":          {ValueType: &firestorepb.Value_StringValue{StringValue: ""}},
			"title":              {ValueType: &firestorepb.Value_StringValue{StringValue: "Legacy Smart Completed"}},
			"status":             {ValueType: &firestorepb.Value_StringValue{StringValue: string(StatusCompleted)}},
			"transcription_mode": {ValueType: &firestorepb.Value_StringValue{StringValue: "smart"}},
			"smart_transcript":   {ValueType: &firestorepb.Value_StringValue{StringValue: strings.Repeat("legacy-prose ", 1000)}},
			"created_at":         {ValueType: &firestorepb.Value_TimestampValue{TimestampValue: legacyCompletedTS}},
			"updated_at":         {ValueType: &firestorepb.Value_TimestampValue{TimestampValue: legacyCompletedTS}},
		},
		CreateTime: legacyCompletedTS,
		UpdateTime: legacyCompletedTS,
	}
	legacyProcessingTS := timestamppb.New(baseTime.Add(1 * time.Minute))
	legacyProcessingSmart := &firestorepb.Document{
		Name: fmt.Sprintf("%s/legacy-smart-processing", docParent),
		Fields: map[string]*firestorepb.Value{
			"id":                 {ValueType: &firestorepb.Value_StringValue{StringValue: "legacy-smart-processing"}},
			"owner_uid":          {ValueType: &firestorepb.Value_StringValue{StringValue: "uid-alice"}},
			"title":              {ValueType: &firestorepb.Value_StringValue{StringValue: "Legacy Smart Processing"}},
			"status":             {ValueType: &firestorepb.Value_StringValue{StringValue: string(StatusProcessing)}},
			"transcription_mode": {ValueType: &firestorepb.Value_StringValue{StringValue: "smart"}},
			"created_at":         {ValueType: &firestorepb.Value_TimestampValue{TimestampValue: legacyProcessingTS}},
			"updated_at":         {ValueType: &firestorepb.Value_TimestampValue{TimestampValue: legacyProcessingTS}},
		},
		CreateTime: legacyProcessingTS,
		UpdateTime: legacyProcessingTS,
	}

	store, fake := newProjectionFakeFirestoreStore(t, map[string]*firestorepb.Document{
		"legacy-smart-completed":  legacyCompletedSmart,
		"legacy-smart-processing": legacyProcessingSmart,
	})

	userSpeaker := 1
	finishedAt := baseTime.Add(6 * time.Minute)
	hugeSmart := strings.Repeat("New smart transcript body. ", 2048)

	// 1. SaveSession persists has_smart_transcript=true for smart sessions and omits it for verbatim.
	newSmart := &Session{
		ID:                    "new-smart-owned",
		OwnerUID:              "uid-alice",
		OwnerEmail:            "alice@example.com",
		DeviceID:              "omi-cv1",
		Title:                 "New Smart Session",
		Summary:               "Summary text",
		AudioURL:              "gs://bucket/new-smart-owned/audio.wav",
		AudioSHA256:           "deadbeef",
		AudioBytes:            123456,
		DuplicateOf:           "orig-1",
		DuplicateDismissedIDs: []string{"dup-2"},
		SpeakerLabels:         map[string]string{"1": "Alice"},
		UserSpeakerID:         &userSpeaker,
		Status:                StatusCompleted,
		ErrorMessage:          "minor warning",
		Language:              "en",
		TranscriptionMode:     "smart",
		SmartTranscript:       hugeSmart,
		DurationSeconds:       91.5,
		StartedAt:             baseTime.Add(4 * time.Minute),
		FinishedAt:            &finishedAt,
		CreatedAt:             baseTime.Add(5 * time.Minute),
	}
	if err := store.SaveSession(ctx, newSmart); err != nil {
		t.Fatalf("SaveSession(newSmart) error = %v", err)
	}
	if !newSmart.HasSmartTranscript {
		t.Fatal("SaveSession did not set newSmart.HasSmartTranscript = true")
	}

	sharedVerbatim := &Session{
		ID:                 "shared-verbatim",
		OwnerUID:           "uid-bob",
		SharedWith:         []string{"alice@example.com"},
		Title:              "Shared Verbatim",
		Status:             StatusCompleted,
		TranscriptionMode:  "verbatim",
		SmartTranscript:    "   ",
		HasSmartTranscript: true, // must be cleared to false
		CreatedAt:          baseTime.Add(4 * time.Minute),
	}
	if err := store.SaveSession(ctx, sharedVerbatim); err != nil {
		t.Fatalf("SaveSession(sharedVerbatim) error = %v", err)
	}

	fake.mu.Lock()
	committedSmart := fake.committed["new-smart-owned"]
	committedVerbatim := fake.committed["shared-verbatim"]
	fake.mu.Unlock()

	if !committedSmart.GetFields()["has_smart_transcript"].GetBooleanValue() {
		t.Fatalf("Firestore Commit missing has_smart_transcript=true on new-smart-owned: %v", committedSmart.GetFields())
	}
	if _, exists := committedVerbatim.GetFields()["has_smart_transcript"]; exists {
		t.Fatalf("Firestore Commit should omit has_smart_transcript on verbatim session due to omitempty")
	}

	// 2. Indexed ListSessions (admin -> all 3 branches: owner_uid, shared_with, legacy owner_uid=="")
	got, err := store.ListSessions(ctx, SessionFilter{
		CallerUID:   "uid-alice",
		CallerEmail: "alice@example.com",
		IsAdmin:     true,
	}, 20)
	if err != nil {
		t.Fatalf("ListSessions error = %v", err)
	}

	fake.mu.Lock()
	indexedQueries := slices.Clone(fake.queries)
	fake.queries = nil
	fake.mu.Unlock()

	if len(indexedQueries) != 3 {
		t.Fatalf("indexed query count = %d, want 3 (owned + shared + legacy)", len(indexedQueries))
	}
	for i, q := range indexedQueries {
		assertQueryHasSessionListProjection(t, fmt.Sprintf("indexed query[%d]", i), q)
	}

	byID := make(map[string]*Session, len(got))
	for _, s := range got {
		if s.SmartTranscript != "" {
			t.Errorf("ListSessions returned non-empty SmartTranscript on %s (%d bytes)", s.ID, len(s.SmartTranscript))
		}
		byID[s.ID] = s
	}

	sNew := byID["new-smart-owned"]
	if sNew == nil {
		t.Fatal("missing new-smart-owned in ListSessions result")
	}
	if !sNew.HasSmartTranscript || !sNew.HasAudio {
		t.Errorf("new-smart-owned flags: HasSmartTranscript=%v HasAudio=%v, want true/true", sNew.HasSmartTranscript, sNew.HasAudio)
	}
	// Verify all projected metadata fields survived field-mask projection intact.
	if sNew.OwnerEmail != "alice@example.com" ||
		sNew.AudioSHA256 != "deadbeef" ||
		sNew.AudioBytes != 123456 ||
		sNew.DuplicateOf != "orig-1" ||
		!slices.Equal(sNew.DuplicateDismissedIDs, []string{"dup-2"}) ||
		sNew.SpeakerLabels["1"] != "Alice" ||
		sNew.UserSpeakerID == nil || *sNew.UserSpeakerID != 1 ||
		sNew.ErrorMessage != "minor warning" ||
		sNew.DurationSeconds != 91.5 ||
		sNew.FinishedAt == nil {
		t.Errorf("new-smart-owned projected fields lost data: %+v", sNew)
	}

	if !byID["legacy-smart-completed"].HasSmartTranscript {
		t.Error("legacy-smart-completed HasSmartTranscript = false, want true (inferred from mode=smart & status=completed)")
	}
	if byID["legacy-smart-processing"].HasSmartTranscript {
		t.Error("legacy-smart-processing HasSmartTranscript = true, want false (status=processing)")
	}
	if byID["shared-verbatim"].HasSmartTranscript {
		t.Error("shared-verbatim HasSmartTranscript = true, want false")
	}

	// 3. GetSession still returns the full unprojected SmartTranscript from Firestore.
	full, err := store.GetSession(ctx, "new-smart-owned")
	if err != nil {
		t.Fatalf("GetSession error = %v", err)
	}
	if full.SmartTranscript != hugeSmart || !full.HasSmartTranscript {
		t.Errorf("GetSession SmartTranscript len=%d HasSmartTranscript=%v, want len=%d true", len(full.SmartTranscript), full.HasSmartTranscript, len(hugeSmart))
	}

	// 4. Fallback scan (FailedPrecondition) MUST also apply sessionListProjectionFields.
	fake.mu.Lock()
	fake.queryErrFn = func(sq *firestorepb.StructuredQuery) error {
		if sq.GetWhere() != nil {
			return status.Error(codes.FailedPrecondition, "index CREATING")
		}
		return nil
	}
	fake.mu.Unlock()

	fallbackGot, err := store.ListSessions(ctx, SessionFilter{
		CallerUID:   "uid-alice",
		CallerEmail: "alice@example.com",
		IsAdmin:     true,
	}, 20)
	if err != nil {
		t.Fatalf("fallback ListSessions error = %v", err)
	}

	fake.mu.Lock()
	fallbackQueries := slices.Clone(fake.queries)
	fake.mu.Unlock()

	var foundFallbackQuery bool
	for i, q := range fallbackQueries {
		if q.GetWhere() == nil {
			foundFallbackQuery = true
			assertQueryHasSessionListProjection(t, fmt.Sprintf("fallback scan query[%d]", i), q)
		}
	}
	if !foundFallbackQuery {
		t.Fatal("expected fallback scan query to execute after FailedPrecondition")
	}

	fallbackByID := make(map[string]*Session, len(fallbackGot))
	for _, s := range fallbackGot {
		if s.SmartTranscript != "" {
			t.Errorf("fallback ListSessions returned non-empty SmartTranscript on %s", s.ID)
		}
		fallbackByID[s.ID] = s
	}
	if !fallbackByID["new-smart-owned"].HasSmartTranscript ||
		!fallbackByID["legacy-smart-completed"].HasSmartTranscript ||
		fallbackByID["legacy-smart-processing"].HasSmartTranscript ||
		fallbackByID["shared-verbatim"].HasSmartTranscript {
		t.Errorf("unexpected fallback HasSmartTranscript flags: new=%v legacyDone=%v legacyProc=%v verbatim=%v",
			fallbackByID["new-smart-owned"].HasSmartTranscript,
			fallbackByID["legacy-smart-completed"].HasSmartTranscript,
			fallbackByID["legacy-smart-processing"].HasSmartTranscript,
			fallbackByID["shared-verbatim"].HasSmartTranscript)
	}
}

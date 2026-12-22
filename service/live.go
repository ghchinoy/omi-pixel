package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/coder/websocket"
)

const (
	wavHeaderSize               = 44
	maxLiveFallbackPCMBytes     = 32 << 20 // 32 MB cap (~17 min of 16kHz 16-bit mono PCM)
	defaultOrphanGrace          = 15 * time.Second
	orphanUploadTimeout         = 60 * time.Second
	orphanFirestoreSaveTimeout  = 15 * time.Second
	defaultMaxSessionGenEntries = 4096
	defaultMaxLiveSessions      = 6
	liveReconnectSlotWait       = 500 * time.Millisecond
	defaultLiveAudioMimeType    = "audio/pcm;rate=16000"
)

var allowedLiveAudioMimeTypes = map[string]string{
	"audio/pcm":             "audio/pcm",
	"audio/pcm;rate=16000":  "audio/pcm;rate=16000",
	"audio/pcm; rate=16000": "audio/pcm;rate=16000",
}

// LiveProxy handles bridging mobile clients with the Vertex AI Gemini Transcribe Live WebSocket.
type LiveProxy struct {
	vertexAuth        *VertexAuth
	projectID         string
	location          string
	liveModel         string
	upstreamURL       string // Optional override for testing with a local mock upstream server.
	store             Store
	audioStore        AudioStore
	allowedOrigins    []string
	orphanGracePeriod time.Duration
	bgWg              sync.WaitGroup
	liveSem           chan struct{}

	sessionMu            sync.Mutex
	nextGen              uint64
	sessionGen           map[string]uint64
	activeConns          map[string]int
	pendingWaiters       map[string]int
	orphanCancel         map[string]chan struct{}
	maxSessionGenEntries int
}

func NewLiveProxy(auth *VertexAuth, projectID, location, liveModel string) *LiveProxy {
	if liveModel == "" {
		liveModel = "gemini-transcribe-live-1"
	}
	if location == "" {
		if UsesInteractionsAPI(liveModel) {
			location = "us"
		} else {
			location = "global"
		}
	}
	return &LiveProxy{
		vertexAuth:           auth,
		projectID:            projectID,
		location:             location,
		liveModel:            liveModel,
		orphanGracePeriod:    defaultOrphanGrace,
		liveSem:              make(chan struct{}, defaultMaxLiveSessions),
		sessionGen:           make(map[string]uint64),
		activeConns:          make(map[string]int),
		pendingWaiters:       make(map[string]int),
		orphanCancel:         make(map[string]chan struct{}),
		maxSessionGenEntries: defaultMaxSessionGenEntries,
	}
}

// SetMaxLiveSessions configures the maximum number of concurrent live WebSocket
// sessions (including in-flight orphan recovery). Must be called before serving
// requests. Values <= 0 are ignored.
func (lp *LiveProxy) SetMaxLiveSessions(limit int) {
	if limit > 0 {
		lp.liveSem = make(chan struct{}, limit)
	}
}

func (lp *LiveProxy) tryAcquireLiveSlot() bool {
	if lp.liveSem == nil {
		return true
	}
	select {
	case lp.liveSem <- struct{}{}:
		return true
	default:
		return false
	}
}

func (lp *LiveProxy) releaseLiveSlot() {
	if lp.liveSem == nil {
		return
	}
	<-lp.liveSem
}

// cancelPendingOrphanForReconnect cancels any pending orphan-recovery wait for
// sessionID (or invalidates a prior disconnecting generation whose activeConns
// already dropped to 0) so the old handler releases its liveSem slot and PCM
// buffer immediately during same-session reconnect / 9-minute rotation.
func (lp *LiveProxy) cancelPendingOrphanForReconnect(sessionID string) bool {
	if sessionID == "" {
		return false
	}
	lp.sessionMu.Lock()
	defer lp.sessionMu.Unlock()

	cancelled := false
	if ch, ok := lp.orphanCancel[sessionID]; ok {
		close(ch)
		delete(lp.orphanCancel, sessionID)
		cancelled = true
	}
	if lp.activeConns[sessionID] == 0 {
		if _, hasGen := lp.sessionGen[sessionID]; hasGen {
			delete(lp.sessionGen, sessionID)
			cancelled = true
		}
	}
	return cancelled
}

// acquireLiveSlot tries to acquire a liveSem slot immediately. If the semaphore
// is full and sessionID has a pending orphan waiter (or disconnecting prior
// handler), it cancels that waiter and waits briefly for the freed slot while
// respecting ctx.Done().
func (lp *LiveProxy) acquireLiveSlot(ctx context.Context, sessionID string) bool {
	if lp.tryAcquireLiveSlot() {
		return true
	}
	if !lp.cancelPendingOrphanForReconnect(sessionID) {
		return false
	}
	timer := time.NewTimer(liveReconnectSlotWait)
	defer timer.Stop()
	select {
	case lp.liveSem <- struct{}{}:
		return true
	case <-ctx.Done():
		return false
	case <-timer.C:
		return false
	}
}

func (lp *LiveProxy) registerLiveSession(sessionID string) uint64 {
	if sessionID == "" {
		return 0
	}
	lp.sessionMu.Lock()
	defer lp.sessionMu.Unlock()
	if lp.sessionGen == nil {
		lp.sessionGen = make(map[string]uint64)
	}
	if lp.activeConns == nil {
		lp.activeConns = make(map[string]int)
	}
	if lp.orphanCancel != nil {
		if ch, ok := lp.orphanCancel[sessionID]; ok {
			close(ch)
			delete(lp.orphanCancel, sessionID)
		}
	}
	maxEntries := lp.maxSessionGenEntries
	if maxEntries <= 0 {
		maxEntries = defaultMaxSessionGenEntries
	}
	if _, exists := lp.sessionGen[sessionID]; !exists && len(lp.sessionGen) >= maxEntries {
		for id := range lp.sessionGen {
			if id == sessionID {
				continue
			}
			if lp.activeConns[id] == 0 && lp.pendingWaiters[id] == 0 {
				delete(lp.sessionGen, id)
				delete(lp.orphanCancel, id)
				if len(lp.sessionGen) < maxEntries {
					break
				}
			}
		}
	}
	lp.nextGen++
	gen := lp.nextGen
	lp.sessionGen[sessionID] = gen
	lp.activeConns[sessionID]++
	return gen
}

func (lp *LiveProxy) unregisterLiveSession(sessionID string) {
	if sessionID == "" {
		return
	}
	lp.sessionMu.Lock()
	defer lp.sessionMu.Unlock()
	if lp.activeConns == nil {
		return
	}
	if lp.activeConns[sessionID] <= 1 {
		delete(lp.activeConns, sessionID)
	} else {
		lp.activeConns[sessionID]--
	}
}

func (lp *LiveProxy) isSessionActiveOrSupersededLocked(sessionID string, gen uint64) bool {
	if sessionID == "" {
		return false
	}
	if lp.activeConns[sessionID] > 0 {
		return true
	}
	if gen > 0 {
		curGen, ok := lp.sessionGen[sessionID]
		if !ok || curGen != gen {
			return true
		}
	}
	return false
}

func (lp *LiveProxy) isSessionActiveOrSuperseded(sessionID string, gen uint64) bool {
	if sessionID == "" {
		return false
	}
	lp.sessionMu.Lock()
	defer lp.sessionMu.Unlock()
	return lp.isSessionActiveOrSupersededLocked(sessionID, gen)
}

func (lp *LiveProxy) releaseSessionGenLocked(sessionID string, gen uint64) {
	if sessionID == "" {
		return
	}
	if lp.activeConns[sessionID] == 0 && lp.pendingWaiters[sessionID] == 0 {
		if gen > 0 && lp.sessionGen[sessionID] == gen {
			delete(lp.sessionGen, sessionID)
		}
		delete(lp.orphanCancel, sessionID)
	}
}

func (lp *LiveProxy) releaseSessionGen(sessionID string, gen uint64) {
	if sessionID == "" {
		return
	}
	lp.sessionMu.Lock()
	defer lp.sessionMu.Unlock()
	lp.releaseSessionGenLocked(sessionID, gen)
}

func (lp *LiveProxy) beginOrphanWait(sessionID string, gen uint64) (<-chan struct{}, bool) {
	if sessionID == "" {
		return nil, false
	}
	lp.sessionMu.Lock()
	defer lp.sessionMu.Unlock()
	if lp.isSessionActiveOrSupersededLocked(sessionID, gen) {
		return nil, false
	}
	if lp.pendingWaiters == nil {
		lp.pendingWaiters = make(map[string]int)
	}
	if lp.orphanCancel == nil {
		lp.orphanCancel = make(map[string]chan struct{})
	}
	lp.pendingWaiters[sessionID]++
	ch, ok := lp.orphanCancel[sessionID]
	if !ok {
		ch = make(chan struct{})
		lp.orphanCancel[sessionID] = ch
	}
	return ch, true
}

func (lp *LiveProxy) finishOrphanWait(sessionID string, gen uint64) {
	if sessionID == "" {
		return
	}
	lp.sessionMu.Lock()
	defer lp.sessionMu.Unlock()
	if lp.pendingWaiters[sessionID] <= 1 {
		delete(lp.pendingWaiters, sessionID)
	} else {
		lp.pendingWaiters[sessionID]--
	}
	lp.releaseSessionGenLocked(sessionID, gen)
}

// CancelPendingOrphanRecovery aborts any pending orphan-session grace timer for sessionID
// so buffered fallback PCM is released immediately without Firestore reads.
func (lp *LiveProxy) CancelPendingOrphanRecovery(sessionID string) {
	if lp == nil || sessionID == "" {
		return
	}
	lp.sessionMu.Lock()
	defer lp.sessionMu.Unlock()
	if ch, ok := lp.orphanCancel[sessionID]; ok {
		close(ch)
		delete(lp.orphanCancel, sessionID)
	}
}

// SetPersistence attaches Store and AudioStore so LiveProxy can recover abandoned sessions
// when a mobile client disconnects without uploading audio.
func (lp *LiveProxy) SetPersistence(store Store, audioStore AudioStore) {
	lp.store = store
	lp.audioStore = audioStore
}

// SetAllowedOrigins configures explicit cross-origin browser origins permitted on /api/live.
// Wildcard or malformed entries are ignored; requests without an Origin header (native apps)
// and same-origin requests remain permitted by websocket.Accept.
func (lp *LiveProxy) SetAllowedOrigins(origins []string) {
	lp.allowedOrigins = sanitizeAllowedOrigins(origins)
}

// WaitForFallbackJobs waits for any pending orphan-session recovery goroutines to finish.
func (lp *LiveProxy) WaitForFallbackJobs() {
	lp.bgWg.Wait()
}

// ClientAudioFrame is the simplified audio payload from the mobile app.
type ClientAudioFrame struct {
	Audio    string `json:"audio,omitempty"`
	MimeType string `json:"mimeType,omitempty"`
}

// validateClientAudioFrame strictly validates an incoming client WebSocket frame
// and enforces the audio-only base64 PCM contract with an explicit MIME allowlist.
func validateClientAudioFrame(msgType websocket.MessageType, data []byte) (string, []byte, string, error) {
	if msgType != websocket.MessageText {
		return "", nil, "", fmt.Errorf("unsupported frame type: expected JSON text audio frame")
	}
	if len(data) == 0 || !utf8.Valid(data) {
		return "", nil, "", fmt.Errorf("invalid audio frame encoding")
	}

	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()

	var frame ClientAudioFrame
	if err := dec.Decode(&frame); err != nil {
		return "", nil, "", fmt.Errorf("invalid audio frame JSON: %w", err)
	}
	var trailing any
	if err := dec.Decode(&trailing); err != io.EOF {
		return "", nil, "", fmt.Errorf("unexpected trailing data in audio frame")
	}

	if frame.Audio == "" {
		return "", nil, "", fmt.Errorf("missing required audio field")
	}
	if strings.ContainsAny(frame.Audio, "\r\n") {
		return "", nil, "", fmt.Errorf("invalid base64 audio payload")
	}
	decoded, err := base64.StdEncoding.DecodeString(frame.Audio)
	if err != nil || len(decoded) == 0 {
		return "", nil, "", fmt.Errorf("invalid base64 audio payload")
	}

	normalizedMime := strings.ToLower(strings.TrimSpace(frame.MimeType))
	mimeType := defaultLiveAudioMimeType
	if normalizedMime != "" {
		canonical, ok := allowedLiveAudioMimeTypes[normalizedMime]
		if !ok {
			return "", nil, "", fmt.Errorf("unsupported audio mimeType %q", frame.MimeType)
		}
		mimeType = canonical
	}

	return frame.Audio, decoded, mimeType, nil
}

// ClientTranscriptEvent is the clean event returned to the mobile app.
type ClientTranscriptEvent struct {
	Type      string  `json:"type"` // "transcript", "ready", "error", "activity"
	Text      string  `json:"text,omitempty"`
	IsFinal   bool    `json:"isFinal,omitempty"`
	Timestamp float64 `json:"timestamp,omitempty"`
	SessionID string  `json:"sessionId,omitempty"`
	Error     string  `json:"error,omitempty"`
}

// BuildLiveSetupMessage constructs the setup payload sent to Vertex AI Multimodal Live WebSocket.
func BuildLiveSetupMessage(modelPath, modeParam, langParam string) map[string]any {
	inputAudioTranscription := map[string]any{}

	cleanMode := strings.ToUpper(strings.TrimSpace(modeParam))
	switch cleanMode {
	case "SMART", "VERBATIM":
		inputAudioTranscription["mode"] = cleanMode
	}

	cleanLang := strings.TrimSpace(langParam)
	// Vertex AI Live API rejects languageCodes when mode is SMART (closeCode=1007:
	// "Transcription mode SMART is incompatible with language_codes").
	if cleanLang != "" && cleanLang != "multi" && cleanMode != "SMART" {
		inputAudioTranscription["languageCodes"] = []string{mapLanguageToBCP47(cleanLang)}
	}

	return map[string]any{
		"setup": map[string]any{
			"model": modelPath,
			"generationConfig": map[string]any{
				"responseModalities": []string{"TEXT"},
			},
			"inputAudioTranscription": inputAudioTranscription,
		},
	}
}

func (lp *LiveProxy) HandleWebSocket(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()

	callerUID, callerEmail := CallerIdentity(r.Context())
	callerRole := CallerRole(r.Context())
	isAdmin := callerRole == "admin"
	if callerUID == "" {
		http.Error(w, "unauthorized: missing caller uid", http.StatusUnauthorized)
		return
	}

	modeParam := r.URL.Query().Get("mode")
	langParam := r.URL.Query().Get("lang")
	clientSessionID := r.URL.Query().Get("session")
	if !isValidSessionID(clientSessionID) {
		clientSessionID = ""
	}

	if clientSessionID != "" && lp.store != nil {
		if existing, err := lp.store.GetSession(r.Context(), clientSessionID); err == nil {
			if !canModifySession(existing, callerUID, isAdmin) {
				http.Error(w, "forbidden", http.StatusForbidden)
				return
			}
		} else if !isSessionNotFoundError(err) {
			log.Printf("[LiveProxy] Failed to check existing session %s: %v", clientSessionID, err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
	}

	if origin := strings.TrimSpace(r.Header.Get("Origin")); origin != "" {
		if !isSameOriginRequest(r, origin) {
			if _, ok := isAllowedOrigin(origin, lp.allowedOrigins); !ok {
				log.Printf("[LiveProxy] Rejected WebSocket connection from disallowed origin %q", origin)
				http.Error(w, "origin not allowed", http.StatusForbidden)
				return
			}
		}
	}

	if lp.vertexAuth == nil || lp.projectID == "" {
		log.Printf("[LiveProxy] Vertex AI credentials or GOOGLE_CLOUD_PROJECT not configured")
		http.Error(w, "live transcription service unavailable", http.StatusServiceUnavailable)
		return
	}

	if !lp.acquireLiveSlot(r.Context(), clientSessionID) {
		w.Header().Set("Retry-After", "5")
		http.Error(w, "too many concurrent live sessions; please retry shortly", http.StatusTooManyRequests)
		return
	}
	defer lp.releaseLiveSlot()

	// 1. Upgrade client connection with strict origin verification (same-origin + explicit allowlist;
	// requests without an Origin header from native mobile clients are permitted by coder/websocket).
	var acceptOpts *websocket.AcceptOptions
	if patterns := websocketOriginPatterns(lp.allowedOrigins); len(patterns) > 0 {
		acceptOpts = &websocket.AcceptOptions{
			OriginPatterns: patterns,
		}
	}
	clientConn, err := websocket.Accept(w, r, acceptOpts)
	if err != nil {
		log.Printf("[LiveProxy] Failed to accept client websocket: %v", err)
		return
	}
	defer func() { _ = clientConn.Close(websocket.StatusNormalClosure, "session closed") }()
	clientConn.SetReadLimit(1 << 20) // 1MB read limit for audio frames

	// Register this WS connection so any prior WS's pending orphan recovery aborts on reconnect/rotation.
	sessionGen := lp.registerLiveSession(clientSessionID)
	sessionUnregistered := false
	recoveryDispatched := false
	unregisterOnce := func() {
		if !sessionUnregistered {
			sessionUnregistered = true
			lp.unregisterLiveSession(clientSessionID)
		}
	}
	defer func() {
		unregisterOnce()
		if !recoveryDispatched {
			lp.releaseSessionGen(clientSessionID, sessionGen)
		}
	}()

	// 2. Fetch OAuth Token for Vertex
	token, err := lp.vertexAuth.Token(ctx)
	if err != nil {
		log.Printf("[LiveProxy] Failed to fetch Vertex OAuth token: %v", err)
		_ = writeClientJSON(ctx, clientConn, ClientTranscriptEvent{
			Type:  "error",
			Error: "Failed to authenticate with Vertex AI",
		})
		return
	}

	// 3. Connect upstream to Vertex AI Live API WebSocket
	vertexURL := lp.upstreamURL
	if vertexURL == "" {
		vertexURL = VertexLiveWSURLForLocation(lp.location)
	}
	modelPath := VertexModelPath(lp.projectID, lp.location, lp.liveModel)

	dialOpts := &websocket.DialOptions{
		HTTPHeader: http.Header{
			"Authorization": []string{"Bearer " + token},
		},
	}

	dialCtx, dialCancel := context.WithTimeout(ctx, 15*time.Second)
	vertexConn, _, err := websocket.Dial(dialCtx, vertexURL, dialOpts)
	dialCancel()
	if err != nil {
		log.Printf("[LiveProxy] Failed to dial Vertex AI live endpoint (%s): %v", vertexURL, err)
		_ = writeClientJSON(ctx, clientConn, ClientTranscriptEvent{
			Type:  "error",
			Error: "Failed to connect to Vertex Live API",
		})
		return
	}
	defer func() { _ = vertexConn.Close(websocket.StatusNormalClosure, "closing upstream") }()
	vertexConn.SetReadLimit(1 << 20) // 1MB read limit for upstream Vertex messages

	log.Printf("[LiveProxy] Connected to Vertex AI Live API for model %s", modelPath)

	// 4. Send initial Setup frame to Vertex AI
	setupMsg := BuildLiveSetupMessage(modelPath, modeParam, langParam)
	log.Printf("[LiveProxy] Sending Live setup for model %s (mode=%q, lang=%q)", modelPath, modeParam, langParam)
	setupBytes, _ := json.Marshal(setupMsg)
	if err := vertexConn.Write(ctx, websocket.MessageText, setupBytes); err != nil {
		log.Printf("[LiveProxy] Failed to write setup message: %v", err)
		return
	}

	// 5. Wait for setupComplete from Vertex AI
	setupTimeoutCtx, setupTimeoutCancel := context.WithTimeout(ctx, 15*time.Second)
	_, respData, err := vertexConn.Read(setupTimeoutCtx)
	setupTimeoutCancel()
	if err != nil {
		log.Printf("[LiveProxy] Failed waiting for setupComplete: %v", err)
		return
	}

	var setupResp struct {
		SetupComplete *struct {
			SessionID string `json:"sessionId"`
		} `json:"setupComplete"`
		Error *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	_ = json.Unmarshal(respData, &setupResp)

	if setupResp.Error != nil {
		log.Printf("[LiveProxy] Vertex returned setup error: %s", setupResp.Error.Message)
		_ = writeClientJSON(ctx, clientConn, ClientTranscriptEvent{
			Type:  "error",
			Error: "Vertex Live setup failed",
		})
		return
	}

	sessionID := ""
	if setupResp.SetupComplete != nil {
		sessionID = setupResp.SetupComplete.SessionID
	}
	log.Printf("[LiveProxy] Vertex setupComplete acknowledged (SessionID: %s)", sessionID)

	// Notify client ready
	_ = writeClientJSON(ctx, clientConn, ClientTranscriptEvent{
		Type:      "ready",
		SessionID: sessionID,
	})

	startTime := time.Now()

	// 6. Upstream relay: Vertex -> Client
	go func() {
		defer cancel()
		for {
			_, data, err := vertexConn.Read(ctx)
			if err != nil {
				if ctx.Err() == nil {
					log.Printf("[LiveProxy] Upstream Vertex read ended (session=%q, elapsed=%s): %v", clientSessionID, time.Since(startTime).Round(time.Millisecond), err)
				}
				return
			}

			var vMsg struct {
				ServerContent *struct {
					InputTranscription *struct {
						Text string `json:"text"`
					} `json:"inputTranscription"`
					InterimInputTranscription *struct {
						Text string `json:"text"`
					} `json:"interimInputTranscription"`
					GenerationComplete bool `json:"generationComplete"`
					TurnComplete       bool `json:"turnComplete"`
				} `json:"serverContent"`
				VoiceActivity *struct {
					Type        string `json:"type"`
					AudioOffset string `json:"audioOffset"`
				} `json:"voiceActivity"`
				Error *struct {
					Message string `json:"message"`
				} `json:"error"`
			}

			if err := json.Unmarshal(data, &vMsg); err != nil {
				continue
			}

			if vMsg.Error != nil {
				log.Printf("[LiveProxy] Upstream error: %s", vMsg.Error.Message)
				_ = writeClientJSON(ctx, clientConn, ClientTranscriptEvent{
					Type:  "error",
					Error: "Upstream live transcription error",
				})
				continue
			}

			if vMsg.VoiceActivity != nil {
				_ = writeClientJSON(ctx, clientConn, ClientTranscriptEvent{
					Type: "activity",
					Text: vMsg.VoiceActivity.Type,
				})
			}

			if vMsg.ServerContent != nil {
				sc := vMsg.ServerContent
				var text string
				var isFinal bool

				if sc.InputTranscription != nil && strings.TrimSpace(sc.InputTranscription.Text) != "" {
					text = strings.TrimSpace(sc.InputTranscription.Text)
					isFinal = true
				} else if sc.InterimInputTranscription != nil && strings.TrimSpace(sc.InterimInputTranscription.Text) != "" {
					text = strings.TrimSpace(sc.InterimInputTranscription.Text)
					isFinal = false
				}

				if text != "" {
					elapsed := time.Since(startTime).Seconds()
					_ = writeClientJSON(ctx, clientConn, ClientTranscriptEvent{
						Type:      "transcript",
						Text:      text,
						IsFinal:   isFinal,
						Timestamp: elapsed,
					})
				}
			}
		}
	}()

	// 7. Downstream relay: Client -> Vertex (with bounded PCM fallback buffer)
	var fallbackPCM bytes.Buffer
	for {
		msgType, clientData, err := clientConn.Read(ctx)
		if err != nil {
			break
		}

		audioB64, decodedPCM, mimeType, valErr := validateClientAudioFrame(msgType, clientData)
		if valErr != nil {
			log.Printf("[LiveProxy] Rejecting invalid client frame (session=%q): %v", clientSessionID, valErr)
			if writeErr := writeClientJSON(ctx, clientConn, ClientTranscriptEvent{
				Type:  "error",
				Error: "Invalid audio frame",
			}); writeErr != nil {
				break
			}
			continue
		}

		if clientSessionID != "" && fallbackPCM.Len() < wavHeaderSize+maxLiveFallbackPCMBytes {
			appendFallbackPCM(&fallbackPCM, decodedPCM)
		}

		realtimeInput := map[string]any{
			"realtimeInput": map[string]any{
				"mediaChunks": []map[string]any{
					{
						"mimeType": mimeType,
						"data":     audioB64,
					},
				},
			},
		}
		rtBytes, _ := json.Marshal(realtimeInput)
		if err := vertexConn.Write(ctx, websocket.MessageText, rtBytes); err != nil {
			break
		}
	}

	fallbackPCMBytes := 0
	if fallbackPCM.Len() > wavHeaderSize {
		fallbackPCMBytes = fallbackPCM.Len() - wavHeaderSize
	}
	log.Printf("[LiveProxy] Live session ended (session=%q, fallbackPCMBytes=%d).", clientSessionID, fallbackPCMBytes)

	// Release active WS tracking before entering the orphan grace window.
	unregisterOnce()

	// Close WebSocket connections immediately so the client is released, while
	// keeping the HTTP request handler alive during orphan recovery so Cloud Run
	// does not throttle CPU before a true orphan's WAV upload & Firestore save finish.
	// Event-driven orphanCancel ensures normal disconnects, 9-minute rotations,
	// uploads, and deletes wake up and return in milliseconds.
	_ = clientConn.Close(websocket.StatusNormalClosure, "session ended")
	_ = vertexConn.Close(websocket.StatusNormalClosure, "session ended")

	// 8. Run event-driven orphan-session fallback check synchronously without cloning PCM.
	if clientSessionID != "" && lp.store != nil {
		callerCtx := ContextWithCaller(context.Background(), callerUID, callerEmail, callerRole)
		recoveryDispatched = true
		lp.runOrphanRecovery(callerCtx, clientSessionID, sessionGen, &fallbackPCM)
	}
}

func appendFallbackPCM(buf *bytes.Buffer, decoded []byte) {
	if len(decoded) == 0 {
		return
	}
	pcmBuffered := 0
	if buf.Len() > wavHeaderSize {
		pcmBuffered = buf.Len() - wavHeaderSize
	}
	if pcmBuffered >= maxLiveFallbackPCMBytes {
		return
	}
	if buf.Len() == 0 {
		var hdr [wavHeaderSize]byte
		_, _ = buf.Write(hdr[:])
	}
	remaining := maxLiveFallbackPCMBytes - pcmBuffered
	if len(decoded) > remaining {
		decoded = decoded[:remaining]
	}
	_, _ = buf.Write(decoded)
}

func (lp *LiveProxy) runOrphanRecovery(callerCtx context.Context, sessionID string, gen uint64, fallbackPCM *bytes.Buffer) {
	var wavBuf []byte
	if fallbackPCM != nil {
		if fallbackPCM.Len() > wavHeaderSize {
			wavBuf = fallbackPCM.Bytes()
		}
		*fallbackPCM = bytes.Buffer{}
	}
	if sessionID == "" || lp.store == nil {
		lp.releaseSessionGen(sessionID, gen)
		return
	}
	cancelCh, ok := lp.beginOrphanWait(sessionID, gen)
	if !ok {
		log.Printf("[LiveProxy] Aborting orphan recovery for session %s: superseded by active/newer Live WebSocket connection", sessionID)
		lp.releaseSessionGen(sessionID, gen)
		return
	}
	lp.bgWg.Add(1)
	defer lp.bgWg.Done()
	lp.waitAndRecoverOrphanedSessionWithCancel(callerCtx, sessionID, gen, wavBuf, true, cancelCh)
}

func (lp *LiveProxy) waitAndRecoverOrphanedSession(callerCtx context.Context, sessionID string, pcmBytes []byte) {
	lp.waitAndRecoverOrphanedSessionGen(callerCtx, sessionID, 0, pcmBytes)
}

func (lp *LiveProxy) waitAndRecoverOrphanedSessionGen(callerCtx context.Context, sessionID string, gen uint64, pcmBytes []byte) {
	cancelCh, ok := lp.beginOrphanWait(sessionID, gen)
	if !ok {
		log.Printf("[LiveProxy] Aborting orphan recovery for session %s: superseded by active/newer Live WebSocket connection", sessionID)
		lp.releaseSessionGen(sessionID, gen)
		return
	}
	lp.waitAndRecoverOrphanedSessionWithCancel(callerCtx, sessionID, gen, pcmBytes, false, cancelCh)
}

func (lp *LiveProxy) waitAndRecoverOrphanedSessionWithCancel(
	callerCtx context.Context,
	sessionID string,
	gen uint64,
	audioBuf []byte,
	headerReserved bool,
	cancelCh <-chan struct{},
) {
	defer lp.finishOrphanWait(sessionID, gen)

	callerUID, _ := CallerIdentity(callerCtx)
	if callerUID == "" {
		log.Printf("[LiveProxy] Rejecting orphan recovery for session %s: missing caller UID", sessionID)
		return
	}

	select {
	case <-cancelCh:
		log.Printf("[LiveProxy] Aborting orphan recovery for session %s: cancelled by reconnect, upload, or delete", sessionID)
		return
	default:
	}

	grace := lp.orphanGracePeriod
	if grace <= 0 {
		grace = defaultOrphanGrace
	}

	timer := time.NewTimer(grace)
	defer timer.Stop()

	select {
	case <-timer.C:
	case <-cancelCh:
		log.Printf("[LiveProxy] Aborting orphan recovery for session %s: cancelled by reconnect, upload, or delete", sessionID)
		return
	}

	select {
	case <-cancelCh:
		log.Printf("[LiveProxy] Aborting orphan recovery for session %s: cancelled by reconnect, upload, or delete", sessionID)
		return
	default:
	}

	if lp.isSessionActiveOrSuperseded(sessionID, gen) {
		log.Printf("[LiveProxy] Aborting orphan recovery for session %s: superseded by active/newer Live WebSocket connection", sessionID)
		return
	}

	lp.recoverOrphanedSessionBuf(callerCtx, sessionID, audioBuf, headerReserved)
}

func (lp *LiveProxy) recoverOrphanedSession(ctx context.Context, sessionID string, pcmBytes []byte) {
	lp.recoverOrphanedSessionBuf(ctx, sessionID, pcmBytes, false)
}

func (lp *LiveProxy) recoverOrphanedSessionBuf(ctx context.Context, sessionID string, audioBuf []byte, headerReserved bool) {
	if lp.store == nil || sessionID == "" {
		return
	}
	callerUID, _ := CallerIdentity(ctx)
	isAdmin := IsCallerAdmin(ctx)
	if callerUID == "" {
		log.Printf("[LiveProxy] Rejecting orphan recovery for session %s: missing caller UID", sessionID)
		return
	}
	readCtx, readCancel := context.WithTimeout(ctx, orphanFirestoreSaveTimeout)
	session, err := lp.store.GetSession(readCtx, sessionID)
	readCancel()
	if err != nil {
		return
	}
	if !canModifySession(session, callerUID, isAdmin) {
		log.Printf("[LiveProxy] Rejecting orphan recovery for session %s: caller %q does not own session", sessionID, callerUID)
		return
	}
	// If the mobile client already uploaded audio or finalized the session, do nothing.
	if session.Status != StatusRecording {
		return
	}

	now := time.Now().UTC()
	session.FinishedAt = &now
	session.Status = StatusFailed

	var wavBytes []byte
	var pcmLen int
	if headerReserved {
		if len(audioBuf) > wavHeaderSize {
			pcmLen = len(audioBuf) - wavHeaderSize
			writePCM16WAVHeader(audioBuf[:wavHeaderSize], uint32(pcmLen), 16000, 1)
			wavBytes = audioBuf
		}
	} else if len(audioBuf) > 0 {
		pcmLen = len(audioBuf)
		wavBytes = buildPCM16WAV(audioBuf, 16000, 1)
	}

	if len(wavBytes) > 0 && lp.audioStore != nil {
		sum := sha256.Sum256(wavBytes)
		uploadCtx, uploadCancel := context.WithTimeout(ctx, orphanUploadTimeout)
		uri, err := lp.audioStore.UploadWAV(uploadCtx, sessionID, wavBytes)
		uploadCancel()
		if err != nil {
			log.Printf("[LiveProxy] Failed uploading fallback WAV for orphaned session %s: %v", sessionID, err)
			session.Summary = "Recording ended unexpectedly; fallback audio upload failed."
		} else {
			session.AudioURL = uri
			session.AudioSHA256 = hex.EncodeToString(sum[:])
			session.AudioBytes = int64(len(wavBytes))
			session.HasAudio = true
			session.DurationSeconds = float64(pcmLen) / float64(16000*2)
			session.Summary = "Recording interrupted — audio recovered on server. Use Retry Diarization to process."
			log.Printf("[LiveProxy] Recovered %d bytes of fallback audio for orphaned session %s -> %s", pcmLen, sessionID, uri)
		}
	} else {
		session.Summary = "Recording ended unexpectedly without audio upload."
		log.Printf("[LiveProxy] Transitioned orphaned empty session %s from recording -> failed", sessionID)
	}

	saveCtx, saveCancel := context.WithTimeout(ctx, orphanFirestoreSaveTimeout)
	defer saveCancel()
	if err := lp.store.SaveSession(saveCtx, session); err != nil {
		log.Printf("[LiveProxy] Failed saving recovered orphaned session %s: %v", sessionID, err)
	}
}

func writePCM16WAVHeader(dst []byte, dataSize, sampleRate, channels uint32) {
	const bitsPerSample = 16
	byteRate := sampleRate * channels * (bitsPerSample / 8)
	blockAlign := uint16(channels * (bitsPerSample / 8))

	copy(dst[0:4], "RIFF")
	binary.LittleEndian.PutUint32(dst[4:8], 36+dataSize)
	copy(dst[8:12], "WAVE")
	copy(dst[12:16], "fmt ")
	binary.LittleEndian.PutUint32(dst[16:20], 16)
	binary.LittleEndian.PutUint16(dst[20:22], 1)
	binary.LittleEndian.PutUint16(dst[22:24], uint16(channels))
	binary.LittleEndian.PutUint32(dst[24:28], sampleRate)
	binary.LittleEndian.PutUint32(dst[28:32], byteRate)
	binary.LittleEndian.PutUint16(dst[32:34], blockAlign)
	binary.LittleEndian.PutUint16(dst[34:36], bitsPerSample)
	copy(dst[36:40], "data")
	binary.LittleEndian.PutUint32(dst[40:44], dataSize)
}

func buildPCM16WAV(pcm []byte, sampleRate, channels uint32) []byte {
	wav := make([]byte, wavHeaderSize+len(pcm))
	writePCM16WAVHeader(wav[:wavHeaderSize], uint32(len(pcm)), sampleRate, channels)
	copy(wav[wavHeaderSize:], pcm)
	return wav
}

func writeClientJSON(ctx context.Context, conn *websocket.Conn, v any) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return conn.Write(ctx, websocket.MessageText, data)
}

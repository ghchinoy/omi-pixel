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
	maxLiveFallbackPCMBytes    = 32 << 20 // 32 MB cap (~17 min of 16kHz 16-bit mono PCM)
	defaultOrphanGrace         = 15 * time.Second
	orphanUploadTimeout        = 60 * time.Second
	orphanFirestoreSaveTimeout = 15 * time.Second
	defaultLiveAudioMimeType   = "audio/pcm;rate=16000"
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
	orphanGracePeriod time.Duration
	bgWg              sync.WaitGroup

	sessionMu   sync.Mutex
	sessionGen  map[string]uint64
	activeConns map[string]int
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
		vertexAuth:        auth,
		projectID:         projectID,
		location:          location,
		liveModel:         liveModel,
		orphanGracePeriod: defaultOrphanGrace,
		sessionGen:        make(map[string]uint64),
		activeConns:       make(map[string]int),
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
	lp.sessionGen[sessionID]++
	lp.activeConns[sessionID]++
	return lp.sessionGen[sessionID]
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

func (lp *LiveProxy) isSessionActiveOrSuperseded(sessionID string, gen uint64) bool {
	if sessionID == "" {
		return false
	}
	lp.sessionMu.Lock()
	defer lp.sessionMu.Unlock()
	if lp.activeConns[sessionID] > 0 {
		return true
	}
	if gen > 0 && lp.sessionGen[sessionID] != gen {
		return true
	}
	return false
}

// SetPersistence attaches Store and AudioStore so LiveProxy can recover abandoned sessions
// when a mobile client disconnects without uploading audio.
func (lp *LiveProxy) SetPersistence(store Store, audioStore AudioStore) {
	lp.store = store
	lp.audioStore = audioStore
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
		}
	}

	if lp.vertexAuth == nil || lp.projectID == "" {
		http.Error(w, "Vertex AI credentials or GOOGLE_CLOUD_PROJECT not configured", http.StatusServiceUnavailable)
		return
	}

	// 1. Upgrade client connection
	clientConn, err := websocket.Accept(w, r, &websocket.AcceptOptions{
		InsecureSkipVerify: true,
		OriginPatterns:     []string{"*"},
	})
	if err != nil {
		log.Printf("[LiveProxy] Failed to accept client websocket: %v", err)
		return
	}
	defer func() { _ = clientConn.Close(websocket.StatusNormalClosure, "session closed") }()
	clientConn.SetReadLimit(1 << 20) // 1MB read limit for audio frames

	// Register this WS connection so any prior WS's pending orphan recovery aborts on reconnect/rotation.
	sessionGen := lp.registerLiveSession(clientSessionID)
	sessionUnregistered := false
	unregisterOnce := func() {
		if !sessionUnregistered {
			sessionUnregistered = true
			lp.unregisterLiveSession(clientSessionID)
		}
	}
	defer unregisterOnce()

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
			Error: fmt.Sprintf("Failed to connect to Vertex Live API: %v", err),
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
			Error: setupResp.Error.Message,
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
					Error: vMsg.Error.Message,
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
				Error: fmt.Sprintf("Invalid audio frame: %v", valErr),
			}); writeErr != nil {
				break
			}
			continue
		}

		if clientSessionID != "" && fallbackPCM.Len() < maxLiveFallbackPCMBytes {
			remaining := maxLiveFallbackPCMBytes - fallbackPCM.Len()
			pcmChunk := decodedPCM
			if len(pcmChunk) > remaining {
				pcmChunk = pcmChunk[:remaining]
			}
			_, _ = fallbackPCM.Write(pcmChunk)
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

	log.Printf("[LiveProxy] Live session ended (session=%q, fallbackPCMBytes=%d).", clientSessionID, fallbackPCM.Len())

	// Release active WS tracking before entering the orphan grace window.
	unregisterOnce()

	// Close WebSocket connections immediately so the client is released, while
	// keeping the HTTP request handler alive during orphan recovery so Cloud Run
	// does not throttle CPU before the fallback WAV upload & Firestore save finish.
	_ = clientConn.Close(websocket.StatusNormalClosure, "session ended")
	_ = vertexConn.Close(websocket.StatusNormalClosure, "session ended")

	// 8. Run orphan-session fallback check within the active request lifecycle
	if clientSessionID != "" && lp.store != nil {
		pcmCopy := append([]byte(nil), fallbackPCM.Bytes()...)
		lp.bgWg.Add(1)
		defer lp.bgWg.Done()
		callerCtx := ContextWithCaller(context.Background(), callerUID, callerEmail, callerRole)
		lp.waitAndRecoverOrphanedSessionGen(callerCtx, clientSessionID, sessionGen, pcmCopy)
	}
}

func (lp *LiveProxy) waitAndRecoverOrphanedSession(callerCtx context.Context, sessionID string, pcmBytes []byte) {
	lp.waitAndRecoverOrphanedSessionGen(callerCtx, sessionID, 0, pcmBytes)
}

func (lp *LiveProxy) waitAndRecoverOrphanedSessionGen(callerCtx context.Context, sessionID string, gen uint64, pcmBytes []byte) {
	callerUID, _ := CallerIdentity(callerCtx)
	isAdmin := IsCallerAdmin(callerCtx)
	if callerUID == "" {
		log.Printf("[LiveProxy] Rejecting orphan recovery for session %s: missing caller UID", sessionID)
		return
	}

	grace := lp.orphanGracePeriod
	if grace <= 0 {
		grace = defaultOrphanGrace
	}

	// Poll briefly during the grace window so normal client uploads or WS reconnects exit early.
	pollInterval := 2 * time.Second
	if grace < pollInterval {
		pollInterval = grace
	}
	deadline := time.Now().Add(grace)
	for time.Now().Before(deadline) {
		if lp.isSessionActiveOrSuperseded(sessionID, gen) {
			log.Printf("[LiveProxy] Aborting orphan recovery for session %s: superseded by active/newer Live WebSocket connection", sessionID)
			return
		}
		remaining := time.Until(deadline)
		sleepDur := pollInterval
		if remaining < sleepDur {
			sleepDur = remaining
		}
		time.Sleep(sleepDur)

		if lp.isSessionActiveOrSuperseded(sessionID, gen) {
			log.Printf("[LiveProxy] Aborting orphan recovery for session %s: superseded by active/newer Live WebSocket connection", sessionID)
			return
		}

		checkCtx, checkCancel := context.WithTimeout(context.Background(), 5*time.Second)
		session, err := lp.store.GetSession(checkCtx, sessionID)
		checkCancel()
		if err == nil {
			if !canModifySession(session, callerUID, isAdmin) {
				log.Printf("[LiveProxy] Aborting orphan recovery for session %s: caller %q does not own session", sessionID, callerUID)
				return
			}
			if session.Status != StatusRecording {
				return
			}
		}
	}

	if lp.isSessionActiveOrSuperseded(sessionID, gen) {
		log.Printf("[LiveProxy] Aborting orphan recovery for session %s: superseded by active/newer Live WebSocket connection", sessionID)
		return
	}

	lp.recoverOrphanedSession(callerCtx, sessionID, pcmBytes)
}

func (lp *LiveProxy) recoverOrphanedSession(ctx context.Context, sessionID string, pcmBytes []byte) {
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

	if len(pcmBytes) > 0 && lp.audioStore != nil {
		wavBytes := buildPCM16WAV(pcmBytes, 16000, 1)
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
			session.DurationSeconds = float64(len(pcmBytes)) / float64(16000*2)
			session.Summary = "Recording interrupted — audio recovered on server. Use Retry Diarization to process."
			log.Printf("[LiveProxy] Recovered %d bytes of fallback audio for orphaned session %s -> %s", len(pcmBytes), sessionID, uri)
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

func buildPCM16WAV(pcm []byte, sampleRate, channels uint32) []byte {
	const bitsPerSample = 16
	dataSize := uint32(len(pcm))
	byteRate := sampleRate * channels * (bitsPerSample / 8)
	blockAlign := uint16(channels * (bitsPerSample / 8))

	wav := make([]byte, 44+len(pcm))
	copy(wav[0:4], "RIFF")
	binary.LittleEndian.PutUint32(wav[4:8], 36+dataSize)
	copy(wav[8:12], "WAVE")
	copy(wav[12:16], "fmt ")
	binary.LittleEndian.PutUint32(wav[16:20], 16)
	binary.LittleEndian.PutUint16(wav[20:22], 1)
	binary.LittleEndian.PutUint16(wav[22:24], uint16(channels))
	binary.LittleEndian.PutUint32(wav[24:28], sampleRate)
	binary.LittleEndian.PutUint32(wav[28:32], byteRate)
	binary.LittleEndian.PutUint16(wav[32:34], blockAlign)
	binary.LittleEndian.PutUint16(wav[34:36], bitsPerSample)
	copy(wav[36:40], "data")
	binary.LittleEndian.PutUint32(wav[40:44], dataSize)
	copy(wav[44:], pcm)
	return wav
}

func writeClientJSON(ctx context.Context, conn *websocket.Conn, v any) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return conn.Write(ctx, websocket.MessageText, data)
}

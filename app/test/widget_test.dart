import 'dart:async';
import 'dart:convert';
import 'dart:io';
import 'dart:typed_data';
import 'package:flutter/semantics.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter_foreground_task/flutter_foreground_task.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:intl/intl.dart';
import 'package:just_audio/just_audio.dart';
import 'package:shared_preferences/shared_preferences.dart';
import 'package:web_socket_channel/web_socket_channel.dart';

import 'package:omi_pixel/models/device.dart';
import 'package:omi_pixel/models/segment.dart';
import 'package:omi_pixel/models/session.dart';
import 'package:omi_pixel/services/api_client.dart';
import 'package:omi_pixel/services/audio_decoder.dart';
import 'package:omi_pixel/services/auth_service.dart';
import 'package:omi_pixel/services/ble_service.dart';
import 'package:omi_pixel/services/diagnostic_log_service.dart';
import 'package:omi_pixel/services/gemini_live_service.dart';
import 'package:omi_pixel/services/omi_ble_protocol.dart';
import 'package:omi_pixel/services/recording_file_store.dart';
import 'package:omi_pixel/services/session_manager.dart';
import 'package:omi_pixel/services/settings_service.dart';
import 'package:omi_pixel/theme/lustrous_theme.dart';
import 'package:omi_pixel/ui/home_screen.dart';
import 'package:omi_pixel/ui/live_screen.dart';
import 'package:omi_pixel/ui/session_detail_screen.dart';
import 'package:omi_pixel/ui/settings_screen.dart';
import 'package:omi_pixel/ui/widgets/accessible_audio_scrubber.dart';
import 'package:omi_pixel/ui/widgets/transcript_segment_tile.dart';

void main() {
  group('Models & Codec Tests', () {
    test('DeviceCodec fromId maps correctly', () {
      expect(DeviceCodec.fromId(20), DeviceCodec.opusDevKit);
      expect(DeviceCodec.fromId(21), DeviceCodec.opusCV1);
      expect(DeviceCodec.fromId(0), DeviceCodec.pcm16);
      expect(DeviceCodec.fromId(1), DeviceCodec.pcm8);
      expect(DeviceCodec.fromId(99), DeviceCodec.unknown);

      expect(DeviceCodec.opusDevKit.isOpus, isTrue);
      expect(DeviceCodec.opusCV1.isOpus, isTrue);
      expect(DeviceCodec.pcm16.isOpus, isFalse);
    });

    test('Segment and Session serialization', () {
      final seg = Segment(
        speaker: 'Speaker 1',
        speakerId: 0,
        text: 'Testing live streaming transcript with Gemini 3.5.',
        start: 0.0,
        end: 4.5,
      );

      final segJson = seg.toJson();
      expect(segJson['speaker'], 'Speaker 1');
      expect(segJson['speaker_id'], 0);
      expect(segJson['start'], 0.0);
      expect(segJson['end'], 4.5);

      final parsedSeg = Segment.fromJson(segJson);
      expect(parsedSeg.text, seg.text);
      expect(parsedSeg.speaker, seg.speaker);

      final session = Session(
        id: 'sess_test_1',
        deviceId: 'omi_devkit_01',
        title: 'Project Sync',
        summary: 'Discussion about Gemini 3.5 Transcribe Live integration.',
        status: SessionStatus.completed,
        language: 'en',
        transcriptionMode: 'smart',
        smartTranscript: 'Let us meet Thursday at 3:00 p.m.',
        durationSeconds: 120.0,
        startedAt: DateTime.utc(2026, 8, 29, 10, 0),
        createdAt: DateTime.utc(2026, 8, 29, 10, 0),
        segments: [seg],
      );

      final sessionJson = session.toJson();
      expect(sessionJson['id'], 'sess_test_1');
      expect(sessionJson['status'], 'completed');
      expect((sessionJson['segments'] as List).length, 1);

      final parsedSession = Session.fromJson(sessionJson);
      expect(parsedSession.id, session.id);
      expect(parsedSession.status, SessionStatus.completed);
      expect(parsedSession.transcriptionMode, 'smart');
      expect(parsedSession.smartTranscript, 'Let us meet Thursday at 3:00 p.m.');
      expect(parsedSession.isSmartMode, isTrue);
      expect(parsedSession.segments.first.speaker, 'Speaker 1');
      expect(parsedSession.startedAt.isUtc, isFalse);
      expect(parsedSession.createdAt.isUtc, isFalse);
      expect(parsedSession.startedAt, DateTime.utc(2026, 8, 29, 10, 0).toLocal());
      expect(
        DateFormat('MMM dd, HH:mm').format(parsedSession.startedAt),
        DateFormat('MMM dd, HH:mm').format(DateTime.utc(2026, 8, 29, 10, 0).toLocal()),
      );
    });

    test('SettingsService liveTranscriptionMode and summaryModel default and save', () async {
      SharedPreferences.setMockInitialValues({});
      await SettingsService.instance.init();

      expect(SettingsService.instance.liveTranscriptionMode, 'verbatim');
      SettingsService.instance.liveTranscriptionMode = 'smart';
      expect(SettingsService.instance.liveTranscriptionMode, 'smart');

      expect(SettingsService.instance.summaryModel, SettingsService.serverDefaultSummaryModel);
      expect(SettingsService.instance.isServerDefaultSummaryModel, isTrue);
      SettingsService.instance.summaryModel = 'gemini-helium';
      expect(SettingsService.instance.summaryModel, 'gemini-helium');
      expect(SettingsService.instance.isServerDefaultSummaryModel, isFalse);
      SettingsService.instance.summaryModel = 'gemini-4-hydrogen';
      expect(SettingsService.instance.summaryModel, 'gemini-4-hydrogen');
      SettingsService.instance.summaryModel = 'gemini-3.8-flash';
      expect(SettingsService.instance.summaryModel, 'gemini-3.8-flash');
      // Unknown model falls back safely to server default ('auto')
      SettingsService.instance.summaryModel = 'unknown-model';
      expect(SettingsService.instance.summaryModel, SettingsService.serverDefaultSummaryModel);
      expect(SettingsService.instance.isServerDefaultSummaryModel, isTrue);

      expect(SettingsService.instance.themeModePreference, 'system');
      expect(SettingsService.instance.themeModeNotifier.value, ThemeMode.system);
      SettingsService.instance.themeModePreference = 'light';
      expect(SettingsService.instance.themeModeNotifier.value, ThemeMode.light);
      SettingsService.instance.themeModePreference = 'dark';
      expect(SettingsService.instance.themeModeNotifier.value, ThemeMode.dark);
    });

    test('LustrousTheme provides Mineral Slate light and Obsidian Slate dark tokens', () {
      final light = LustrousTheme.light();
      final dark = LustrousTheme.dark();

      expect(light.colorScheme.primary, const Color(0xFF1D4ED8));
      expect(light.scaffoldBackgroundColor, const Color(0xFFF8FAFC));
      expect(dark.colorScheme.primary, const Color(0xFF93C5FD));
      expect(dark.scaffoldBackgroundColor, const Color(0xFF0B0F17));

      final lightColors = light.extension<LustrousColors>()!;
      final darkColors = dark.extension<LustrousColors>()!;
      expect(lightColors.speakerPalette, hasLength(6));
      expect(darkColors.speakerPalette, hasLength(6));
    });

    test('GeminiLiveService.buildLiveProxyUri never embeds access_token in query string', () {
      final uri = GeminiLiveService.buildLiveProxyUri(
        'https://omi-pixel.example.run.app/',
        language: 'en',
        mode: 'smart',
        sessionId: 'sess_abc',
      );
      expect(uri.scheme, 'wss');
      expect(uri.path, '/api/live');
      expect(uri.queryParameters['lang'], 'en');
      expect(uri.queryParameters['mode'], 'smart');
      expect(uri.queryParameters['session'], 'sess_abc');
      expect(uri.queryParameters.containsKey('access_token'), isFalse);
    });

    test('OmiButtonEvent.parsePayload decodes little-endian uint32 event codes', () {
      final single = OmiButtonEvent.parsePayload(
        [1, 0, 0, 0, 0, 0, 0, 0],
        lifecycleState: AppLifecycleState.resumed,
      );
      expect(single, isNotNull);
      expect(single!.rawCode, 1);
      expect(single.type, OmiButtonEventType.singleTap);
      expect(single.lifecycleState, AppLifecycleState.resumed);
      expect(single.hexBytes, '01 00 00 00 00 00 00 00');

      final dbl = OmiButtonEvent.parsePayload([2, 0, 0, 0, 0, 0, 0, 0]);
      expect(dbl?.type, OmiButtonEventType.doubleTap);

      final lng = OmiButtonEvent.parsePayload([3, 0, 0, 0, 0, 0, 0, 0]);
      expect(lng?.type, OmiButtonEventType.longTap);

      final rel = OmiButtonEvent.parsePayload([5, 0, 0, 0, 0, 0, 0, 0]);
      expect(rel?.type, OmiButtonEventType.release);

      expect(OmiButtonEvent.parsePayload([1, 0]), isNull);
    });

    test('stripOmiPacketHeader removes 3-byte BLE sequence header and detects Omi devices', () {
      expect(stripOmiPacketHeader([1, 2, 3, 0xAA, 0xBB]), [0xAA, 0xBB]);
      expect(stripOmiPacketHeader([1, 2, 3]), isEmpty);
      expect(stripOmiPacketHeader([1]), isEmpty);

      expect(OmiBleTransport.isLikelyOmiDevice('Omi CV1', const []), isTrue);
      expect(OmiBleTransport.isLikelyOmiDevice('DevKit 2', const []), isTrue);
      expect(OmiBleTransport.isLikelyOmiDevice('Random Speaker', const []), isFalse);
    });

    test('AuthService.configureFromBackend parses /api/client-config and persists runtime Firebase options', () async {
      SharedPreferences.setMockInitialValues({});
      String? initializedProjectId;

      final ok = await AuthService.instance.configureFromBackend(
        'https://omi-pixel.example.run.app/',
        httpGet: (uri) async {
          expect(uri.toString(), 'https://omi-pixel.example.run.app/api/client-config');
          return http.Response(
            jsonEncode({
              'project_id': 'self-hosted-proj',
              'api_key': 'pub-key-123',
              'app_id': '1:555:web:xyz',
              'messaging_sender_id': '555',
              'auth_domain': 'self-hosted-proj.firebaseapp.com',
              'storage_bucket': 'self-hosted-proj.firebasestorage.app',
              'auth_disabled': false,
            }),
            200,
          );
        },
        initializeFirebase: (opts) async {
          initializedProjectId = opts.projectId;
        },
      );

      expect(ok, isTrue);
      expect(initializedProjectId, 'self-hosted-proj');
      expect(AuthService.instance.usedRuntimeConfig, isTrue);

      // auth_disabled=true returns null options cleanly
      expect(
        AuthService.parseClientConfigJson({'auth_disabled': true, 'project_id': 'p', 'api_key': 'k', 'app_id': 'a'}),
        isNull,
      );
    });

    test('SessionManager.handleHardwareButtonEvent enforces unlock, debounce, and haptic actions', () async {
      final sm = SessionManager.instance;
      sm.setRecordingStateForTesting(false);
      sm.resetHardwareButtonDebounceForTesting();
      addTearDown(() {
        sm.setRecordingStateForTesting(false);
        sm.resetHardwareButtonDebounceForTesting();
      });

      final t0 = DateTime(2026, 11, 23, 15, 40, 0);
      int startCalls = 0;
      int stopCalls = 0;
      int startHaptics = 0;
      int stopHaptics = 0;

      // 1. Locked device blocks single-tap start
      final lockedRes = await sm.handleHardwareButtonEvent(
        OmiButtonEvent.parsePayload([1, 0, 0, 0, 0, 0, 0, 0])!,
        featureEnabled: true,
        nowOverride: t0,
        isDeviceLocked: () async => true,
        startRecordingFn: () async {
          startCalls++;
          return true;
        },
      );
      expect(lockedRes, 'blocked_locked');
      expect(startCalls, 0);

      // 2. Unlocked device starts recording + plays 1x haptic
      final startedRes = await sm.handleHardwareButtonEvent(
        OmiButtonEvent.parsePayload([1, 0, 0, 0, 0, 0, 0, 0])!,
        featureEnabled: true,
        nowOverride: t0,
        isDeviceLocked: () async => false,
        startRecordingFn: () async {
          startCalls++;
          sm.setRecordingStateForTesting(true);
          return true;
        },
        playStartHaptic: () async {
          startHaptics++;
          return true;
        },
      );
      expect(startedRes, 'started');
      expect(startCalls, 1);
      expect(startHaptics, 1);

      // 3. Release event (code 5) & rapid bounce within 1.5s are ignored/debounced
      final releaseRes = await sm.handleHardwareButtonEvent(
        OmiButtonEvent.parsePayload([5, 0, 0, 0, 0, 0, 0, 0])!,
        featureEnabled: true,
        nowOverride: t0.add(const Duration(milliseconds: 50)),
      );
      expect(releaseRes, isNull);

      final bouncedRes = await sm.handleHardwareButtonEvent(
        OmiButtonEvent.parsePayload([2, 0, 0, 0, 0, 0, 0, 0])!,
        featureEnabled: true,
        nowOverride: t0.add(const Duration(milliseconds: 500)),
      );
      expect(bouncedRes, 'debounced');

      // 4. Double tap after debounce stops recording (even if locked) + plays 2x haptic
      final stoppedRes = await sm.handleHardwareButtonEvent(
        OmiButtonEvent.parsePayload([2, 0, 0, 0, 0, 0, 0, 0])!,
        featureEnabled: true,
        nowOverride: t0.add(const Duration(seconds: 2)),
        isDeviceLocked: () async => true,
        stopRecordingFn: () async {
          stopCalls++;
          sm.setRecordingStateForTesting(false);
          return null;
        },
        playStopHaptic: () async {
          stopHaptics++;
          return true;
        },
      );
      expect(stoppedRes, 'stopped');
      expect(stopCalls, 1);
      expect(stopHaptics, 1);

      // 5. Disabled setting ignores all button events
      final disabledRes = await sm.handleHardwareButtonEvent(
        OmiButtonEvent.parsePayload([1, 0, 0, 0, 0, 0, 0, 0])!,
        featureEnabled: false,
        nowOverride: t0.add(const Duration(seconds: 5)),
        isDeviceLocked: () async => false,
        startRecordingFn: () async {
          startCalls++;
          return true;
        },
      );
      expect(disabledRes, isNull);
      expect(startCalls, 1);
    });
  });

  group('AudioDecoder Tests', () {
    test('createWav generates valid 44-byte RIFF header', () {
      final fakePcm = Uint8List(32000); // 1 second of 16kHz 16-bit mono
      final wav = AudioDecoder.createWav(fakePcm, sampleRate: 16000, channels: 1, bitsPerSample: 16);

      expect(wav.length, 44 + 32000);
      // "RIFF"
      expect(String.fromCharCodes(wav.sublist(0, 4)), 'RIFF');
      // "WAVE"
      expect(String.fromCharCodes(wav.sublist(8, 12)), 'WAVE');
      // "fmt "
      expect(String.fromCharCodes(wav.sublist(12, 16)), 'fmt ');
      // "data"
      expect(String.fromCharCodes(wav.sublist(36, 40)), 'data');
    });
  });

  group('UI Widget Tests', () {
    testWidgets('SessionDetailScreen renders speaker turns and summary', (WidgetTester tester) async {
      SharedPreferences.setMockInitialValues({});
      await SettingsService.instance.init();

      final session = Session(
        id: 'sess_123',
        deviceId: 'omi_dev',
        title: 'Architecture Review',
        summary: 'Reviewed Cloud Run Go backend and Pixel 11 Flutter client.',
        status: SessionStatus.completed,
        durationSeconds: 15.0,
        startedAt: DateTime.now(),
        createdAt: DateTime.now(),
        segments: [
          Segment(
            speaker: 'Speaker 1',
            speakerId: 0,
            text: 'Let us deploy the Go service on Cloud Run.',
            start: 0.0,
            end: 5.0,
          ),
          Segment(
            speaker: 'Speaker 2',
            speakerId: 1,
            text: 'And connect the Omi hardware over BLE.',
            start: 5.2,
            end: 10.0,
          ),
        ],
      );

      await tester.pumpWidget(
        MaterialApp(
          home: SessionDetailScreen(session: session),
        ),
      );

      expect(find.text('Architecture Review'), findsWidgets);
      expect(find.text('Reviewed Cloud Run Go backend and Pixel 11 Flutter client.'), findsOneWidget);
      expect(find.text('Speaker 1'), findsOneWidget);
      expect(find.text('Speaker 2'), findsOneWidget);
      expect(find.text('Let us deploy the Go service on Cloud Run.'), findsOneWidget);
      expect(find.text('And connect the Omi hardware over BLE.'), findsOneWidget);
    });

    testWidgets('SessionDetailScreen shows SMART badge and toggles Smart Transcript vs Diarized Turns', (WidgetTester tester) async {
      SharedPreferences.setMockInitialValues({});
      await SettingsService.instance.init();

      final session = Session(
        id: 'sess_smart_ui',
        deviceId: 'omi_cv1',
        title: 'Design Review Scheduling',
        summary: 'Scheduled the design review for Thursday at 3:00 p.m.',
        status: SessionStatus.completed,
        transcriptionMode: 'smart',
        smartTranscript: 'Let us schedule the design review for Thursday at 3:00 p.m.',
        durationSeconds: 8.0,
        startedAt: DateTime.now(),
        createdAt: DateTime.now(),
        segments: [
          Segment(
            speaker: 'Speaker 1',
            speakerId: 0,
            text: 'Let us schedule the design review for Tuesday. Wait, no, Thursday at 3:00 p.m.',
            start: 0.0,
            end: 8.0,
          ),
        ],
      );

      await tester.pumpWidget(
        MaterialApp(
          theme: LustrousTheme.light(),
          home: SessionDetailScreen(session: session),
        ),
      );
      await tester.pump();

      // Defaults to Smart Transcript view with SMART badge visible
      expect(find.text('SMART'), findsOneWidget);
      expect(find.text('Let us schedule the design review for Thursday at 3:00 p.m.'), findsOneWidget);
      expect(find.textContaining('Wait, no'), findsNothing);

      // Toggle to Diarized turns view
      await tester.tap(find.text('Diarized (1)'));
      await tester.pumpAndSettle();

      expect(find.text('Speaker 1'), findsOneWidget);
      expect(find.textContaining('Wait, no'), findsOneWidget);
    });
  });

  group('Localhost Cleartext Audio & Playback Error Tests', () {
    test('AndroidManifest references release-strict network_security_config with debug-only loopback override', () {
      final manifest = File('android/app/src/main/AndroidManifest.xml').readAsStringSync();
      expect(
        manifest,
        contains('android:networkSecurityConfig="@xml/network_security_config"'),
      );
      expect(manifest, isNot(contains('android:usesCleartextTraffic="true"')));

      final debugManifest = File('android/app/src/debug/AndroidManifest.xml').readAsStringSync();
      final profileManifest = File('android/app/src/profile/AndroidManifest.xml').readAsStringSync();
      expect(debugManifest, isNot(contains('networkSecurityConfig')));
      expect(debugManifest, isNot(contains('usesCleartextTraffic')));
      expect(profileManifest, isNot(contains('networkSecurityConfig')));
      expect(profileManifest, isNot(contains('usesCleartextTraffic')));

      final releaseConfigFile = File('android/app/src/main/res/xml/network_security_config.xml');
      expect(releaseConfigFile.existsSync(), isTrue);
      final releaseConfig = releaseConfigFile.readAsStringSync();
      expect(releaseConfig, contains('<base-config cleartextTrafficPermitted="false"'));
      expect(releaseConfig, isNot(contains('cleartextTrafficPermitted="true"')));

      final debugConfigFile = File('android/app/src/debug/res/xml/network_security_config.xml');
      expect(debugConfigFile.existsSync(), isTrue);
      final debugConfig = debugConfigFile.readAsStringSync();
      expect(debugConfig, contains('<base-config cleartextTrafficPermitted="false"'));
      expect(debugConfig, contains('<domain-config cleartextTrafficPermitted="true">'));
      expect(debugConfig, contains('<domain includeSubdomains="false">localhost</domain>'));
      expect(debugConfig, contains('<domain includeSubdomains="false">127.0.0.1</domain>'));
      expect(debugConfig, contains('<domain includeSubdomains="false">::1</domain>'));
      expect(debugConfig, contains('<domain includeSubdomains="false">10.0.2.2</domain>'));
    });

    testWidgets('SessionDetailScreen logs audio load failure to DiagnosticLogService and Retry restores playback', (WidgetTester tester) async {
      SharedPreferences.setMockInitialValues({'cloud_run_url': 'http://localhost:8080'});
      await SettingsService.instance.init();
      await DiagnosticLogService.instance.resetForTesting();
      addTearDown(() => DiagnosticLogService.instance.resetForTesting());

      final session = Session(
        id: 'sess_audio_err',
        deviceId: 'omi_dev',
        title: 'Local USB Playback Test',
        summary: 'Verifying audio error logging and retry.',
        status: SessionStatus.completed,
        hasAudio: true,
        audioUrl: '/api/sessions/sess_audio_err/audio',
        durationSeconds: 30.0,
        startedAt: DateTime.now(),
        createdAt: DateTime.now(),
        segments: [
          Segment(
            speaker: 'Speaker 1',
            speakerId: 0,
            text: 'Testing localhost playback.',
            start: 0.0,
            end: 5.0,
          ),
        ],
      );

      int attempts = 0;
      String? requestedUrl;
      final forceRefreshCalls = <bool>[];
      final receivedHeaders = <Map<String, String>?>[];

      await tester.pumpWidget(
        MaterialApp(
          theme: LustrousTheme.light(),
          home: SessionDetailScreen(
            session: session,
            tokenProvider: ({bool forceRefresh = false}) async {
              forceRefreshCalls.add(forceRefresh);
              return forceRefresh ? 'fresh-jwt-token' : 'stale-jwt-token';
            },
            audioLoader: (url, {headers}) async {
              attempts++;
              requestedUrl = url;
              receivedHeaders.add(headers);
              if (attempts == 1) {
                throw Exception('Cleartext HTTP traffic to localhost not permitted');
              }
            },
          ),
        ),
      );
      await tester.pumpAndSettle();

      // Lazy preload: mounting makes 0 audio calls and renders player ready on demand
      expect(attempts, 0);
      expect(find.text('Session Recording (16kHz WAV)'), findsOneWidget);
      expect(find.byIcon(Icons.play_circle_fill), findsOneWidget);

      // Tap Play to trigger on-demand audio load (first attempt fails)
      await tester.tap(find.byIcon(Icons.play_circle_fill));
      await tester.pumpAndSettle();

      expect(attempts, 1);
      expect(forceRefreshCalls, [false]);
      expect(receivedHeaders.first?['Authorization'], 'Bearer stale-jwt-token');
      expect(requestedUrl, 'http://localhost:8080/api/sessions/sess_audio_err/audio');
      expect(
        DiagnosticLogService.instance.entries.any(
          (line) =>
              line.contains('[ERROR]') &&
              line.contains('[SessionDetail]') &&
              line.contains('Cleartext HTTP traffic to localhost not permitted'),
        ),
        isTrue,
      );

      expect(find.text('Session Recording (16kHz WAV)'), findsOneWidget);
      expect(
        find.textContaining('Cleartext HTTP traffic to localhost not permitted'),
        findsOneWidget,
      );
      expect(find.text('Retry'), findsOneWidget);
      expect(find.byIcon(Icons.play_circle_fill), findsNothing);

      // Tap Retry to recover playback (should force-refresh the auth token)
      await tester.tap(find.text('Retry'));
      await tester.pumpAndSettle();

      expect(attempts, 2);
      expect(forceRefreshCalls, [false, true]);
      expect(receivedHeaders.last?['Authorization'], 'Bearer fresh-jwt-token');
      expect(find.text('Retry'), findsNothing);
      expect(
        find.textContaining('Cleartext HTTP traffic to localhost not permitted'),
        findsNothing,
      );
      expect(find.byIcon(Icons.play_circle_fill), findsOneWidget);
      expect(find.byType(Slider), findsOneWidget);
      expect(find.text('Tap turn to listen'), findsOneWidget);
    });

    testWidgets('SessionDetailScreen hides audio card when session has no audio or cloudRunUrl is empty', (WidgetTester tester) async {
      int attempts = 0;

      // Case 1: cloudRunUrl is empty even though hasAudio is true
      SharedPreferences.setMockInitialValues({});
      await SettingsService.instance.init();

      final sessionWithAudio = Session(
        id: 'sess_no_url',
        deviceId: 'omi_dev',
        title: 'No URL Session',
        status: SessionStatus.completed,
        hasAudio: true,
        audioUrl: '/api/sessions/sess_no_url/audio',
        startedAt: DateTime.now(),
        createdAt: DateTime.now(),
      );

      await tester.pumpWidget(
        MaterialApp(
          theme: LustrousTheme.light(),
          home: SessionDetailScreen(
            session: sessionWithAudio,
            audioLoader: (url, {headers}) async {
              attempts++;
            },
          ),
        ),
      );
      await tester.pumpAndSettle();

      expect(attempts, 0);
      expect(find.text('Session Recording (16kHz WAV)'), findsNothing);

      // Case 2: cloudRunUrl configured but session has no audio
      SharedPreferences.setMockInitialValues({'cloud_run_url': 'http://localhost:8080'});
      await SettingsService.instance.init();

      final sessionNoAudio = Session(
        id: 'sess_no_audio',
        deviceId: 'omi_dev',
        title: 'No Audio Session',
        status: SessionStatus.completed,
        hasAudio: false,
        audioUrl: '',
        startedAt: DateTime.now(),
        createdAt: DateTime.now(),
      );

      await tester.pumpWidget(
        MaterialApp(
          theme: LustrousTheme.light(),
          home: SessionDetailScreen(
            session: sessionNoAudio,
            audioLoader: (url, {headers}) async {
              attempts++;
            },
          ),
        ),
      );
      await tester.pumpAndSettle();

      expect(attempts, 0);
      expect(find.text('Session Recording (16kHz WAV)'), findsNothing);
    });

    testWidgets('SessionDetailScreen hides Retry and shows progress while retry is in flight', (WidgetTester tester) async {
      SharedPreferences.setMockInitialValues({'cloud_run_url': 'http://localhost:8080'});
      await SettingsService.instance.init();
      await DiagnosticLogService.instance.resetForTesting();
      addTearDown(() => DiagnosticLogService.instance.resetForTesting());

      final retryCompleter = Completer<void>();
      int attempts = 0;

      final session = Session(
        id: 'sess_inflight_retry',
        deviceId: 'omi_dev',
        title: 'In-flight Retry Session',
        status: SessionStatus.completed,
        hasAudio: true,
        audioUrl: '/api/sessions/sess_inflight_retry/audio',
        durationSeconds: 12.0,
        startedAt: DateTime.now(),
        createdAt: DateTime.now(),
      );

      await tester.pumpWidget(
        MaterialApp(
          theme: LustrousTheme.light(),
          home: SessionDetailScreen(
            session: session,
            audioLoader: (url, {headers}) async {
              attempts++;
              if (attempts == 1) {
                throw Exception('Temporary connection reset');
              }
              await retryCompleter.future;
            },
          ),
        ),
      );
      await tester.pumpAndSettle();

      // Lazy preload: mounting makes 0 audio calls
      expect(attempts, 0);
      expect(find.byIcon(Icons.play_circle_fill), findsOneWidget);

      // Tap Play to trigger initial failing load
      await tester.tap(find.byIcon(Icons.play_circle_fill));
      await tester.pumpAndSettle();

      expect(attempts, 1);
      expect(find.text('Retry'), findsOneWidget);

      await tester.tap(find.text('Retry'));
      await tester.pump();

      expect(attempts, 2);
      expect(find.text('Retry'), findsNothing);
      expect(find.byType(CircularProgressIndicator), findsWidgets);

      retryCompleter.complete();
      await tester.pumpAndSettle();

      expect(find.byIcon(Icons.play_circle_fill), findsOneWidget);
      expect(find.text('Retry'), findsNothing);
    });
  });

  group('Background Foreground Service Tests', () {
    test('AndroidManifest registers ForegroundService with connectedDevice|microphone', () {
      final manifest = File('android/app/src/main/AndroidManifest.xml').readAsStringSync();
      expect(
        manifest,
        contains('android:name="com.pravera.flutter_foreground_task.service.ForegroundService"'),
      );
      expect(
        manifest,
        contains('android:foregroundServiceType="connectedDevice|microphone"'),
      );
      expect(manifest, contains('android:exported="false"'));
    });

    test('startForegroundRecordingService succeeds and clears previous error', () async {
      final ok = await SessionManager.instance.startForegroundRecordingService(
        checkNotificationPermission: () async => NotificationPermission.granted,
        isRunningService: () async => false,
        startService: () async => const ServiceRequestSuccess(),
      );

      expect(ok, isTrue);
      expect(SessionManager.instance.lastForegroundServiceError, isNull);
    });

    test('startForegroundRecordingService surfaces ServiceRequestFailure via warningStream', () async {
      final warnings = <String>[];
      final sub = SessionManager.instance.warningStream.listen(warnings.add);
      addTearDown(sub.cancel);

      final ok = await SessionManager.instance.startForegroundRecordingService(
        checkNotificationPermission: () async => NotificationPermission.granted,
        isRunningService: () async => false,
        startService: () async => ServiceRequestFailure(error: Exception('FGS denied')),
      );

      await Future<void>.delayed(Duration.zero);
      expect(ok, isFalse);
      expect(SessionManager.instance.lastForegroundServiceError, contains('FGS denied'));
      expect(warnings, hasLength(1));
      expect(warnings.first, contains('FGS denied'));
    });

    test('startForegroundRecordingService surfaces thrown exception instead of swallowing', () async {
      final warnings = <String>[];
      final sub = SessionManager.instance.warningStream.listen(warnings.add);
      addTearDown(sub.cancel);

      final ok = await SessionManager.instance.startForegroundRecordingService(
        checkNotificationPermission: () async => NotificationPermission.denied,
        requestNotificationPermission: () async => NotificationPermission.denied,
        isRunningService: () async => false,
        startService: () async => throw StateError('Manifest service missing'),
      );

      await Future<void>.delayed(Duration.zero);
      expect(ok, isFalse);
      expect(SessionManager.instance.lastForegroundServiceError, contains('Manifest service missing'));
      expect(warnings, hasLength(1));
    });
  });

  group('LiveScreen PopScope & Zero-Audio Finalization Tests', () {
    testWidgets('LiveScreen guards back navigation with PopScope confirmation dialog', (WidgetTester tester) async {
      await tester.pumpWidget(
        MaterialApp(
          home: Builder(
            builder: (ctx) => Scaffold(
              body: ElevatedButton(
                onPressed: () => Navigator.push(
                  ctx,
                  MaterialPageRoute(builder: (_) => const LiveScreen()),
                ),
                child: const Text('Open Live'),
              ),
            ),
          ),
        ),
      );

      await tester.tap(find.text('Open Live'));
      await tester.pump();
      await tester.pump(const Duration(milliseconds: 300));
      expect(find.byType(LiveScreen), findsOneWidget);

      // Verify PopScope(canPop: false) wraps LiveScreen
      final popScope = tester.widget<PopScope<dynamic>>(
        find.byWidgetPredicate((w) => w is PopScope),
      );
      expect(popScope.canPop, isFalse);

      // Trigger system back gesture — should show confirmation dialog instead of popping
      await tester.binding.handlePopRoute();
      await tester.pump();
      await tester.pump(const Duration(milliseconds: 200));

      expect(find.text('Recording in Progress'), findsOneWidget);
      expect(find.text('Stay'), findsOneWidget);
      expect(find.text('Minimize'), findsOneWidget);
      expect(find.text('Finish & Diarize'), findsOneWidget);

      // Tapping Stay dismisses dialog and keeps LiveScreen active
      await tester.tap(find.text('Stay'));
      await tester.pump();
      await tester.pump(const Duration(milliseconds: 200));
      expect(find.text('Recording in Progress'), findsNothing);
      expect(find.byType(LiveScreen), findsOneWidget);

      // Tapping Minimize button pops LiveScreen cleanly without stopping recording
      await tester.tap(find.byTooltip('Minimize (keep recording)'));
      await tester.pump();
      await tester.pump(const Duration(milliseconds: 500));
      await tester.pump();
      expect(find.byType(LiveScreen), findsNothing);
    });

    testWidgets('HomeScreen differentiates idle vs active recording state', (WidgetTester tester) async {
      SharedPreferences.setMockInitialValues({});
      await SettingsService.instance.init();
      SessionManager.instance.setRecordingStateForTesting(false);
      addTearDown(() => SessionManager.instance.setRecordingStateForTesting(false));

      await tester.pumpWidget(
        const MaterialApp(home: HomeScreen()),
      );
      await tester.pump();

      // Idle state shows Start Conversation
      expect(find.text('Start Conversation'), findsOneWidget);
      expect(find.text('Return to Live Recording'), findsNothing);

      // Active recording state shows Recording in Progress banner + live timer + Return CTA
      SessionManager.instance.setRecordingStateForTesting(true, elapsedSeconds: 65);
      await tester.pump();
      await tester.pump();

      expect(find.text('Recording in Progress'), findsOneWidget);
      expect(find.text('01:05'), findsOneWidget);
      expect(find.text('Return to Live Recording'), findsOneWidget);
      expect(find.text('Start Conversation'), findsNothing);
    });

    testWidgets('Long-pressing Start Conversation switches Verbatim to Smart mode without narrow-screen overflow', (WidgetTester tester) async {
      SharedPreferences.setMockInitialValues({});
      await SettingsService.instance.init();
      SessionManager.instance.setRecordingStateForTesting(false);

      tester.view.physicalSize = const Size(360, 780);
      tester.view.devicePixelRatio = 1.0;
      addTearDown(tester.view.resetPhysicalSize);
      addTearDown(tester.view.resetDevicePixelRatio);

      await tester.pumpWidget(
        MaterialApp(
          theme: LustrousTheme.light(),
          home: const HomeScreen(),
        ),
      );
      await tester.pump();

      expect(SettingsService.instance.liveTranscriptionMode, 'verbatim');
      expect(find.text('Live Mode: Verbatim • Switch'), findsOneWidget);

      await tester.longPress(find.text('Start Conversation'));
      await tester.pumpAndSettle();

      expect(find.text('Live Transcription Mode'), findsOneWidget);
      expect(find.text('Smart (Inline Self-Corrections)'), findsOneWidget);

      await tester.tap(find.text('Smart (Inline Self-Corrections)'));
      await tester.pumpAndSettle();

      expect(SettingsService.instance.liveTranscriptionMode, 'smart');
      expect(find.text('Live Mode: Smart • Switch'), findsOneWidget);
      expect(tester.takeException(), isNull);
    });

    test('finalizeStoppedSession with 0 audio and live transcript saves completed segments to backend', () async {
      SharedPreferences.setMockInitialValues({});
      String? savedStatus;
      List<Segment> savedSegments = const [];

      final baseSession = Session(
        id: 'sess_zero_with_text',
        deviceId: 'omi_1',
        title: 'Quick Note',
        status: SessionStatus.recording,
        startedAt: DateTime.now(),
        createdAt: DateTime.now(),
      );

      final result = await SessionManager.instance.finalizeStoppedSession(
        session: baseSession,
        wavBytes: AudioDecoder.createWav(Uint8List(0)), // 44 bytes (0 PCM)
        liveTranscript: 'Hello from live stream',
        finishTime: DateTime.now(),
        durationSec: 12.0,
        apiConfigured: true,
        saveSegments: (id, segs, {title = '', summary = '', status}) async {
          savedSegments = segs;
          savedStatus = status;
          return true;
        },
      );

      expect(result.status, SessionStatus.completed);
      expect(result.segments, hasLength(1));
      expect(result.segments.first.text, 'Hello from live stream');
      expect(savedStatus, 'completed');
      expect(savedSegments, hasLength(1));
    });

    test('finalizeStoppedSession with 0 audio and 0 transcript marks session failed in backend', () async {
      SharedPreferences.setMockInitialValues({});
      String? savedStatus;
      String? savedSummary;

      final baseSession = Session(
        id: 'sess_zero_empty',
        deviceId: 'omi_1',
        title: 'Dropped BLE',
        status: SessionStatus.recording,
        startedAt: DateTime.now(),
        createdAt: DateTime.now(),
      );

      final result = await SessionManager.instance.finalizeStoppedSession(
        session: baseSession,
        wavBytes: AudioDecoder.createWav(Uint8List(0)), // 44 bytes (0 PCM)
        liveTranscript: '',
        finishTime: DateTime.now(),
        durationSec: 8.0,
        apiConfigured: true,
        saveSegments: (id, segs, {title = '', summary = '', status}) async {
          savedStatus = status;
          savedSummary = summary;
          return true;
        },
      );

      expect(result.status, SessionStatus.failed);
      expect(savedStatus, 'failed');
      expect(savedSummary, contains('No audio'));
    });
  });

  group('Disk-Backed PCM/WAV & Pending Upload Queue Tests', () {
    test('RecordingFileStore streams PCM to disk, finalizes valid WAV, and recovers orphaned PCM', () async {
      final tempDir = await Directory.systemTemp.createTemp('omi_pixel_store_test_');
      addTearDown(() => tempDir.delete(recursive: true));

      final store = RecordingFileStore(baseDirProvider: () async => tempDir);

      // 1. Stream PCM chunks and finalize to WAV
      final pcmFile = await store.startPcmStream('sess_disk_1');
      store.appendPcmChunk(Uint8List.fromList(List<int>.filled(1600, 1)));
      store.appendPcmChunk(Uint8List.fromList(List<int>.filled(1600, 2)));

      final wavFile = await store.finalizeActiveToWav('sess_disk_1');
      expect(wavFile, isNotNull);
      expect(await wavFile!.exists(), isTrue);
      expect(await pcmFile.exists(), isFalse);
      final wavBytes = await wavFile.readAsBytes();
      expect(wavBytes.length, 44 + 3200);
      expect(String.fromCharCodes(wavBytes.sublist(0, 4)), 'RIFF');
      expect(String.fromCharCodes(wavBytes.sublist(8, 12)), 'WAVE');

      // 2. Simulate crash leaving an orphaned .pcm file on disk
      final orphanPcm = File('${tempDir.path}/omi_recordings/sess_crashed.pcm');
      await orphanPcm.writeAsBytes(Uint8List(640));

      final recovered = await store.recoverOrphanedPcmFiles();
      expect(recovered.any((u) => u.sessionId == 'sess_crashed'), isTrue);
      expect(await orphanPcm.exists(), isFalse);
      final recoveredItem = recovered.firstWhere((u) => u.sessionId == 'sess_crashed');
      expect(await File(recoveredItem.wavPath).exists(), isTrue);
      expect(await File(recoveredItem.wavPath).length(), 44 + 640);
    });

    test('Failed upload keeps WAV on disk and succeeds on manual retry with cleanup', () async {
      SharedPreferences.setMockInitialValues({});
      final tempDir = await Directory.systemTemp.createTemp('omi_pixel_queue_test_');
      addTearDown(() => tempDir.delete(recursive: true));

      final store = RecordingFileStore(baseDirProvider: () async => tempDir);
      SessionManager.instance.setFileStoreForTesting(store);

      await store.startPcmStream('sess_retry_1');
      store.appendPcmChunk(Uint8List(1024));
      final wavFile = await store.finalizeActiveToWav('sess_retry_1');
      expect(wavFile, isNotNull);

      final baseSession = Session(
        id: 'sess_retry_1',
        deviceId: 'omi_1',
        title: 'Retry Test',
        status: SessionStatus.recording,
        startedAt: DateTime.now(),
        createdAt: DateTime.now(),
      );

      // First attempt fails (503) — WAV must remain on disk & queued
      final firstResult = await SessionManager.instance.finalizeStoppedSession(
        session: baseSession,
        wavFile: wavFile,
        liveTranscript: '',
        finishTime: DateTime.now(),
        durationSec: 5.0,
        apiConfigured: true,
        uploadAudioFile: (id, file) async => const AudioUploadResult(
          statusCode: 503,
          error: 'Upload failed (HTTP 503): Service Unavailable',
        ),
      );

      expect(firstResult.status, SessionStatus.processing);
      expect(await wavFile!.exists(), isTrue);
      expect(SessionManager.instance.hasPendingUpload('sess_retry_1'), isTrue);
      expect(SessionManager.instance.pendingUploadFor('sess_retry_1')?.attempts, 1);
      expect(SessionManager.instance.lastUploadError, contains('503'));

      // Retry succeeds (200) — WAV must be deleted and queue cleared
      final retryResult = await SessionManager.instance.retryPendingUpload(
        'sess_retry_1',
        uploadAudioFile: (id, file) async => AudioUploadResult(
          statusCode: 200,
          session: baseSession.copyWith(status: SessionStatus.completed, title: 'Diarized Retry'),
        ),
      );

      expect(retryResult.isSuccess, isTrue);
      expect(await wavFile.exists(), isFalse);
      expect(SessionManager.instance.hasPendingUpload('sess_retry_1'), isFalse);
    });

    test('ApiClient.uploadAudioDetailed retries once with forceRefresh=true on HTTP 401', () async {
      SharedPreferences.setMockInitialValues({});
      await SettingsService.instance.init();

      final forceRefreshCalls = <bool>[];
      int attemptCount = 0;

      final result = await ApiClient.instance.uploadAudioDetailed(
        'sess_401_test',
        wavBytes: AudioDecoder.createWav(Uint8List(320)),
        baseUrlOverride: 'https://example.run.app',
        tokenProvider: ({bool forceRefresh = false}) async {
          forceRefreshCalls.add(forceRefresh);
          return forceRefresh ? 'fresh-jwt-token' : 'expired-jwt-token';
        },
        sendRequest: (req) async {
          attemptCount++;
          expect(req.url.queryParameters.containsKey('summary_model'), isFalse);
          if (attemptCount == 1) {
            expect(req.headers['Authorization'], 'Bearer expired-jwt-token');
            return http.Response('{"error":"token expired"}', 401);
          }
          expect(req.headers['Authorization'], 'Bearer fresh-jwt-token');
          return http.Response(
            jsonEncode({
              'id': 'sess_401_test',
              'device_id': 'omi_1',
              'title': 'Recovered After 401',
              'status': 'completed',
              'started_at': DateTime.now().toUtc().toIso8601String(),
              'created_at': DateTime.now().toUtc().toIso8601String(),
            }),
            200,
          );
        },
      );

      expect(result.isSuccess, isTrue);
      expect(result.session?.title, 'Recovered After 401');
      expect(attemptCount, 2);
      expect(forceRefreshCalls, [false, true]);
    });

    test('finalizeStoppedSession(awaitUpload: false) returns immediately and completes diarization in background', () async {
      SharedPreferences.setMockInitialValues({});
      final tempDir = await Directory.systemTemp.createTemp('omi_pixel_async_test_');
      addTearDown(() => tempDir.delete(recursive: true));

      final store = RecordingFileStore(baseDirProvider: () async => tempDir);
      SessionManager.instance.setFileStoreForTesting(store);

      await store.startPcmStream('sess_bg_1');
      store.appendPcmChunk(Uint8List(2048));
      final wavFile = await store.finalizeActiveToWav('sess_bg_1');
      expect(wavFile, isNotNull);

      final uploadCompleter = Completer<AudioUploadResult>();
      final completedSessions = <Session>[];
      final sub = SessionManager.instance.diarizationCompletedStream.listen(completedSessions.add);
      addTearDown(sub.cancel);

      final baseSession = Session(
        id: 'sess_bg_1',
        deviceId: 'omi_1',
        title: 'Async Test',
        status: SessionStatus.recording,
        startedAt: DateTime.now(),
        createdAt: DateTime.now(),
      );

      // Returns immediately without waiting for uploadCompleter
      final immediateResult = await SessionManager.instance.finalizeStoppedSession(
        session: baseSession,
        wavFile: wavFile,
        liveTranscript: '',
        finishTime: DateTime.now(),
        durationSec: 15.0,
        awaitUpload: false,
        apiConfigured: true,
        uploadAudioFile: (id, file) => uploadCompleter.future,
      );

      expect(immediateResult.status, SessionStatus.processing);
      expect(SessionManager.instance.isDiarizing('sess_bg_1'), isTrue);
      expect(await wavFile!.exists(), isTrue);

      // Subscribe before completing uploadCompleter so we never miss the emission.
      final diarizationDone = SessionManager.instance.diarizingSessionsStream
          .firstWhere((ids) => !ids.contains('sess_bg_1'));

      // Now complete background diarization
      uploadCompleter.complete(
        AudioUploadResult(
          statusCode: 200,
          session: baseSession.copyWith(
            status: SessionStatus.completed,
            title: 'Background Diarized Session',
          ),
        ),
      );
      await diarizationDone;

      expect(SessionManager.instance.isDiarizing('sess_bg_1'), isFalse);
      expect(SessionManager.instance.hasPendingUpload('sess_bg_1'), isFalse);
      expect(await wavFile.exists(), isFalse);
      expect(completedSessions, hasLength(1));
      expect(completedSessions.first.title, 'Background Diarized Session');
    });
  });

  group('Diagnostic Logging & BLE Telemetry Tests', () {
    test('DiagnosticLogService persists ring buffer to disk, reloads across restart, and exports report', () async {
      final tempDir = await Directory.systemTemp.createTemp('omi_pixel_diag_log_test_');
      addTearDown(() async {
        await DiagnosticLogService.instance.resetForTesting();
        await tempDir.delete(recursive: true);
      });

      final logger = DiagnosticLogService.instance;
      await logger.resetForTesting(baseDirProvider: () async => tempDir);
      await logger.init();

      logger.info('SessionManager', 'Recording started test');
      logger.warn('SessionManager', 'Audio stream from Omi appears stalled.');
      await logger.flush();

      expect(logger.entryCount, 2);
      final report = logger.exportText(metadata: {'App Version': '0.4.4+12'});
      expect(report, contains('=== Omi-Pixel Diagnostic Log ==='));
      expect(report, contains('App Version: 0.4.4+12'));
      expect(report, contains('[SessionManager] Recording started test'));
      expect(report, contains('[WARN] [SessionManager] Audio stream from Omi appears stalled.'));

      // Simulate restart by resetting in-memory state and re-initializing from the same directory
      await logger.resetForTesting(baseDirProvider: () async => tempDir);
      expect(logger.entryCount, 0);
      await logger.init();
      expect(logger.entryCount, 2);
      expect(logger.entries.last, contains('Audio stream from Omi appears stalled.'));

      // Clear wipes both memory and disk
      await logger.clear();
      expect(logger.entryCount, 0);
      expect(await File(logger.logFilePath!).readAsString(), isEmpty);
    });

    test('OmiBleTransport tracks raw packets, sequence gaps, and 16-bit sequence wraps', () {
      expect(extractOmiSequenceNumber([0x34, 0x12, 0x00, 0xAA]), 0x1234);
      expect(extractOmiSequenceNumber([0x01, 0x02]), isNull);

      final transport = OmiBleTransport();
      transport.recordIncomingPacket([0x01, 0x00, 0x00, 0xAA]); // seq 1
      transport.recordIncomingPacket([0x02, 0x00, 0x00, 0xBB]); // seq 2 (contiguous)
      transport.recordIncomingPacket([0x05, 0x00, 0x00, 0xCC]); // seq 5 (gap!)
      transport.recordIncomingPacket([0xFF, 0xFF, 0x00, 0xDD]); // seq 65535 (gap!)
      transport.recordIncomingPacket([0x00, 0x00, 0x00, 0xEE]); // seq 0 (16-bit wrap!)
      transport.recordIncomingPacket([0x01, 0x00, 0x00]); // short header-only packet

      expect(transport.rawPacketCount, 6);
      expect(transport.shortPacketCount, 1);
      expect(transport.sequenceGapCount, 2);
      expect(transport.sequenceWrapCount, 1);
      expect(transport.lastSequenceNumber, 0);
      expect(transport.lastPacketAt, isNotNull);

      transport.resetAudioStats();
      expect(transport.rawPacketCount, 0);
      expect(transport.sequenceGapCount, 0);
      expect(transport.sequenceWrapCount, 0);
      expect(transport.lastSequenceNumber, isNull);
    });

    testWidgets('SettingsScreen exposes Diagnostics & Logs card and opens log viewer', (WidgetTester tester) async {
      SharedPreferences.setMockInitialValues({});
      await SettingsService.instance.init();
      await DiagnosticLogService.instance.resetForTesting();
      DiagnosticLogService.instance.warn('SessionManager', 'Stall telemetry sample');
      addTearDown(() => DiagnosticLogService.instance.resetForTesting());

      await tester.pumpWidget(
        MaterialApp(
          theme: LustrousTheme.light(),
          home: const SettingsScreen(),
        ),
      );
      await tester.pump();

      await tester.scrollUntilVisible(
        find.text('View Logs'),
        300,
        scrollable: find.byType(Scrollable).first,
      );
      await tester.ensureVisible(find.text('View Logs'));
      await tester.pumpAndSettle();

      expect(find.text('Diagnostics & Logs'), findsOneWidget);
      expect(find.text('View Logs'), findsOneWidget);
      expect(find.text('Copy'), findsOneWidget);
      expect(find.text('Share'), findsOneWidget);

      await tester.tap(find.text('View Logs'));
      await tester.pumpAndSettle();

      expect(find.textContaining('Diagnostic Logs (1)'), findsOneWidget);
      expect(find.textContaining('Stall telemetry sample'), findsOneWidget);
    });

    test('retryPendingUpload coalesces with in-flight background upload to prevent duplicate uploads', () async {
      SharedPreferences.setMockInitialValues({});
      final tempDir = await Directory.systemTemp.createTemp('omi_pixel_coalesce_test_');
      addTearDown(() async {
        SessionManager.instance.setFileStoreForTesting(RecordingFileStore());
        await tempDir.delete(recursive: true);
      });

      final store = RecordingFileStore(baseDirProvider: () async => tempDir);
      SessionManager.instance.setFileStoreForTesting(store);

      const sessionId = 'sess_coalesce_1';
      await store.startPcmStream(sessionId);
      store.appendPcmChunk(Uint8List(1024));
      final wavFile = await store.finalizeActiveToWav(sessionId);
      expect(wavFile, isNotNull);

      final now = DateTime.utc(2026, 12, 3, 21, 0, 0);
      final session = Session(
        id: sessionId,
        deviceId: 'omi-1',
        title: 'Coalesce Test',
        status: SessionStatus.recording,
        startedAt: now,
        createdAt: now,
      );

      final uploadCompleter = Completer<AudioUploadResult>();
      int uploadCalls = 0;

      await SessionManager.instance.finalizeStoppedSession(
        session: session,
        wavFile: wavFile,
        liveTranscript: '',
        finishTime: now.add(const Duration(seconds: 10)),
        durationSec: 10,
        awaitUpload: false,
        apiConfigured: true,
        uploadAudioFile: (id, file) {
          uploadCalls++;
          return uploadCompleter.future;
        },
      );

      // Wait a microtask so the background upload enters _uploadQueuedItem
      await Future<void>.delayed(Duration.zero);
      expect(SessionManager.instance.isUploadInFlight(sessionId), isTrue);

      // Trigger a concurrent manual retry while background upload is in flight
      final retryFuture = SessionManager.instance.retryPendingUpload(
        sessionId,
        uploadAudioFile: (id, file) async {
          uploadCalls++;
          return const AudioUploadResult(error: 'should not be called');
        },
      );

      final completed = session.copyWith(
        status: SessionStatus.completed,
        hasAudio: true,
        segments: [Segment(speaker: 'Speaker 1', speakerId: 0, text: 'Hello', start: 0, end: 2)],
      );
      uploadCompleter.complete(AudioUploadResult(session: completed, statusCode: 200));

      final retryResult = await retryFuture;
      expect(retryResult.isSuccess, isTrue);
      expect(retryResult.session?.id, sessionId);
      expect(uploadCalls, 1);
      expect(SessionManager.instance.isUploadInFlight(sessionId), isFalse);
      expect(SessionManager.instance.hasPendingUpload(sessionId), isFalse);
    });

    test('retryPendingUpload reconciles already-completed backend session instead of re-uploading', () async {
      SharedPreferences.setMockInitialValues({});
      final tempDir = await Directory.systemTemp.createTemp('omi_pixel_reconcile_test_');
      addTearDown(() async {
        SessionManager.instance.setFileStoreForTesting(RecordingFileStore());
        await tempDir.delete(recursive: true);
      });

      final store = RecordingFileStore(baseDirProvider: () async => tempDir);
      SessionManager.instance.setFileStoreForTesting(store);

      const sessionId = 'sess_reconcile_1';
      await store.startPcmStream(sessionId);
      store.appendPcmChunk(Uint8List(1024));
      final wavFile = await store.finalizeActiveToWav(sessionId);
      expect(wavFile, isNotNull);

      final now = DateTime.utc(2026, 12, 3, 21, 5, 0);
      final session = Session(
        id: sessionId,
        deviceId: 'omi-1',
        title: 'Timeout Recovery Test',
        status: SessionStatus.recording,
        startedAt: now,
        createdAt: now,
      );

      // Initial upload times out on client after server actually succeeded
      await SessionManager.instance.finalizeStoppedSession(
        session: session,
        wavFile: wavFile,
        liveTranscript: '',
        finishTime: now.add(const Duration(seconds: 15)),
        durationSec: 15,
        awaitUpload: true,
        apiConfigured: true,
        uploadAudioFile: (id, file) async => const AudioUploadResult(
          error: 'Upload error: TimeoutException after 0:03:00',
        ),
      );
      expect(SessionManager.instance.hasPendingUpload(sessionId), isTrue);
      expect(SessionManager.instance.pendingUploadFor(sessionId)?.attempts, 1);

      int reuploadCalls = 0;
      final serverCompleted = session.copyWith(
        status: SessionStatus.completed,
        hasAudio: true,
        segments: [Segment(speaker: 'Speaker 1', speakerId: 0, text: 'Already diarized', start: 0, end: 5)],
      );

      final result = await SessionManager.instance.retryPendingUpload(
        sessionId,
        fetchSession: (id) async => serverCompleted,
        uploadAudioFile: (id, file) async {
          reuploadCalls++;
          return const AudioUploadResult(error: 'should not re-upload');
        },
      );

      expect(result.isSuccess, isTrue);
      expect(result.session?.status, SessionStatus.completed);
      expect(reuploadCalls, 0);
      expect(SessionManager.instance.hasPendingUpload(sessionId), isFalse);
      expect(await wavFile!.exists(), isFalse);
    });
  });

  group('Audio Health Throttling & LiveScreen Builder Scoping Tests', () {
    test('SessionManager throttles steady-state audioHealthStream emissions to <= 3 over 100 packets in 1s', () async {
      final sm = SessionManager.instance;
      final t0 = DateTime.utc(2026, 12, 12, 12, 0, 0);
      sm.resetAudioHealthForTesting(now: t0);
      addTearDown(() => sm.resetAudioHealthForTesting());

      final emissions = <RecordingAudioHealth>[];
      final sub = sm.audioHealthStream.listen(emissions.add);
      addTearDown(sub.cancel);

      // Feed 100 packets over 1 second (10 ms spacing, 320 bytes each = 10 ms of 16kHz 16-bit PCM)
      for (int i = 0; i < 100; i++) {
        sm.recordAudioPacketHealthForTesting(
          320,
          now: t0.add(Duration(milliseconds: 10 + (i * 10))),
        );
      }

      await Future<void>.delayed(Duration.zero);

      // Packet 1 emits immediately (first packet at +10ms); packet 51 emits at +510ms.
      // Total emissions over 1s must be at most 3 (vs 100 unthrottled).
      expect(emissions.length, lessThanOrEqualTo(3));
      expect(emissions.length, 2);
      expect(emissions.first.packetCount, 1);
      expect(emissions.first.bytesReceived, 320);
      expect(emissions.last.packetCount, 51);
      expect(emissions.last.bytesReceived, 51 * 320);
    });

    test('SessionManager emits immediately on first packet, disconnect, reconnect, stall, recovery, error, and stream close', () async {
      final sm = SessionManager.instance;
      final t0 = DateTime.utc(2026, 12, 12, 12, 5, 0);
      sm.resetAudioHealthForTesting(now: t0);
      addTearDown(() => sm.resetAudioHealthForTesting());

      final emissions = <RecordingAudioHealth>[];
      final sub = sm.audioHealthStream.listen(emissions.add);
      addTearDown(sub.cancel);

      // 1. First packet arrives 10ms after start -> immediate emit
      sm.recordAudioPacketHealthForTesting(320, now: t0.add(const Duration(milliseconds: 10)));
      await Future<void>.delayed(Duration.zero);
      expect(emissions, hasLength(1));
      expect(emissions.last.packetCount, 1);
      expect(emissions.last.bleConnected, isTrue);
      expect(emissions.last.stalled, isFalse);

      // Steady-state packet 20ms later is throttled
      sm.recordAudioPacketHealthForTesting(320, now: t0.add(const Duration(milliseconds: 30)));
      await Future<void>.delayed(Duration.zero);
      expect(emissions, hasLength(1));

      // 2. BLE disconnect 10ms later -> immediate emit
      sm.emitAudioHealthForTesting(
        bleConnected: false,
        stalled: true,
        force: true,
        bleDisconnected: true,
        now: t0.add(const Duration(milliseconds: 40)),
      );
      await Future<void>.delayed(Duration.zero);
      expect(emissions, hasLength(2));
      expect(emissions.last.bleConnected, isFalse);
      expect(emissions.last.stalled, isTrue);

      // 3. BLE reconnect 10ms later -> immediate emit
      sm.emitAudioHealthForTesting(
        bleConnected: true,
        stalled: false,
        force: true,
        bleDisconnected: false,
        now: t0.add(const Duration(milliseconds: 50)),
      );
      await Future<void>.delayed(Duration.zero);
      expect(emissions, hasLength(3));
      expect(emissions.last.bleConnected, isTrue);
      expect(emissions.last.stalled, isFalse);

      // 4. Audio stall 10ms later -> immediate emit
      sm.emitAudioHealthForTesting(
        bleConnected: true,
        stalled: true,
        force: true,
        stalledWarningEmitted: true,
        now: t0.add(const Duration(milliseconds: 60)),
      );
      await Future<void>.delayed(Duration.zero);
      expect(emissions, hasLength(4));
      expect(emissions.last.bleConnected, isTrue);
      expect(emissions.last.stalled, isTrue);

      // 5. Stall recovery packet 10ms later -> immediate emit
      sm.recordAudioPacketHealthForTesting(320, now: t0.add(const Duration(milliseconds: 70)));
      await Future<void>.delayed(Duration.zero);
      expect(emissions, hasLength(5));
      expect(emissions.last.bleConnected, isTrue);
      expect(emissions.last.stalled, isFalse);
      expect(emissions.last.packetCount, 3);

      // 6. Stream error 10ms later -> immediate emit
      sm.emitAudioHealthForTesting(
        bleConnected: false,
        stalled: true,
        force: true,
        now: t0.add(const Duration(milliseconds: 80)),
      );
      await Future<void>.delayed(Duration.zero);
      expect(emissions, hasLength(6));
      expect(emissions.last.bleConnected, isFalse);
      expect(emissions.last.stalled, isTrue);

      // 7. Stream close (onDone) 10ms later -> immediate emit even when already disconnected
      sm.emitAudioHealthForTesting(
        bleConnected: false,
        stalled: true,
        force: true,
        bleDisconnected: true,
        now: t0.add(const Duration(milliseconds: 90)),
      );
      await Future<void>.delayed(Duration.zero);
      expect(emissions, hasLength(7));
      expect(emissions.last.bleConnected, isFalse);
      expect(emissions.last.stalled, isTrue);
    });

    testWidgets('LiveScreen scopes StreamBuilder<RecordingAudioHealth> and throttles health-pill rebuilds during 100-packet burst', (WidgetTester tester) async {
      final sm = SessionManager.instance;
      final t0 = DateTime.utc(2026, 12, 12, 12, 10, 0);
      sm.setRecordingStateForTesting(true, elapsedSeconds: 5);
      sm.resetAudioHealthForTesting(now: t0);
      addTearDown(() {
        sm.setRecordingStateForTesting(false);
        sm.resetAudioHealthForTesting();
      });

      int timerBuilds = 0;
      int healthBuilds = 0;

      await tester.pumpWidget(
        MaterialApp(
          theme: LustrousTheme.light(),
          home: LiveScreen(
            onTimerBuild: () => timerBuilds++,
            onAudioHealthBuild: () => healthBuilds++,
          ),
        ),
      );
      await tester.pump();

      expect(timerBuilds, 1);
      expect(healthBuilds, 1);
      expect(find.text('00:05'), findsOneWidget);
      expect(find.text('Waiting for Omi audio...'), findsOneWidget);

      // Feed a 100-packet burst over 1 second (10 ms spacing), pumping after each packet
      for (int i = 0; i < 100; i++) {
        sm.recordAudioPacketHealthForTesting(
          320,
          now: t0.add(Duration(milliseconds: 10 + (i * 10))),
        );
        await tester.pump();
      }

      // Timer builder must NEVER rebuild for audio health emissions
      expect(timerBuilds, 1);
      // Health builder: 1 initial build + 2 throttled emissions (<= 4 total; unthrottled would be 101)
      expect(healthBuilds, lessThanOrEqualTo(4));
      expect(healthBuilds, 3);
      expect(find.textContaining('Audio active •'), findsOneWidget);
      expect(find.textContaining('(51 pkts)'), findsOneWidget);
    });

    test('SessionManager treats BLE-connected VAD silence as quiet (no warning) while preserving zero-byte stall warning', () async {
      final sm = SessionManager.instance;
      final t0 = DateTime.utc(2026, 12, 13, 3, 15, 0);
      sm.resetAudioHealthForTesting(now: t0);
      addTearDown(() => sm.resetAudioHealthForTesting());

      final warnings = <String>[];
      final warnSub = sm.warningStream.listen(warnings.add);
      addTearDown(warnSub.cancel);

      // 1. Zero-byte stall at t+5s -> stalled=true + warning emitted
      sm.evaluateAudioHealthTickForTesting(
        elapsedSeconds: 5,
        now: t0.add(const Duration(seconds: 5)),
      );
      await Future<void>.delayed(Duration.zero);
      expect(sm.currentAudioHealth.stalled, isTrue);
      expect(sm.currentAudioHealth.quiet, isFalse);
      expect(sm.currentAudioHealth.hasWarning, isTrue);
      expect(warnings, hasLength(1));
      expect(warnings.single, contains('No audio packets received from Omi yet'));

      // 2. Audio arrives at t+6s -> recovers cleanly
      sm.recordAudioPacketHealthForTesting(640, now: t0.add(const Duration(seconds: 6)));
      await Future<void>.delayed(Duration.zero);
      expect(sm.currentAudioHealth.stalled, isFalse);
      expect(sm.currentAudioHealth.quiet, isFalse);
      expect(sm.currentAudioHealth.hasWarning, isFalse);

      // 3. Omi hardware VAD pauses BLE packets for 6s while BLE stays connected -> quiet=true, NO warning
      sm.evaluateAudioHealthTickForTesting(
        elapsedSeconds: 12,
        now: t0.add(const Duration(seconds: 12)),
      );
      await Future<void>.delayed(Duration.zero);
      expect(sm.currentAudioHealth.bleConnected, isTrue);
      expect(sm.currentAudioHealth.stalled, isFalse);
      expect(sm.currentAudioHealth.quiet, isTrue);
      expect(sm.currentAudioHealth.hasWarning, isFalse);
      expect(warnings, hasLength(1)); // No new warning emitted!

      // 4. Speech resumes at t+13s -> immediately exits quiet state
      sm.recordAudioPacketHealthForTesting(640, now: t0.add(const Duration(seconds: 13)));
      await Future<void>.delayed(Duration.zero);
      expect(sm.currentAudioHealth.quiet, isFalse);
      expect(sm.currentAudioHealth.stalled, isFalse);
      expect(sm.currentAudioHealth.packetCount, 2);
      expect(warnings, hasLength(1));
    });

    testWidgets('LiveScreen renders calm Listening (quiet) pill with no SnackBar toast and auto-clears recovered zero-byte warning', (WidgetTester tester) async {
      final sm = SessionManager.instance;
      final t0 = DateTime.utc(2026, 12, 13, 3, 20, 0);
      sm.setRecordingStateForTesting(true, elapsedSeconds: 5);
      sm.resetAudioHealthForTesting(now: t0);
      addTearDown(() {
        sm.setRecordingStateForTesting(false);
        sm.resetAudioHealthForTesting();
      });

      await tester.pumpWidget(
        MaterialApp(
          theme: LustrousTheme.light(),
          home: const LiveScreen(),
        ),
      );
      await tester.pump();

      // Trigger zero-byte stall first -> shows warning banner & SnackBar
      sm.evaluateAudioHealthTickForTesting(
        elapsedSeconds: 5,
        now: t0.add(const Duration(seconds: 5)),
      );
      await tester.pump();
      expect(find.text('No audio received from Omi (0 B)'), findsOneWidget);
      expect(find.byType(SnackBar), findsOneWidget);

      // Dismiss SnackBar and send first audio packet -> warning banner auto-clears
      ScaffoldMessenger.of(tester.element(find.byType(LiveScreen))).clearSnackBars();
      sm.recordAudioPacketHealthForTesting(1024, now: t0.add(const Duration(seconds: 6)));
      await tester.pump();
      expect(find.textContaining('Audio active • 1.0 KB'), findsOneWidget);
      expect(find.textContaining('No audio packets received from Omi yet'), findsNothing);

      // Silence for 6 seconds (Omi VAD) -> calm Listening (quiet) pill, NO SnackBar, NO warning banner
      sm.evaluateAudioHealthTickForTesting(
        elapsedSeconds: 12,
        now: t0.add(const Duration(seconds: 12)),
      );
      await tester.pump();
      expect(find.text('Listening (quiet) • 1.0 KB'), findsOneWidget);
      expect(find.byIcon(Icons.hearing), findsOneWidget);
      expect(find.byType(SnackBar), findsNothing);
      expect(find.textContaining('appears stalled'), findsNothing);

      // Speech resumes -> returns immediately to Audio active
      sm.recordAudioPacketHealthForTesting(1024, now: t0.add(const Duration(seconds: 13)));
      await tester.pump();
      expect(find.textContaining('Audio active • 2.0 KB'), findsOneWidget);

      // Drain DiagnosticLogService's 3s debounce flush timer before test teardown.
      await tester.pump(const Duration(seconds: 4));
    });
  });

  group('GeminiLiveService Auto-Reconnect, Rotation, Keepalive & LiveScreen Status Tests', () {
    test('GeminiLiveService auto-reconnects after unexpected close, rotates proactively, and sends silence keepalive', () async {
      final channels = <_FakeLiveWebSocketChannel>[];
      final states = <LiveTranscriptionState>[];
      final transcripts = <LiveTranscriptEvent>[];

      final live = GeminiLiveService(
        channelFactory: (uri, headers) {
          final ch = _FakeLiveWebSocketChannel();
          channels.add(ch);
          return ch;
        },
        tokenProvider: ({bool forceRefresh = false}) async => 'fake-token',
        reconnectDelays: const [
          Duration(milliseconds: 20),
          Duration(milliseconds: 20),
          Duration(milliseconds: 20),
          Duration(milliseconds: 20),
        ],
        sessionRotationInterval: const Duration(milliseconds: 120),
        keepaliveInterval: const Duration(milliseconds: 45),
      );
      addTearDown(live.disconnect);

      final stateSub = live.stateStream.listen(states.add);
      final txSub = live.transcriptStream.listen(transcripts.add);
      addTearDown(stateSub.cancel);
      addTearDown(txSub.cancel);

      final ok = await live.connect(
        cloudRunUrl: 'https://omi.example.com',
        sessionId: 'sess_live_reconnect',
      );
      expect(ok, isTrue);
      expect(channels, hasLength(1));

      // Acknowledge ready on socket #1
      channels[0].serverSend(jsonEncode({'type': 'ready', 'sessionId': 'v1'}));
      await Future<void>.delayed(const Duration(milliseconds: 10));
      expect(live.state, LiveTranscriptionState.connected);
      expect(live.isConnected, isTrue);

      // Wait for silence keepalive (>45ms idle)
      await Future<void>.delayed(const Duration(milliseconds: 60));
      expect(channels[0].sentMessages, isNotEmpty);
      final keepalivePayload = jsonDecode(channels[0].sentMessages.first as String) as Map<String, dynamic>;
      expect(keepalivePayload['mimeType'], 'audio/pcm;rate=16000');
      expect((keepalivePayload['audio'] as String).isNotEmpty, isTrue);

      // Simulate unexpected server drop on socket #1 -> transitions to reconnecting & opens socket #2
      await channels[0].serverClose(code: 1006, reason: 'upstream closed');
      await Future<void>.delayed(const Duration(milliseconds: 5));
      expect(live.state, LiveTranscriptionState.reconnecting);

      await Future<void>.delayed(const Duration(milliseconds: 50));
      expect(channels, hasLength(2));

      // Acknowledge ready on socket #2 and verify transcript flows after reconnect
      channels[1].serverSend(jsonEncode({'type': 'ready', 'sessionId': 'v2'}));
      channels[1].serverSend(jsonEncode({
        'type': 'transcript',
        'text': 'Recovered after drop',
        'isFinal': true,
        'timestamp': 1.2,
      }));
      await Future<void>.delayed(const Duration(milliseconds: 10));
      expect(live.state, LiveTranscriptionState.connected);
      expect(transcripts.map((e) => e.text), contains('Recovered after drop'));

      // Wait for proactive rotation timer (120ms) -> cleanly opens socket #3
      await Future<void>.delayed(const Duration(milliseconds: 150));
      expect(channels.length, greaterThanOrEqualTo(3));

      await live.disconnect();
      expect(live.state, LiveTranscriptionState.disabled);
      expect(live.isConnected, isFalse);
    });

    test('GeminiLiveService transitions to paused after 3 failed reconnect attempts and recovers when server returns', () async {
      int attempts = 0;
      _FakeLiveWebSocketChannel? latestChannel;
      final states = <LiveTranscriptionState>[];

      final live = GeminiLiveService(
        channelFactory: (uri, headers) {
          attempts++;
          if (attempts <= 4) {
            // Initial connect + first 3 retries fail
            return _FakeLiveWebSocketChannel(failReady: true);
          }
          latestChannel = _FakeLiveWebSocketChannel();
          return latestChannel!;
        },
        tokenProvider: ({bool forceRefresh = false}) async => 'fake-token',
        reconnectDelays: const [
          Duration(milliseconds: 15),
          Duration(milliseconds: 15),
          Duration(milliseconds: 15),
          Duration(milliseconds: 15),
        ],
        sessionRotationInterval: const Duration(minutes: 9),
        keepaliveInterval: const Duration(seconds: 20),
      );
      addTearDown(live.disconnect);

      final sub = live.stateStream.listen(states.add);
      addTearDown(sub.cancel);

      final ok = await live.connect(
        cloudRunUrl: 'https://omi.example.com',
        sessionId: 'sess_live_pause',
      );
      expect(ok, isFalse);

      // Wait for retries to hit paused and then succeed on attempt #5
      await Future<void>.delayed(const Duration(milliseconds: 140));
      expect(states, contains(LiveTranscriptionState.reconnecting));
      expect(states, contains(LiveTranscriptionState.paused));
      expect(latestChannel, isNotNull);

      latestChannel!.serverSend(jsonEncode({'type': 'ready', 'sessionId': 'v-recovered'}));
      await Future<void>.delayed(const Duration(milliseconds: 10));
      expect(live.state, LiveTranscriptionState.connected);
    });

    testWidgets('LiveScreen displays reassuring reconnect/paused banner and hides it upon reconnect', (WidgetTester tester) async {
      final sm = SessionManager.instance;
      final t0 = DateTime.utc(2026, 12, 13, 4, 0, 0);
      sm.setRecordingStateForTesting(true, elapsedSeconds: 30);
      sm.resetAudioHealthForTesting(now: t0);
      sm.setLiveTranscriptionStateForTesting(LiveTranscriptionState.connected);
      addTearDown(() {
        sm.setRecordingStateForTesting(false);
        sm.resetAudioHealthForTesting();
        sm.setLiveTranscriptionStateForTesting(LiveTranscriptionState.disabled);
      });

      await tester.pumpWidget(
        MaterialApp(
          theme: LustrousTheme.light(),
          home: const LiveScreen(),
        ),
      );
      await tester.pump();

      expect(find.text('Gemini Transcribe Live 1'), findsOneWidget);
      expect(find.textContaining('audio is still recording safely'), findsNothing);

      // Live preview drops & begins reconnecting
      sm.setLiveTranscriptionStateForTesting(LiveTranscriptionState.reconnecting);
      await tester.pump();
      expect(find.text('Live preview reconnecting…'), findsOneWidget);
      expect(
        find.text('Live transcription reconnecting — audio is still recording safely and will be fully transcribed on Finish.'),
        findsOneWidget,
      );

      // Live preview enters paused state
      sm.setLiveTranscriptionStateForTesting(LiveTranscriptionState.paused);
      await tester.pump();
      expect(find.text('Live preview paused'), findsOneWidget);
      expect(
        find.text('Live transcription paused — audio is still recording safely and will be fully transcribed on Finish.'),
        findsOneWidget,
      );

      // Live preview reconnects -> banner disappears cleanly
      sm.setLiveTranscriptionStateForTesting(LiveTranscriptionState.connected);
      await tester.pump();
      expect(find.text('Gemini Transcribe Live 1'), findsOneWidget);
      expect(find.textContaining('audio is still recording safely'), findsNothing);
    });
  });

  group('Smart Transcript List Omission & Detail Preservation Tests', () {
    test('Session parses has_smart_transcript when smart_transcript is omitted and keeps cache compact', () async {
      SharedPreferences.setMockInitialValues({});

      // 1. Modern smart session from lightweight GET /api/sessions
      final modernListJson = {
        'id': 'sess_modern_smart',
        'device_id': 'omi_cv1',
        'title': 'Modern Smart List Item',
        'summary': 'Brief summary.',
        'has_audio': true,
        'status': 'completed',
        'language': 'en',
        'transcription_mode': 'smart',
        'has_smart_transcript': true,
        'duration_seconds': 120.0,
        'started_at': '2026-12-12T10:00:00Z',
        'created_at': '2026-12-12T10:00:00Z',
      };
      final modern = Session.fromJson(modernListJson);
      expect(modern.hasSmartTranscript, isTrue);
      expect(modern.smartTranscript, isEmpty);
      expect(modern.isSmartMode, isTrue);

      final modernOut = modern.toJson();
      expect(modernOut['has_smart_transcript'], isTrue);
      expect(modernOut.containsKey('smart_transcript'), isFalse);

      // 2. Legacy smart session (empty transcription_mode, has_smart_transcript: true, no smart_transcript)
      final legacyListJson = {
        'id': 'sess_legacy_smart',
        'device_id': 'omi_devkit',
        'title': 'Legacy Smart List Item',
        'summary': 'Legacy summary.',
        'status': 'completed',
        'language': 'en',
        'transcription_mode': '',
        'has_smart_transcript': true,
        'duration_seconds': 60.0,
        'started_at': '2026-12-12T09:00:00Z',
        'created_at': '2026-12-12T09:00:00Z',
      };
      final legacy = Session.fromJson(legacyListJson);
      expect(legacy.hasSmartTranscript, isTrue);
      expect(legacy.smartTranscript, isEmpty);
      expect(legacy.isSmartMode, isTrue);

      final legacyRoundTrip = Session.fromJson(legacy.toJson());
      expect(legacyRoundTrip.hasSmartTranscript, isTrue);
      expect(legacyRoundTrip.isSmartMode, isTrue);
      expect(legacyRoundTrip.smartTranscript, isEmpty);

      // 3. Verbatim session with has_smart_transcript: false
      final verbatim = Session.fromJson({
        'id': 'sess_verbatim',
        'device_id': 'omi_cv1',
        'title': 'Verbatim Item',
        'status': 'completed',
        'transcription_mode': 'verbatim',
        'has_smart_transcript': false,
        'started_at': '2026-12-12T08:00:00Z',
        'created_at': '2026-12-12T08:00:00Z',
      });
      expect(verbatim.hasSmartTranscript, isFalse);
      expect(verbatim.isSmartMode, isFalse);

      // 4. SharedPreferences cache serialization of 50 lightweight smart sessions stays compact (< 40 KB)
      final fiftySmartSessions = List.generate(
        50,
        (i) => Session.fromJson({
          'id': 'sess_cache_$i',
          'device_id': 'omi_cv1',
          'title': 'Weekly Sync #$i',
          'summary': 'Discussed roadmap and deliverables.',
          'has_audio': true,
          'status': 'completed',
          'language': 'en',
          'transcription_mode': 'smart',
          'has_smart_transcript': true,
          'duration_seconds': 300.0,
          'started_at': '2026-12-12T10:00:00Z',
          'created_at': '2026-12-12T10:00:00Z',
        }),
      );
      final prefs = await SharedPreferences.getInstance();
      final encoded = jsonEncode(fiftySmartSessions.map((s) => s.toJson()).toList());
      await prefs.setString('local_sessions_cache', encoded);

      final stored = prefs.getString('local_sessions_cache')!;
      expect(stored.length, lessThan(40 * 1024));
      expect(stored.contains('"smart_transcript"'), isFalse);
      expect(stored.contains('"has_smart_transcript":true'), isTrue);
    });

    testWidgets('SessionDetailScreen preserves loaded smartTranscript when lightweight list update arrives', (WidgetTester tester) async {
      SharedPreferences.setMockInitialValues({});
      await SettingsService.instance.init();

      const fullSmartText = 'Final cleaned smart transcript prose that must remain visible.';
      final initialSession = Session(
        id: 'sess_detail_preserve',
        deviceId: 'omi_cv1',
        title: 'Smart Detail Session',
        summary: 'Initial summary.',
        status: SessionStatus.completed,
        transcriptionMode: 'smart',
        smartTranscript: fullSmartText,
        hasSmartTranscript: true,
        durationSeconds: 30.0,
        startedAt: DateTime.now(),
        createdAt: DateTime.now(),
      );

      await tester.pumpWidget(
        MaterialApp(
          theme: LustrousTheme.light(),
          home: SessionDetailScreen(session: initialSession),
        ),
      );
      await tester.pump();

      expect(find.text('SMART'), findsOneWidget);
      expect(find.text(fullSmartText), findsOneWidget);

      // Simulate a lightweight list refresh arriving on SessionManager.instance.sessionsStream
      // with updated title/summary but omitted smart_transcript (hasSmartTranscript: true).
      final lightweightUpdate = Session(
        id: 'sess_detail_preserve',
        deviceId: 'omi_cv1',
        title: 'Smart Detail Session (Refreshed)',
        summary: 'Refreshed summary.',
        status: SessionStatus.completed,
        transcriptionMode: 'smart',
        smartTranscript: '',
        hasSmartTranscript: true,
        durationSeconds: 30.0,
        startedAt: initialSession.startedAt,
        createdAt: initialSession.createdAt,
      );
      SessionManager.instance.updateCachedSession(lightweightUpdate);
      await tester.pump();
      await tester.pump();

      // Title updates, SMART badge stays visible, and loaded smartTranscript prose is preserved
      expect(find.text('Smart Detail Session (Refreshed)'), findsWidgets);
      expect(find.text('SMART'), findsOneWidget);
      expect(find.text(fullSmartText), findsOneWidget);
    });
  });

  group('Screen IconButton Semantics Tests', () {
    Matcher accessibleButtonSemantics(
      String tooltip, {
      bool enabled = true,
      bool? focusable,
      SemanticsRole role = SemanticsRole.none,
    }) {
      final isFocusable = focusable ?? enabled;
      return matchesSemantics(
        tooltip: tooltip,
        isButton: true,
        hasEnabledState: true,
        isEnabled: enabled,
        hasTapAction: enabled,
        hasFocusAction: isFocusable,
        isFocusable: isFocusable,
        role: role,
      );
    }

    testWidgets('accessibleButtonSemantics matches both enabled and standard disabled IconButtons', (WidgetTester tester) async {
      final semantics = tester.ensureSemantics();
      try {
        await tester.pumpWidget(
          MaterialApp(
            home: Scaffold(
              body: Column(
                children: [
                  IconButton(
                    icon: const Icon(Icons.refresh),
                    tooltip: 'Refresh list',
                    onPressed: () {},
                  ),
                  const IconButton(
                    icon: Icon(Icons.delete_outline),
                    tooltip: 'Delete item',
                    onPressed: null,
                  ),
                ],
              ),
            ),
          ),
        );

        expect(
          tester.getSemantics(find.byTooltip('Refresh list')),
          accessibleButtonSemantics('Refresh list'),
        );
        expect(
          tester.getSemantics(find.byTooltip('Delete item')),
          accessibleButtonSemantics('Delete item', enabled: false),
        );
      } finally {
        semantics.dispose();
      }
    });

    testWidgets('HomeScreen exposes Refresh conversations and existing icon button labels', (WidgetTester tester) async {
      SharedPreferences.setMockInitialValues({});
      await SettingsService.instance.init();

      final semantics = tester.ensureSemantics();
      try {
        await tester.pumpWidget(
          MaterialApp(
            theme: LustrousTheme.light(),
            home: const HomeScreen(),
          ),
        );
        await tester.pump();

        for (final label in ['Refresh conversations', 'Settings', 'Dismiss setup banner']) {
          final finder = find.byTooltip(label);
          expect(finder, findsOneWidget);
          expect(tester.getSemantics(finder), accessibleButtonSemantics(label));
        }
      } finally {
        semantics.dispose();
      }
    });

    testWidgets('SessionDetailScreen exposes Play, Pause, and Replay audio labels as PlayerState changes', (WidgetTester tester) async {
      SharedPreferences.setMockInitialValues({});
      await SettingsService.instance.init();

      final playerStateController = StreamController<PlayerState>.broadcast(sync: true);
      addTearDown(playerStateController.close);

      final semantics = tester.ensureSemantics();
      try {
        final session = Session(
          id: 'sess_audio_a11y',
          deviceId: 'omi_dev',
          title: 'Playback Accessibility Test',
          summary: 'Verifying playback semantic labels.',
          status: SessionStatus.completed,
          hasAudio: true,
          durationSeconds: 30.0,
          startedAt: DateTime.now(),
          createdAt: DateTime.now(),
        );

        await tester.pumpWidget(
          MaterialApp(
            theme: LustrousTheme.light(),
            home: SessionDetailScreen(
              session: session,
              playerStateStreamForTesting: playerStateController.stream,
            ),
          ),
        );
        await tester.pump();

        // AppBar actions expose accessible names
        for (final label in ['Copy Transcript', 'Delete Conversation']) {
          final finder = find.byTooltip(label);
          expect(finder, findsOneWidget);
          expect(tester.getSemantics(finder), accessibleButtonSemantics(label));
        }

        // Initial idle/not-playing state -> Play audio
        playerStateController.add(PlayerState(false, ProcessingState.ready));
        await tester.pump();
        expect(find.byTooltip('Play audio'), findsOneWidget);
        expect(
          tester.getSemantics(find.byTooltip('Play audio')),
          accessibleButtonSemantics('Play audio'),
        );
        expect(find.byTooltip('Pause audio'), findsNothing);
        expect(find.byTooltip('Replay audio'), findsNothing);

        // Playing state -> Pause audio
        playerStateController.add(PlayerState(true, ProcessingState.ready));
        await tester.pump();
        expect(find.byTooltip('Pause audio'), findsOneWidget);
        expect(
          tester.getSemantics(find.byTooltip('Pause audio')),
          accessibleButtonSemantics('Pause audio'),
        );
        expect(find.byTooltip('Play audio'), findsNothing);
        expect(find.byTooltip('Replay audio'), findsNothing);

        // Completed state -> Replay audio
        playerStateController.add(PlayerState(true, ProcessingState.completed));
        await tester.pump();
        expect(find.byTooltip('Replay audio'), findsOneWidget);
        expect(
          tester.getSemantics(find.byTooltip('Replay audio')),
          accessibleButtonSemantics('Replay audio'),
        );
        expect(find.byTooltip('Play audio'), findsNothing);
        expect(find.byTooltip('Pause audio'), findsNothing);
      } finally {
        semantics.dispose();
      }
    });

    testWidgets('SettingsScreen toggles save action semantic label between Save settings and Saving settings', (WidgetTester tester) async {
      SharedPreferences.setMockInitialValues({
        'cloud_run_url': 'https://example.run.app',
      });
      await SettingsService.instance.init();

      final saveCompleter = Completer<http.Response>();

      final semantics = tester.ensureSemantics();
      try {
        await tester.pumpWidget(
          MaterialApp(
            theme: LustrousTheme.light(),
            home: SettingsScreen(
              httpGet: (uri) {
                if (uri.path.endsWith('/api/health')) {
                  return Future.value(http.Response('{"version":"1.0.0"}', 200));
                }
                return saveCompleter.future;
              },
            ),
          ),
        );
        await tester.pump();

        // Idle state exposes Save settings
        expect(find.byTooltip('Save settings'), findsOneWidget);
        expect(
          tester.getSemantics(find.byTooltip('Save settings')),
          accessibleButtonSemantics('Save settings'),
        );
        expect(find.byTooltip('Saving settings'), findsNothing);

        // Tapping Save enters _savingSettings=true and updates label to Saving settings
        await tester.tap(find.byTooltip('Save settings'));
        await tester.pump();

        expect(find.byTooltip('Saving settings'), findsOneWidget);
        expect(
          tester.getSemantics(find.byTooltip('Saving settings')),
          accessibleButtonSemantics(
            'Saving settings',
            enabled: false,
            focusable: true,
            role: SemanticsRole.loadingSpinner,
          ),
        );
        expect(find.byTooltip('Save settings'), findsNothing);

        // Completing save restores Save settings
        saveCompleter.complete(http.Response('{"auth_disabled":true}', 200));
        await tester.pumpAndSettle();

        expect(find.byTooltip('Save settings'), findsOneWidget);
        expect(
          tester.getSemantics(find.byTooltip('Save settings')),
          accessibleButtonSemantics('Save settings'),
        );
        expect(find.byTooltip('Saving settings'), findsNothing);
      } finally {
        semantics.dispose();
      }
    });
  });

  group('Chunked Live Transcript & Virtualized ListView Tests', () {
    test('SessionManager ingests 500 finalized turns and 2,500 interim tokens in linear time with exact liveTranscript output', () async {
      final sm = SessionManager.instance;
      sm.resetLiveTranscriptForTesting();
      addTearDown(() => sm.resetLiveTranscriptForTesting());

      int snapshotCount = 0;
      LiveTranscriptSnapshot? firstSnapshot;
      final sub = sm.liveTranscriptStream.listen((snap) {
        snapshotCount++;
        firstSnapshot ??= snap;
      });
      addTearDown(sub.cancel);

      final expectedTurns = <String>[];
      final sw = Stopwatch()..start();
      for (int t = 0; t < 500; t++) {
        for (int i = 1; i <= 5; i++) {
          sm.ingestTranscriptEventForTesting(
            LiveTranscriptEvent(
              text: 'Turn $t partial token stream segment $i with realistic speech content',
              isTurnComplete: false,
              timestamp: t + (i * 0.1),
            ),
          );
        }
        final finalText =
            'Turn $t completed sentence with realistic spoken transcript words for benchmarking.';
        expectedTurns.add(finalText);
        sm.ingestTranscriptEventForTesting(
          LiveTranscriptEvent(
            text: finalText,
            isTurnComplete: true,
            timestamp: t + 0.9,
          ),
        );
      }
      sw.stop();

      debugPrint(
        'POST-FIX chunked transcript (500 final + 2500 interim = 3000 events): '
        '${sw.elapsedMicroseconds} us (${(sw.elapsedMicroseconds / 1000).toStringAsFixed(2)} ms)',
      );

      await Future<void>.delayed(Duration.zero);

      expect(snapshotCount, 3000);
      expect(sm.currentLiveTranscript.finalizedTurns, hasLength(500));
      expect(sm.currentLiveTranscript.interimText, isEmpty);
      expect(sm.liveTranscript, expectedTurns.join(' '));
      expect(
        () => sm.currentLiveTranscript.finalizedTurns.add('mutate'),
        throwsUnsupportedError,
      );

      // Earlier snapshot must remain immutable even after subsequent turns and reset.
      expect(firstSnapshot, isNotNull);
      expect(firstSnapshot!.finalizedTurns, isEmpty);
      expect(
        firstSnapshot!.interimText,
        'Turn 0 partial token stream segment 1 with realistic speech content',
      );

      final finalSnapshot = sm.currentLiveTranscript;
      sm.resetLiveTranscriptForTesting();
      expect(sm.currentLiveTranscript.isEmpty, isTrue);
      expect(sm.liveTranscript, isEmpty);
      expect(finalSnapshot.finalizedTurns, hasLength(500));
    });

    test('SessionManager handles interim text before first final turn and legacy transcriptStream listeners', () async {
      final sm = SessionManager.instance;
      sm.resetLiveTranscriptForTesting();
      addTearDown(() => sm.resetLiveTranscriptForTesting());

      final legacyEmissions = <String>[];
      final legacySub = sm.transcriptStream.listen(legacyEmissions.add);
      addTearDown(legacySub.cancel);

      // Interim before first final turn: no leading space
      sm.ingestTranscriptEventForTesting(
        LiveTranscriptEvent(text: 'Hello there', isTurnComplete: false, timestamp: 1.0),
      );
      expect(sm.currentLiveTranscript.finalizedTurns, isEmpty);
      expect(sm.currentLiveTranscript.interimText, 'Hello there');
      expect(sm.liveTranscript, isEmpty);

      // Finalize first turn: clears interimText
      sm.ingestTranscriptEventForTesting(
        LiveTranscriptEvent(text: 'Hello there friend.', isTurnComplete: true, timestamp: 2.0),
      );
      expect(sm.currentLiveTranscript.finalizedTurns, ['Hello there friend.']);
      expect(sm.currentLiveTranscript.interimText, isEmpty);
      expect(sm.liveTranscript, 'Hello there friend.');

      // Interim for second turn
      sm.ingestTranscriptEventForTesting(
        LiveTranscriptEvent(text: 'How are', isTurnComplete: false, timestamp: 3.0),
      );
      expect(sm.currentLiveTranscript.finalizedTurns, ['Hello there friend.']);
      expect(sm.currentLiveTranscript.interimText, 'How are');

      await Future<void>.delayed(Duration.zero);
      expect(legacyEmissions, [
        'Hello there',
        'Hello there friend.',
        'Hello there friend. How are',
      ]);
    });

    testWidgets('LiveScreen virtualizes 200 transcript turns and avoids off-screen/header rebuilds on interim updates', (WidgetTester tester) async {
      final sm = SessionManager.instance;
      final t0 = DateTime.utc(2026, 12, 20, 12, 0, 0);
      sm.setRecordingStateForTesting(true, elapsedSeconds: 42);
      sm.resetAudioHealthForTesting(now: t0);
      sm.resetLiveTranscriptForTesting();
      addTearDown(() {
        sm.setRecordingStateForTesting(false);
        sm.resetAudioHealthForTesting();
        sm.resetLiveTranscriptForTesting();
      });

      // Seed 200 finalized turns before opening LiveScreen (also verifies reopen restoration)
      for (int i = 0; i < 200; i++) {
        sm.ingestTranscriptEventForTesting(
          LiveTranscriptEvent(
            text: 'Transcript turn #$i with enough words to occupy a full line.',
            isTurnComplete: true,
            timestamp: i.toDouble(),
          ),
        );
      }

      int timerBuilds = 0;
      int healthBuilds = 0;
      final builtIndices = <int>{};

      await tester.pumpWidget(
        MaterialApp(
          theme: LustrousTheme.light(),
          home: LiveScreen(
            onTimerBuild: () => timerBuilds++,
            onAudioHealthBuild: () => healthBuilds++,
            onTranscriptItemBuild: builtIndices.add,
          ),
        ),
      );
      // Pump frames so initial post-frame scroll runs
      await tester.pump();
      await tester.pump(const Duration(milliseconds: 300));

      expect(timerBuilds, 1);
      expect(healthBuilds, 1);

      final listFinder = find.byKey(const ValueKey('live_transcript_list'));
      expect(listFinder, findsOneWidget);
      expect(find.byType(ListView), findsOneWidget);
      expect(find.byType(SingleChildScrollView), findsNothing);

      // Virtualized ListView must mount far fewer than 200 Text widgets
      final mountedTranscriptTexts = tester
          .widgetList<Text>(
            find.descendant(of: listFinder, matching: find.byType(Text)),
          )
          .length;
      expect(mountedTranscriptTexts, greaterThan(0));
      expect(mountedTranscriptTexts, lessThan(200));

      // Clear tracked indices and emit a burst of interim tokens
      builtIndices.clear();
      for (int i = 0; i < 15; i++) {
        sm.ingestTranscriptEventForTesting(
          LiveTranscriptEvent(
            text: 'Interim live preview token $i',
            isTurnComplete: false,
            timestamp: 201.0 + (i * 0.05),
          ),
        );
      }
      await tester.pump();
      await tester.pump(const Duration(milliseconds: 300));

      // Timer and audio health builders must never rebuild for transcript emissions
      expect(timerBuilds, 1);
      expect(healthBuilds, 1);

      // Off-screen turns must not be rebuilt on interim updates
      expect(builtIndices.length, lessThan(200));

      // Verify disposing LiveScreen while a post-frame scroll callback is queued exits cleanly
      sm.ingestTranscriptEventForTesting(
        LiveTranscriptEvent(
          text: 'Final token right before dispose',
          isTurnComplete: true,
          timestamp: 205.0,
        ),
      );
      await tester.pumpWidget(const MaterialApp(home: SizedBox.shrink()));
      await tester.pump();
      expect(tester.takeException(), isNull);
    });

    testWidgets('LiveScreen preserves manual upward scroll when new interim tokens arrive and resumes near bottom', (WidgetTester tester) async {
      final sm = SessionManager.instance;
      final t0 = DateTime.utc(2026, 12, 20, 12, 30, 0);
      sm.setRecordingStateForTesting(true, elapsedSeconds: 90);
      sm.resetAudioHealthForTesting(now: t0);
      sm.resetLiveTranscriptForTesting();
      addTearDown(() {
        sm.setRecordingStateForTesting(false);
        sm.resetAudioHealthForTesting();
        sm.resetLiveTranscriptForTesting();
      });

      // Seed enough finalized turns to make the transcript list scrollable
      for (int i = 0; i < 40; i++) {
        sm.ingestTranscriptEventForTesting(
          LiveTranscriptEvent(
            text: 'Earlier conversation turn #$i with several words to fill the transcript viewport.',
            isTurnComplete: true,
            timestamp: i.toDouble(),
          ),
        );
      }

      await tester.pumpWidget(
        MaterialApp(
          theme: LustrousTheme.light(),
          home: const LiveScreen(),
        ),
      );
      // Let initial reopen scroll settle at the bottom (ListView.builder refines maxScrollExtent as items lay out)
      for (int i = 0; i < 3; i++) {
        await tester.pump();
        await tester.pump(const Duration(milliseconds: 350));
      }

      final listFinder = find.byKey(const ValueKey('live_transcript_list'));
      expect(listFinder, findsOneWidget);
      final scrollableState = tester.state<ScrollableState>(
        find.descendant(of: listFinder, matching: find.byType(Scrollable)),
      );
      final position = scrollableState.position;
      expect(position.maxScrollExtent, greaterThan(300.0));
      expect(position.extentAfter, lessThan(80.0));

      // 1. Mid-drag upward: interim tokens arriving while finger is held down must not snap back to bottom
      final gesture = await tester.startGesture(tester.getCenter(listFinder));
      await gesture.moveBy(const Offset(0, 180));
      await tester.pump();
      final offsetDuringDrag = position.pixels;
      expect(position.extentAfter, greaterThanOrEqualTo(80.0));

      sm.ingestTranscriptEventForTesting(
        LiveTranscriptEvent(
          text: 'Interim token while user is actively dragging upward',
          isTurnComplete: false,
          timestamp: 41.0,
        ),
      );
      await tester.pump();
      await tester.pump(const Duration(milliseconds: 100));
      expect(position.pixels, closeTo(offsetDuringDrag, 1.0));

      // Finish dragging further upward and release
      await gesture.moveBy(const Offset(0, 160));
      await tester.pump();
      await gesture.up();
      await tester.pump();
      await tester.pump(const Duration(milliseconds: 350));

      final scrolledUpOffset = position.pixels;
      expect(position.extentAfter, greaterThanOrEqualTo(80.0));

      // 2. Settled away from bottom: burst of interim tokens + finalized turn must preserve upward scroll position
      for (int i = 0; i < 10; i++) {
        sm.ingestTranscriptEventForTesting(
          LiveTranscriptEvent(
            text: 'Interim token burst #$i while reading earlier turns',
            isTurnComplete: false,
            timestamp: 42.0 + (i * 0.1),
          ),
        );
        await tester.pump();
      }
      sm.ingestTranscriptEventForTesting(
        LiveTranscriptEvent(
          text: 'Finalized turn while user is reading earlier turns.',
          isTurnComplete: true,
          timestamp: 44.0,
        ),
      );
      await tester.pump();
      await tester.pump(const Duration(milliseconds: 350));

      expect(position.pixels, closeTo(scrolledUpOffset, 1.0));
      expect(position.extentAfter, greaterThanOrEqualTo(80.0));

      // 3. Scroll back down to the bottom: auto-scroll should resume for subsequent interim tokens
      await tester.drag(listFinder, Offset(0, -(position.extentAfter + 200)));
      await tester.pump();
      await tester.pump(const Duration(milliseconds: 350));
      expect(position.extentAfter, lessThan(80.0));

      sm.ingestTranscriptEventForTesting(
        LiveTranscriptEvent(
          text: 'New turn after returning to bottom should auto-scroll cleanly.',
          isTurnComplete: true,
          timestamp: 45.0,
        ),
      );
      sm.ingestTranscriptEventForTesting(
        LiveTranscriptEvent(
          text: 'Follow-up interim token at bottom',
          isTurnComplete: false,
          timestamp: 46.0,
        ),
      );
      await tester.pump();
      await tester.pump();
      await tester.pump(const Duration(milliseconds: 350));

      expect(position.extentAfter, lessThan(1.0));
      expect(tester.takeException(), isNull);
    });
  });

  group('SessionDetailScreen Playback Performance & Virtualization Tests', () {
    testWidgets(
      'SessionDetailScreen scopes 5 Hz playback ticks to scrubber and visible segment boundaries on 200-segment sessions',
      (WidgetTester tester) async {
        tester.view.physicalSize = const Size(800, 915);
        tester.view.devicePixelRatio = 1.0;
        addTearDown(tester.view.resetPhysicalSize);
        addTearDown(tester.view.resetDevicePixelRatio);

        SharedPreferences.setMockInitialValues({});
        await SettingsService.instance.init();

        final playerStateController = StreamController<PlayerState>.broadcast(sync: true);
        final positionController = StreamController<Duration>.broadcast(sync: true);
        addTearDown(playerStateController.close);
        addTearDown(positionController.close);

        final segments = List<Segment>.generate(
          200,
          (i) => Segment(
            speaker: 'Speaker ${(i % 3) + 1}',
            speakerId: i % 3,
            text: 'Speaker turn #$i discussing architecture and playback performance.',
            start: i * 5.0,
            end: (i + 1) * 5.0,
          ),
        );

        final session = Session(
          id: 'sess_playback_perf_200',
          deviceId: 'omi_dev',
          title: '200-Segment Playback Performance',
          summary: 'Verifying scoped ValueNotifier updates and SliverList virtualization.',
          status: SessionStatus.completed,
          hasAudio: true,
          durationSeconds: 1000.0,
          startedAt: DateTime(2026, 12, 21, 10, 0),
          createdAt: DateTime(2026, 12, 21, 10, 0),
          segments: segments,
        );

        int headerBuilds = 0;
        int scrubberBuilds = 0;
        int segmentBuilds = 0;
        final builtSegmentIndices = <int>{};

        await tester.pumpWidget(
          MaterialApp(
            theme: LustrousTheme.light(),
            home: SessionDetailScreen(
              session: session,
              playerStateStreamForTesting: playerStateController.stream,
              positionStreamForTesting: positionController.stream,
              onHeaderBuild: () => headerBuilds++,
              onScrubberBuild: () => scrubberBuilds++,
              onSegmentBuild: (idx) {
                segmentBuilds++;
                builtSegmentIndices.add(idx);
              },
            ),
          ),
        );
        await tester.pump();

        expect(headerBuilds, 1);
        expect(find.byType(CustomScrollView), findsOneWidget);
        expect(find.byType(ListView), findsNothing);

        final mountedTiles = tester.widgetList<TranscriptSegmentTile>(
          find.byType(TranscriptSegmentTile, skipOffstage: false),
        ).toList();
        expect(mountedTiles.length, greaterThanOrEqualTo(2));
        expect(mountedTiles.length, lessThan(200));
        expect(builtSegmentIndices.length, lessThan(200));
        expect(mountedTiles[0].isPlaying, isTrue);
        expect(mountedTiles[1].isPlaying, isFalse);

        // Reset counters before emitting 50 synthetic 5 Hz ticks (0.2s -> 10.0s)
        headerBuilds = 0;
        scrubberBuilds = 0;
        segmentBuilds = 0;
        builtSegmentIndices.clear();

        for (int tick = 1; tick <= 50; tick++) {
          positionController.add(Duration(milliseconds: tick * 200));
          await tester.pump();

          if (tick == 24) {
            // At 4.8s: still inside segment 0, zero segment tile rebuilds should have occurred
            expect(segmentBuilds, 0);
            final tiles = tester.widgetList<TranscriptSegmentTile>(
              find.byType(TranscriptSegmentTile, skipOffstage: false),
            ).toList();
            expect(tiles[0].isPlaying, isTrue);
            expect(tiles[1].isPlaying, isFalse);
          } else if (tick == 25) {
            // At 5.0s: shared boundary highlights both segment 0 [0, 5] and segment 1 [5, 10]
            final tiles = tester.widgetList<TranscriptSegmentTile>(
              find.byType(TranscriptSegmentTile, skipOffstage: false),
            ).toList();
            expect(tiles[0].isPlaying, isTrue);
            expect(tiles[1].isPlaying, isTrue);
          } else if (tick == 26) {
            // At 5.2s: strictly inside segment 1
            final tiles = tester.widgetList<TranscriptSegmentTile>(
              find.byType(TranscriptSegmentTile, skipOffstage: false),
            ).toList();
            expect(tiles[0].isPlaying, isFalse);
            expect(tiles[1].isPlaying, isTrue);
          }
        }

        // ignore: avoid_print
        print(
          'POST-FIX playback (200 segments, 50 ticks @ 5 Hz): '
          'headerBuilds=$headerBuilds, scrubberBuilds=$scrubberBuilds, '
          'segmentBuilds=$segmentBuilds (mountedTiles=${mountedTiles.length})',
        );

        // 0 additional header rebuilds across 50 ticks (baseline: 50)
        expect(headerBuilds, 0);
        // Exactly 50 scrubber rebuilds across 50 ticks
        expect(scrubberBuilds, 50);
        // Only visible/cached viewport tiles rebuilt on the 3 boundary crossings (5.0s, 5.2s, 10.0s)
        // vs 10,000 baseline builds (200 segments * 50 ticks)
        expect(segmentBuilds, greaterThan(0));
        expect(segmentBuilds, lessThanOrEqualTo(mountedTiles.length * 3));
        expect(builtSegmentIndices.length, lessThan(200));

        // Scrubber and elapsed time reflect final 10.0s position
        final scrubber = tester.widget<AccessibleAudioScrubber>(
          find.byType(AccessibleAudioScrubber),
        );
        expect(scrubber.value, closeTo(10.0, 0.001));
        expect(find.text('00:10'), findsOneWidget);

        // Dispose cleanly while position stream is still open
        await tester.pumpWidget(const MaterialApp(home: SizedBox.shrink()));
        await tester.pump();
        positionController.add(const Duration(seconds: 12));
        await tester.pump();
        expect(tester.takeException(), isNull);
      },
    );

    testWidgets(
      'SessionDetailScreen recomputes active segment highlights when session updates replace segments',
      (WidgetTester tester) async {
        tester.view.physicalSize = const Size(800, 915);
        tester.view.devicePixelRatio = 1.0;
        addTearDown(tester.view.resetPhysicalSize);
        addTearDown(tester.view.resetDevicePixelRatio);

        SharedPreferences.setMockInitialValues({});
        await SettingsService.instance.init();

        final positionController = StreamController<Duration>.broadcast(sync: true);
        addTearDown(positionController.close);

        final initialSession = Session(
          id: 'sess_update_active_seg',
          deviceId: 'omi_dev',
          title: 'Session Update Highlight Test',
          status: SessionStatus.completed,
          hasAudio: true,
          durationSeconds: 15.0,
          startedAt: DateTime(2026, 12, 21, 11, 0),
          createdAt: DateTime(2026, 12, 21, 11, 0),
          segments: [
            Segment(speaker: 'Speaker 1', speakerId: 0, text: 'First turn.', start: 0.0, end: 4.0),
            Segment(speaker: 'Speaker 2', speakerId: 1, text: 'Second turn.', start: 4.0, end: 8.0),
          ],
        );

        await tester.pumpWidget(
          MaterialApp(
            theme: LustrousTheme.light(),
            home: SessionDetailScreen(
              session: initialSession,
              positionStreamForTesting: positionController.stream,
            ),
          ),
        );
        await tester.pump();

        positionController.add(const Duration(seconds: 6));
        await tester.pump();

        var tiles = tester.widgetList<TranscriptSegmentTile>(
          find.byType(TranscriptSegmentTile, skipOffstage: false),
        ).toList();
        expect(tiles[0].isPlaying, isFalse);
        expect(tiles[1].isPlaying, isTrue);

        // Replace session segments so 6.0s now falls inside segment 0
        final updatedSession = initialSession.copyWith(
          segments: [
            Segment(speaker: 'Speaker 1', speakerId: 0, text: 'Extended first turn.', start: 0.0, end: 7.0),
            Segment(speaker: 'Speaker 2', speakerId: 1, text: 'Shifted second turn.', start: 7.0, end: 12.0),
          ],
        );
        SessionManager.instance.updateCachedSession(updatedSession);
        await tester.pump();
        await tester.pump();

        tiles = tester.widgetList<TranscriptSegmentTile>(
          find.byType(TranscriptSegmentTile, skipOffstage: false),
        ).toList();
        expect(tiles[0].isPlaying, isTrue);
        expect(tiles[1].isPlaying, isFalse);
      },
    );
  });
}

class _FakeLiveWebSocketSink implements WebSocketSink {
  final List<dynamic> sentMessages;
  final VoidCallback onClose;
  final Completer<void> _done = Completer<void>();

  _FakeLiveWebSocketSink(this.sentMessages, this.onClose);

  @override
  void add(dynamic data) {
    sentMessages.add(data);
  }

  @override
  void addError(Object error, [StackTrace? stackTrace]) {}

  @override
  Future addStream(Stream stream) async {
    await for (final item in stream) {
      add(item);
    }
  }

  @override
  Future close([int? closeCode, String? closeReason]) async {
    onClose();
    if (!_done.isCompleted) {
      _done.complete();
    }
  }

  @override
  Future get done => _done.future;
}

class _FakeLiveWebSocketChannel implements WebSocketChannel {
  final StreamController<dynamic> _incoming = StreamController<dynamic>.broadcast();
  final List<dynamic> sentMessages = [];
  late final _FakeLiveWebSocketSink _sink;
  final bool failReady;
  int? _closeCode;
  String? _closeReason;

  _FakeLiveWebSocketChannel({this.failReady = false}) {
    _sink = _FakeLiveWebSocketSink(sentMessages, () {
      if (!_incoming.isClosed) {
        _incoming.close();
      }
    });
  }

  void serverSend(dynamic data) {
    if (!_incoming.isClosed) {
      _incoming.add(data);
    }
  }

  Future<void> serverClose({int? code, String? reason}) async {
    _closeCode = code;
    _closeReason = reason;
    if (!_incoming.isClosed) {
      await _incoming.close();
    }
  }

  @override
  Stream<dynamic> get stream => _incoming.stream;

  @override
  WebSocketSink get sink => _sink;

  @override
  Future<void> get ready =>
      failReady ? Future<void>.error(Exception('connect refused')) : Future<void>.value();

  @override
  int? get closeCode => _closeCode;

  @override
  String? get closeReason => _closeReason;

  @override
  String? get protocol => null;

  @override
  dynamic noSuchMethod(Invocation invocation) => super.noSuchMethod(invocation);
}

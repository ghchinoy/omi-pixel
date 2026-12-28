import 'dart:async';
import 'dart:convert';
import 'dart:typed_data';

import 'package:flutter_blue_plus/flutter_blue_plus.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:just_audio/just_audio.dart';
import 'package:material_ui/material_ui.dart';
import 'package:shared_preferences/shared_preferences.dart';

import 'package:omi_pixel/models/backend_access_status.dart';
import 'package:omi_pixel/models/device.dart';
import 'package:omi_pixel/models/segment.dart';
import 'package:omi_pixel/models/session.dart';
import 'package:omi_pixel/services/api_client.dart';
import 'package:omi_pixel/services/audio_decoder.dart';
import 'package:omi_pixel/services/auth_service.dart';
import 'package:omi_pixel/services/ble_service.dart';
import 'package:omi_pixel/services/diagnostic_log_service.dart';
import 'package:omi_pixel/services/omi_ble_protocol.dart';
import 'package:omi_pixel/services/session_cache_store.dart';
import 'package:omi_pixel/services/session_manager.dart';
import 'package:omi_pixel/services/settings_service.dart';
import 'package:omi_pixel/theme/lustrous_theme.dart';
import 'package:omi_pixel/ui/session_detail_screen.dart';
import 'package:omi_pixel/ui/settings_screen.dart';
import 'package:omi_pixel/ui/widgets/accessible_audio_scrubber.dart';

Session _makeSession({
  String id = 'sess_polish_1',
  String title = 'Pixel Polish Session',
  String summary = 'Concise summary of the conversation.',
  SessionStatus status = SessionStatus.completed,
  bool hasAudio = true,
  String audioUrl = '/api/sessions/sess_polish_1/audio',
  double durationSeconds = 60.0,
  List<Segment>? segments,
}) {
  final now = DateTime.utc(2026, 12, 28, 12, 0, 0);
  return Session(
    id: id,
    deviceId: 'omi_cv1',
    title: title,
    summary: summary,
    status: status,
    hasAudio: hasAudio,
    audioUrl: audioUrl,
    durationSeconds: durationSeconds,
    startedAt: now,
    createdAt: now,
    segments: segments ??
        [
          Segment(
            speaker: 'Speaker 1',
            speakerId: 0,
            text: 'First turn at the beginning.',
            start: 0.0,
            end: 8.0,
          ),
          Segment(
            speaker: 'Speaker 2',
            speakerId: 1,
            text: 'Second turn starting at twelve seconds.',
            start: 12.0,
            end: 25.0,
          ),
        ],
  );
}

void main() {
  setUp(() async {
    SharedPreferences.setMockInitialValues({
      'cloud_run_url': 'https://omi.example.run.app',
    });
    await SettingsService.instance.init();
    AuthService.instance.resetForTesting();
    await DiagnosticLogService.instance.resetForTesting();
    SessionManager.instance.setCacheStoreForTesting(SessionCacheStore());
    await SessionManager.instance.clearCachedSessions();
    BleService.instance.setCurrentDeviceForTesting(null);
  });

  tearDown(() async {
    BleService.instance.setCurrentDeviceForTesting(null);
    await SessionManager.instance.clearCachedSessions();
  });

  group('1. Lazy WAV Preload on SessionDetailScreen', () {
    testWidgets(
      'mounting SessionDetailScreen makes 0 audioLoader calls even after detail refresh; Play loads once and subsequent Play/Pause reuse loaded player',
      (WidgetTester tester) async {
        int loadCalls = 0;
        int playCalls = 0;
        int pauseCalls = 0;
        final playerStateController = StreamController<PlayerState>.broadcast(sync: true);
        addTearDown(playerStateController.close);

        final session = _makeSession(durationSeconds: 75.0);

        await tester.pumpWidget(
          MaterialApp(
            theme: LustrousTheme.light(),
            home: SessionDetailScreen(
              session: session,
              audioLoader: (url, {headers}) async {
                loadCalls++;
              },
              tokenProvider: ({bool forceRefresh = false}) async => 'jwt-token',
              sessionDetailFetcher: (id) async => session.copyWith(
                summary: 'Updated remote summary.',
              ),
              onAudioPlayForTesting: () {
                playCalls++;
                playerStateController.add(PlayerState(true, ProcessingState.ready));
              },
              onAudioPauseForTesting: () {
                pauseCalls++;
                playerStateController.add(PlayerState(false, ProcessingState.ready));
              },
            ),
          ),
        );
        await tester.pumpAndSettle();

        // Mounting + remote detail refresh must NOT eagerly fetch WAV audio
        expect(loadCalls, 0);
        expect(find.text('Session Recording (16kHz WAV)'), findsOneWidget);
        expect(find.byIcon(Icons.play_circle_fill), findsOneWidget);
        expect(find.text('Tap turn to listen'), findsOneWidget);

        // Scrubber is immediately visible and reflects session duration
        final scrubber = tester.widget<AccessibleAudioScrubber>(
          find.byType(AccessibleAudioScrubber),
        );
        expect(scrubber.max, closeTo(75.0, 0.001));

        // Tap Play -> loads audio once and starts playback
        await tester.tap(find.byTooltip('Play audio'));
        await tester.pumpAndSettle();
        expect(loadCalls, 1);
        expect(playCalls, 1);

        // Subsequent Play tap operates on already-loaded player without re-fetching
        await tester.tap(find.byTooltip('Play audio'));
        await tester.pumpAndSettle();
        expect(loadCalls, 1);
        expect(playCalls, 2);
        expect(pauseCalls, 0);
      },
    );

    testWidgets(
      'rapid Play / turn taps while on-demand load is in flight only trigger 1 audioLoader call',
      (WidgetTester tester) async {
        int loadCalls = 0;
        int playCalls = 0;
        final seeks = <Duration>[];
        final loadCompleter = Completer<void>();

        final session = _makeSession();

        await tester.pumpWidget(
          MaterialApp(
            theme: LustrousTheme.light(),
            home: SessionDetailScreen(
              session: session,
              audioLoader: (url, {headers}) {
                loadCalls++;
                return loadCompleter.future;
              },
              tokenProvider: ({bool forceRefresh = false}) async => 'jwt-token',
              sessionDetailFetcher: (_) async => null,
              onAudioPlayForTesting: () => playCalls++,
              onAudioSeekForTesting: seeks.add,
            ),
          ),
        );
        await tester.pumpAndSettle();
        expect(loadCalls, 0);

        // Tap Play to kick off load, then tap a transcript turn while load is in flight
        await tester.tap(find.byTooltip('Play audio'));
        await tester.pump();
        expect(loadCalls, 1);

        final secondTurn = find.text('Second turn starting at twelve seconds.');
        await tester.ensureVisible(secondTurn);
        await tester.pump();
        await tester.tap(secondTurn);
        await tester.pump();
        expect(loadCalls, 1, reason: 'In-flight guard must prevent double-loading');

        loadCompleter.complete();
        await tester.pumpAndSettle();

        expect(loadCalls, 1);
        expect(playCalls, 1);
        expect(seeks, [const Duration(seconds: 12)]);
      },
    );

    testWidgets(
      'tapping a transcript turn or seeking scrubber while unloaded loads once and seeks without re-loading on later seeks',
      (WidgetTester tester) async {
        int loadCalls = 0;
        int playCalls = 0;
        final seeks = <Duration>[];

        final session = _makeSession(durationSeconds: 60.0);

        await tester.pumpWidget(
          MaterialApp(
            theme: LustrousTheme.light(),
            home: SessionDetailScreen(
              session: session,
              audioLoader: (url, {headers}) async {
                loadCalls++;
              },
              tokenProvider: ({bool forceRefresh = false}) async => 'jwt-token',
              sessionDetailFetcher: (_) async => null,
              onAudioPlayForTesting: () => playCalls++,
              onAudioSeekForTesting: seeks.add,
            ),
          ),
        );
        await tester.pumpAndSettle();
        expect(loadCalls, 0);

        // Tap second transcript turn -> triggers single on-demand load + seek + play
        final secondTurn = find.text('Second turn starting at twelve seconds.');
        await tester.ensureVisible(secondTurn);
        await tester.pumpAndSettle();
        await tester.tap(secondTurn);
        await tester.pumpAndSettle();
        expect(loadCalls, 1);
        expect(playCalls, 1);
        expect(seeks, [const Duration(seconds: 12)]);

        // Tap first transcript turn -> seeks immediately without re-loading
        final firstTurn = find.text('First turn at the beginning.');
        await tester.ensureVisible(firstTurn);
        await tester.pumpAndSettle();
        await tester.tap(firstTurn);
        await tester.pumpAndSettle();
        expect(loadCalls, 1);
        expect(playCalls, 2);
        expect(seeks, [const Duration(seconds: 12), Duration.zero]);

        // Scrubber change while already loaded -> seeks without re-loading or toggling play
        final slider = tester.widget<Slider>(find.byType(Slider));
        slider.onChanged!(30.0);
        await tester.pump();
        expect(loadCalls, 1);
        expect(playCalls, 2);
        expect(seeks.last, const Duration(seconds: 30));
      },
    );

    testWidgets(
      'seeking scrubber while unloaded loads once with initialSeek and autoPlay',
      (WidgetTester tester) async {
        int loadCalls = 0;
        int playCalls = 0;
        final seeks = <Duration>[];

        await tester.pumpWidget(
          MaterialApp(
            theme: LustrousTheme.light(),
            home: SessionDetailScreen(
              session: _makeSession(durationSeconds: 100.0),
              audioLoader: (url, {headers}) async {
                loadCalls++;
              },
              tokenProvider: ({bool forceRefresh = false}) async => 'jwt-token',
              sessionDetailFetcher: (_) async => null,
              onAudioPlayForTesting: () => playCalls++,
              onAudioSeekForTesting: seeks.add,
            ),
          ),
        );
        await tester.pumpAndSettle();
        expect(loadCalls, 0);

        final slider = tester.widget<Slider>(find.byType(Slider));
        slider.onChanged!(45.0);
        await tester.pumpAndSettle();

        expect(loadCalls, 1);
        expect(playCalls, 1);
        expect(seeks, [const Duration(seconds: 45)]);
      },
    );
  });

  group('2. Lifecycle-Aware, Non-Overlapping Processing Polling', () {
    testWidgets(
      'pauses polling when backgrounded and triggers immediate poll + resumes schedule on resume',
      (WidgetTester tester) async {
        int fetchCalls = 0;
        final processingSession = _makeSession(
          id: 'sess_poll_lifecycle',
          status: SessionStatus.processing,
          summary: '',
          segments: const [],
        );

        await tester.pumpWidget(
          MaterialApp(
            theme: LustrousTheme.light(),
            home: SessionDetailScreen(
              session: processingSession,
              audioLoader: (_, {headers}) async {},
              sessionDetailFetcher: (id) async {
                fetchCalls++;
                return processingSession;
              },
            ),
          ),
        );
        await tester.pump();

        // Initial mount fetch
        expect(fetchCalls, 1);

        // Foreground 4s tick triggers poll #2
        await tester.pump(const Duration(seconds: 4));
        await tester.pump();
        expect(fetchCalls, 2);

        // Background the app -> polling must pause completely
        tester.binding.handleAppLifecycleStateChanged(AppLifecycleState.paused);
        await tester.pump();

        await tester.pump(const Duration(seconds: 12));
        await tester.pump();
        expect(fetchCalls, 2, reason: 'No polls may fire while app is paused');

        // Other non-resumed states also stay paused
        tester.binding.handleAppLifecycleStateChanged(AppLifecycleState.inactive);
        await tester.pump(const Duration(seconds: 8));
        expect(fetchCalls, 2);

        tester.binding.handleAppLifecycleStateChanged(AppLifecycleState.hidden);
        await tester.pump(const Duration(seconds: 8));
        expect(fetchCalls, 2);

        // Resuming triggers an immediate poll and resumes 4s schedule
        tester.binding.handleAppLifecycleStateChanged(AppLifecycleState.resumed);
        await tester.pump();
        expect(fetchCalls, 3, reason: 'Returning to resumed must trigger an immediate poll');

        await tester.pump(const Duration(seconds: 4));
        await tester.pump();
        expect(fetchCalls, 4, reason: 'Polling schedule must resume after returning to foreground');

        // Dispose cleanly so no pending timer remains
        await tester.pumpWidget(const MaterialApp(home: SizedBox.shrink()));
        await tester.pump();
      },
    );

    testWidgets(
      'slow in-flight poll never overlaps with subsequent 4s timer ticks',
      (WidgetTester tester) async {
        int fetchCalls = 0;
        final slowFetchCompleter = Completer<Session?>();
        final processingSession = _makeSession(
          id: 'sess_poll_slow',
          status: SessionStatus.processing,
          summary: '',
          segments: const [],
        );

        await tester.pumpWidget(
          MaterialApp(
            theme: LustrousTheme.light(),
            home: SessionDetailScreen(
              session: processingSession,
              audioLoader: (_, {headers}) async {},
              sessionDetailFetcher: (id) {
                fetchCalls++;
                if (fetchCalls == 1) {
                  return Future<Session?>.value(processingSession);
                }
                if (fetchCalls == 2) {
                  return slowFetchCompleter.future;
                }
                return Future<Session?>.value(
                  processingSession.copyWith(
                    status: SessionStatus.completed,
                    summary: 'Finished after slow poll.',
                  ),
                );
              },
            ),
          ),
        );
        await tester.pump();
        expect(fetchCalls, 1);

        // 4s later, poll #2 begins and hangs on slowFetchCompleter
        await tester.pump(const Duration(seconds: 4));
        await tester.pump();
        expect(fetchCalls, 2);

        // Even after 12 seconds (>3 poll intervals), NO overlapping poll #3 may start
        await tester.pump(const Duration(seconds: 4));
        await tester.pump(const Duration(seconds: 4));
        await tester.pump(const Duration(seconds: 4));
        expect(fetchCalls, 2, reason: 'Overlapping getSession requests must be prevented');

        // Complete slow poll #2 -> next poll is scheduled 4s after completion
        slowFetchCompleter.complete(processingSession);
        await tester.pump();
        expect(fetchCalls, 2);

        await tester.pump(const Duration(seconds: 3));
        expect(fetchCalls, 2);

        await tester.pump(const Duration(seconds: 1));
        await tester.pump();
        expect(fetchCalls, 3);
        expect(find.text('Finished after slow poll.'), findsOneWidget);

        // Once completed, polling stops
        await tester.pump(const Duration(seconds: 8));
        expect(fetchCalls, 3);
      },
    );
  });

  group('3. Non-Blocking BLE DIS Metadata Reads on BleService.connect', () {
    test(
      'connect() returns immediately while readDeviceInformation() is pending, then enriches currentDevice and deviceStream when DIS completes',
      () async {
        final disCompleter = Completer<BleDeviceInformation>();
        final connStateController = StreamController<BluetoothConnectionState>.broadcast();
        addTearDown(connStateController.close);

        final emittedDevices = <OmiDeviceInfo?>[];
        final sub = BleService.instance.deviceStream.listen(emittedDevices.add);
        addTearDown(sub.cancel);

        final target = OmiDeviceInfo(id: 'AA:BB:CC:DD:EE:01', name: 'Omi CV1');

        final connected = await BleService.instance
            .connect(
              target,
              connectTransport: (_) async {},
              readCodec: () async => 21,
              readBatteryLevel: () async => 88,
              readDeviceInformation: () => disCompleter.future,
              connectionStateStream: connStateController.stream,
              attachCharacteristics: () async {},
            )
            .timeout(const Duration(milliseconds: 500));

        expect(connected, isTrue);
        expect(BleService.instance.currentDevice?.isConnected, isTrue);
        expect(BleService.instance.currentDevice?.codec, DeviceCodec.opusCV1);
        expect(BleService.instance.currentDevice?.batteryLevel, 88);
        expect(BleService.instance.currentDevice?.modelNumber, isNull);

        // Complete background DIS read
        disCompleter.complete(
          const BleDeviceInformation(
            modelNumber: 'Omi CV 1',
            firmwareRevision: '3.0.18',
            hardwareRevision: '5.0',
            manufacturerName: 'Based Hardware',
          ),
        );
        await Future<void>.delayed(const Duration(milliseconds: 20));

        final enriched = BleService.instance.currentDevice;
        expect(enriched?.isConnected, isTrue);
        expect(enriched?.modelNumber, 'Omi CV 1');
        expect(enriched?.firmwareRevision, '3.0.18');
        expect(enriched?.hardwareRevision, '5.0');
        expect(enriched?.manufacturerName, 'Based Hardware');
        expect(enriched?.hardwareSummary, 'Omi CV 1 • FW 3.0.18 • HW 5.0');
        expect(emittedDevices.length, greaterThanOrEqualTo(2));
        expect(emittedDevices.last?.modelNumber, 'Omi CV 1');

        // Background SharedPreferences persistence also recorded last device
        final last = await BleService.instance.getLastConnectedDevice();
        expect(last?.id, target.id);
        expect(last?.name, target.name);

        await BleService.instance.disconnect(disconnectTransport: () async {});
      },
    );

    test(
      'stale DIS completion after disconnect() or connecting another device is discarded cleanly',
      () async {
        final firstDisCompleter = Completer<BleDeviceInformation>();
        final secondDisCompleter = Completer<BleDeviceInformation>();
        final conn1 = StreamController<BluetoothConnectionState>.broadcast();
        final conn2 = StreamController<BluetoothConnectionState>.broadcast();
        addTearDown(conn1.close);
        addTearDown(conn2.close);

        // Connect device 1 -> disconnect before DIS completes
        final ok1 = await BleService.instance.connect(
          OmiDeviceInfo(id: 'DEV-1', name: 'Omi One'),
          connectTransport: (_) async {},
          readCodec: () async => 20,
          readBatteryLevel: () async => 70,
          readDeviceInformation: () => firstDisCompleter.future,
          connectionStateStream: conn1.stream,
          attachCharacteristics: () async {},
        );
        expect(ok1, isTrue);

        await BleService.instance.disconnect(disconnectTransport: () async {});
        expect(BleService.instance.currentDevice, isNull);

        // Late DIS resolution for DEV-1 must not resurrect or emit stale device info
        final eventsAfterDisconnect = <OmiDeviceInfo?>[];
        final sub = BleService.instance.deviceStream.listen(eventsAfterDisconnect.add);
        addTearDown(sub.cancel);

        firstDisCompleter.complete(
          const BleDeviceInformation(
            modelNumber: 'Stale Model',
            firmwareRevision: '1.0.0',
          ),
        );
        await Future<void>.delayed(const Duration(milliseconds: 20));
        expect(BleService.instance.currentDevice, isNull);
        expect(eventsAfterDisconnect, isEmpty);

        // Now connect DEV-2 while an earlier DEV-1 DIS wouldn't affect it,
        // and verify connecting DEV-3 invalidates DEV-2's pending DIS
        final ok2 = await BleService.instance.connect(
          OmiDeviceInfo(id: 'DEV-2', name: 'Omi Two'),
          connectTransport: (_) async {},
          readCodec: () async => 20,
          readBatteryLevel: () async => 80,
          readDeviceInformation: () => secondDisCompleter.future,
          connectionStateStream: conn2.stream,
          attachCharacteristics: () async {},
        );
        expect(ok2, isTrue);

        final ok3 = await BleService.instance.connect(
          OmiDeviceInfo(id: 'DEV-3', name: 'Omi Three'),
          connectTransport: (_) async {},
          readCodec: () async => 21,
          readBatteryLevel: () async => 95,
          readDeviceInformation: () async => const BleDeviceInformation(
            modelNumber: 'Omi Three Model',
            firmwareRevision: '3.1.0',
          ),
          connectionStateStream: conn2.stream,
          attachCharacteristics: () async {},
        );
        expect(ok3, isTrue);
        await Future<void>.delayed(const Duration(milliseconds: 20));

        // Now resolve stale DEV-2 DIS -> must NOT overwrite DEV-3 metadata
        secondDisCompleter.complete(
          const BleDeviceInformation(
            modelNumber: 'Wrong DEV-2 Model',
            firmwareRevision: '0.0.1',
          ),
        );
        await Future<void>.delayed(const Duration(milliseconds: 20));

        expect(BleService.instance.currentDevice?.id, 'DEV-3');
        expect(BleService.instance.currentDevice?.modelNumber, 'Omi Three Model');
        expect(BleService.instance.currentDevice?.firmwareRevision, '3.1.0');

        await BleService.instance.disconnect(disconnectTransport: () async {});
      },
    );
  });

  group('4. Respect Server Default SUMMARY_MODEL', () {
    test(
      'SettingsService defaults to auto and ApiClient omits summary_model unless explicitly overridden',
      () async {
        SharedPreferences.setMockInitialValues({});
        await SettingsService.instance.init();

        expect(SettingsService.instance.summaryModel, 'auto');
        expect(SettingsService.instance.isServerDefaultSummaryModel, isTrue);

        Uri? capturedUploadUri;
        final uploadAutoRes = await ApiClient.instance.uploadAudioDetailed(
          'sess_model_auto',
          wavBytes: AudioDecoder.createWav(Uint8List(320)),
          baseUrlOverride: 'https://omi.example.run.app',
          tokenProvider: ({bool forceRefresh = false}) async => 'tok',
          sendRequest: (req) async {
            capturedUploadUri = req.url;
            return http.Response(
              jsonEncode({
                'id': 'sess_model_auto',
                'device_id': 'omi_1',
                'title': 'Auto Model',
                'status': 'completed',
                'started_at': '2026-12-28T10:00:00Z',
                'created_at': '2026-12-28T10:00:00Z',
              }),
              200,
            );
          },
        );
        expect(uploadAutoRes.isSuccess, isTrue);
        expect(capturedUploadUri?.queryParameters.containsKey('summary_model'), isFalse);

        Uri? capturedReprocessUri;
        final reprocessAutoRes = await ApiClient.instance.reprocessSession(
          'sess_model_auto',
          baseUrlOverride: 'https://omi.example.run.app',
          tokenProvider: ({bool forceRefresh = false}) async => 'tok',
          httpPost: (uri, {headers}) async {
            capturedReprocessUri = uri;
            return http.Response(
              jsonEncode({
                'id': 'sess_model_auto',
                'device_id': 'omi_1',
                'title': 'Auto Model',
                'status': 'processing',
                'started_at': '2026-12-28T10:00:00Z',
                'created_at': '2026-12-28T10:00:00Z',
              }),
              202,
            );
          },
        );
        expect(reprocessAutoRes.isSuccess, isTrue);
        expect(capturedReprocessUri?.queryParameters.containsKey('summary_model'), isFalse);

        // Explicit user override includes summary_model query param
        SettingsService.instance.summaryModel = 'gemini-helium';
        expect(SettingsService.instance.isServerDefaultSummaryModel, isFalse);

        await ApiClient.instance.uploadAudioDetailed(
          'sess_model_override',
          wavBytes: AudioDecoder.createWav(Uint8List(320)),
          baseUrlOverride: 'https://omi.example.run.app',
          tokenProvider: ({bool forceRefresh = false}) async => 'tok',
          sendRequest: (req) async {
            capturedUploadUri = req.url;
            return http.Response(
              jsonEncode({
                'id': 'sess_model_override',
                'device_id': 'omi_1',
                'title': 'Explicit Override',
                'status': 'completed',
                'started_at': '2026-12-28T10:00:00Z',
                'created_at': '2026-12-28T10:00:00Z',
              }),
              200,
            );
          },
        );
        expect(capturedUploadUri?.queryParameters['summary_model'], 'gemini-helium');

        await ApiClient.instance.reprocessSession(
          'sess_model_override',
          baseUrlOverride: 'https://omi.example.run.app',
          tokenProvider: ({bool forceRefresh = false}) async => 'tok',
          httpPost: (uri, {headers}) async {
            capturedReprocessUri = uri;
            return http.Response(
              jsonEncode({
                'id': 'sess_model_override',
                'device_id': 'omi_1',
                'title': 'Explicit Override',
                'status': 'processing',
                'started_at': '2026-12-28T10:00:00Z',
                'created_at': '2026-12-28T10:00:00Z',
              }),
              202,
            );
          },
        );
        expect(capturedReprocessUri?.queryParameters['summary_model'], 'gemini-helium');

        // Explicit empty/auto arg overrides persisted setting to omit param
        await ApiClient.instance.reprocessSession(
          'sess_model_override',
          summaryModel: '',
          baseUrlOverride: 'https://omi.example.run.app',
          tokenProvider: ({bool forceRefresh = false}) async => 'tok',
          httpPost: (uri, {headers}) async {
            capturedReprocessUri = uri;
            return http.Response(
              jsonEncode({
                'id': 'sess_model_override',
                'device_id': 'omi_1',
                'title': 'Auto Arg',
                'status': 'processing',
                'started_at': '2026-12-28T10:00:00Z',
                'created_at': '2026-12-28T10:00:00Z',
              }),
              202,
            );
          },
        );
        expect(capturedReprocessUri?.queryParameters.containsKey('summary_model'), isFalse);
      },
    );

    testWidgets(
      'SettingsScreen displays Server Default (Recommended) by default and updates summary subtitle',
      (WidgetTester tester) async {
        SharedPreferences.setMockInitialValues({});
        await SettingsService.instance.init();

        await tester.pumpWidget(
          MaterialApp(
            theme: LustrousTheme.light(),
            home: const SettingsScreen(),
          ),
        );
        await tester.pump();

        final dropdownFinder = find.text('Server Default (Recommended)');
        await tester.scrollUntilVisible(
          dropdownFinder,
          300.0,
          scrollable: find.byType(Scrollable).first,
        );
        expect(dropdownFinder, findsOneWidget);
        expect(
          find.text('Uses server-configured SUMMARY_MODEL after batch diarization completes'),
          findsOneWidget,
        );
      },
    );
  });

  group('5. Parallel Setup Bootstrap & Deduplicated SessionManager.refreshSessions', () {
    test(
      'AuthService.probeBackend and bootstrapFromBackend start /api/health and /api/client-config concurrently before either resolves',
      () async {
        Future<BackendBootstrapResult> runConcurrentBarrier(
          Future<BackendBootstrapResult> Function(
            Future<http.Response> Function(Uri uri) httpGet,
          ) invoke,
        ) async {
          final healthStarted = Completer<void>();
          final configStarted = Completer<void>();

          return invoke((Uri uri) async {
            if (uri.path.endsWith('/api/health')) {
              healthStarted.complete();
              // Barrier: /api/health refuses to resolve until /api/client-config has ALSO started!
              await configStarted.future.timeout(const Duration(seconds: 2));
              return http.Response(
                jsonEncode({'status': 'ok', 'version': '0.6.1'}),
                200,
              );
            }
            if (uri.path.endsWith('/api/client-config')) {
              configStarted.complete();
              // Barrier: /api/client-config refuses to resolve until /api/health has ALSO started!
              await healthStarted.future.timeout(const Duration(seconds: 2));
              return http.Response(
                jsonEncode({'auth_disabled': true}),
                200,
              );
            }
            return http.Response('not found', 404);
          });
        }

        final probeResult = await runConcurrentBarrier(
          (httpGet) => AuthService.instance.probeBackend(
            'https://omi.example.run.app',
            httpGet: httpGet,
          ),
        );
        expect(probeResult.reachable, isTrue);
        expect(probeResult.isReady, isTrue);
        expect(probeResult.authMode, BackendAuthMode.localNoAuth);
        expect(probeResult.backendVersion, '0.6.1');

        final bootstrapResult = await runConcurrentBarrier(
          (httpGet) => AuthService.instance.bootstrapFromBackend(
            'https://omi.example.run.app',
            httpGet: httpGet,
          ),
        );
        expect(bootstrapResult.reachable, isTrue);
        expect(bootstrapResult.isReady, isTrue);
        expect(bootstrapResult.authMode, BackendAuthMode.localNoAuth);
        expect(bootstrapResult.backendVersion, '0.6.1');
      },
    );

    test(
      'concurrent probeBackend / bootstrapFromBackend preserve health-first error semantics when one or both endpoints fail',
      () async {
        // Seed localNoAuth first to confirm offline bootstrap preserves prior authMode
        AuthService.instance.resetForTesting(mode: BackendAuthMode.localNoAuth);

        // /api/health returns 503 while /api/client-config returns 200 -> unreachable, preserves authMode
        final unhealthyBootstrap = await AuthService.instance.bootstrapFromBackend(
          'https://omi.example.run.app',
          httpGet: (uri) async {
            if (uri.path.endsWith('/api/health')) {
              return http.Response('unavailable', 503);
            }
            return http.Response(jsonEncode({'auth_disabled': true}), 200);
          },
        );
        expect(unhealthyBootstrap.reachable, isFalse);
        expect(unhealthyBootstrap.authMode, BackendAuthMode.localNoAuth);
        expect(unhealthyBootstrap.errorMessage, contains('HTTP 503'));
        expect(AuthService.instance.authMode, BackendAuthMode.localNoAuth);

        // /api/health 200 + /api/client-config throws -> reachable: true, configurationError + version
        final configErrProbe = await AuthService.instance.probeBackend(
          'https://omi.example.run.app',
          httpGet: (uri) async {
            if (uri.path.endsWith('/api/health')) {
              return http.Response(jsonEncode({'version': '0.6.2'}), 200);
            }
            throw Exception('timeout on config');
          },
        );
        expect(configErrProbe.reachable, isTrue);
        expect(configErrProbe.authMode, BackendAuthMode.configurationError);
        expect(configErrProbe.backendVersion, '0.6.2');
        expect(configErrProbe.errorMessage, contains('timeout on config'));
      },
    );

    test(
      'SessionManager.refreshSessions coalesces concurrent callers into 1 network fetch and guards against mid-flight clearCachedSessions',
      () async {
        final sm = SessionManager.instance;
        final completer = Completer<ApiResult<List<Session>>>();
        int fetchCalls = 0;

        Future<ApiResult<List<Session>>> mockList() {
          fetchCalls++;
          return completer.future;
        }

        // Fire 3 overlapping refreshSessions() calls simultaneously
        final f1 = sm.refreshSessions(
          isApiConfigured: true,
          listSessionsDetailed: mockList,
        );
        final f2 = sm.refreshSessions(
          isApiConfigured: true,
          listSessionsDetailed: mockList,
        );
        final f3 = sm.refreshSessions(
          isApiConfigured: true,
          listSessionsDetailed: mockList,
        );

        expect(identical(f1, f2), isTrue);
        expect(identical(f2, f3), isTrue);
        expect(fetchCalls, 1);

        final fetchedSession = _makeSession(id: 'sess_dedupe_1', title: 'Deduplicated');
        completer.complete(
          ApiResult<List<Session>>(
            data: [fetchedSession],
            accessStatus: const BackendAccessStatus.authorized(statusCode: 200),
          ),
        );

        final results = await Future.wait([f1, f2, f3]);
        expect(fetchCalls, 1);
        expect(results.every((r) => r.isAuthorized), isTrue);
        expect(sm.cachedSessions.map((s) => s.id), ['sess_dedupe_1']);

        // After completion, a subsequent refresh starts a fresh network request
        int secondCalls = 0;
        final nextStatus = await sm.refreshSessions(
          isApiConfigured: true,
          listSessionsDetailed: () async {
            secondCalls++;
            return ApiResult<List<Session>>(
              data: [fetchedSession],
              accessStatus: const BackendAccessStatus.authorized(statusCode: 200),
            );
          },
        );
        expect(secondCalls, 1);
        expect(nextStatus.isAuthorized, isTrue);

        // Generation guard: clearCachedSessions() mid-flight discards stale response
        final staleCompleter = Completer<ApiResult<List<Session>>>();
        final staleFuture = sm.refreshSessions(
          isApiConfigured: true,
          listSessionsDetailed: () => staleCompleter.future,
        );

        await sm.clearCachedSessions();
        expect(sm.cachedSessions, isEmpty);

        // A fresh post-clear refresh must NOT coalesce onto the invalidated stale future
        int postClearCalls = 0;
        final postClearFuture = sm.refreshSessions(
          isApiConfigured: true,
          listSessionsDetailed: () async {
            postClearCalls++;
            return ApiResult<List<Session>>(
              data: [_makeSession(id: 'sess_account_b', title: 'Account B')],
              accessStatus: const BackendAccessStatus.authorized(statusCode: 200),
            );
          },
        );
        expect(identical(staleFuture, postClearFuture), isFalse);
        await postClearFuture;
        expect(postClearCalls, 1);
        expect(sm.cachedSessions.map((s) => s.id), ['sess_account_b']);

        // Resolving the stale pre-clear refresh must NOT clobber Account B's sessions
        staleCompleter.complete(
          ApiResult<List<Session>>(
            data: [_makeSession(id: 'sess_stale_a', title: 'Stale Account A')],
            accessStatus: const BackendAccessStatus.authorized(statusCode: 200),
          ),
        );
        await staleFuture;
        expect(sm.cachedSessions.map((s) => s.id), ['sess_account_b']);
      },
    );
  });
}

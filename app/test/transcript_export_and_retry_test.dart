import 'dart:async';
import 'dart:convert';
import 'dart:io';

import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:material_ui/material_ui.dart';
import 'package:shared_preferences/shared_preferences.dart';

import 'package:omi_pixel/models/segment.dart';
import 'package:omi_pixel/models/session.dart';
import 'package:omi_pixel/services/app_http_client.dart';
import 'package:omi_pixel/services/auth_service.dart';
import 'package:omi_pixel/services/recording_file_store.dart';
import 'package:omi_pixel/services/session_cache_store.dart';
import 'package:omi_pixel/services/session_manager.dart';
import 'package:omi_pixel/services/settings_service.dart';
import 'package:omi_pixel/services/share_service.dart';
import 'package:omi_pixel/theme/lustrous_theme.dart';
import 'package:omi_pixel/ui/session_detail_screen.dart';
import 'package:omi_pixel/utils/transcript_exporter.dart';

Widget _wrapWithScale({
  required Widget child,
  double textScale = 1.0,
  ThemeData? theme,
}) {
  return MaterialApp(
    theme: theme ?? LustrousTheme.light(),
    builder: (context, appChild) {
      final mq = MediaQuery.of(context);
      return MediaQuery(
        data: mq.copyWith(textScaler: TextScaler.linear(textScale)),
        child: appChild!,
      );
    },
    home: child,
  );
}

void _setViewport(WidgetTester tester, Size size) {
  tester.view.physicalSize = size;
  tester.view.devicePixelRatio = 1.0;
  addTearDown(tester.view.resetPhysicalSize);
  addTearDown(tester.view.resetDevicePixelRatio);
}

Session _makeSession({
  String id = 'sess_export_1',
  String title = 'Architecture Sync',
  String summary = 'Aligned on API v2 rollout and milestones.',
  String audioUrl = '/api/sessions/sess_export_1/audio',
  bool hasAudio = true,
  SessionStatus status = SessionStatus.completed,
  String errorMessage = '',
  String language = 'en',
  String transcriptionMode = 'verbatim',
  String smartTranscript = '',
  bool hasSmartTranscript = false,
  double durationSeconds = 135.0,
  DateTime? startedAt,
  List<Segment>? segments,
}) {
  final start = startedAt ?? DateTime(2026, 12, 28, 10, 30);
  return Session(
    id: id,
    deviceId: 'omi_cv1',
    title: title,
    summary: summary,
    audioUrl: audioUrl,
    hasAudio: hasAudio,
    status: status,
    errorMessage: errorMessage,
    language: language,
    transcriptionMode: transcriptionMode,
    smartTranscript: smartTranscript,
    hasSmartTranscript: hasSmartTranscript,
    durationSeconds: durationSeconds,
    startedAt: start,
    createdAt: start,
    segments: segments ??
        [
          Segment(
            speaker: 'Alice',
            speakerId: 0,
            text: 'Let us finalize the deployment schedule.',
            start: 0.0,
            end: 14.0,
          ),
          Segment(
            speaker: 'Bob',
            speakerId: 1,
            text: 'Sounds good, I will prep the release notes.',
            start: 14.5,
            end: 65.0,
          ),
        ],
  );
}

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();

  group('TranscriptExporter unit tests', () {
    test('formats duration and timestamps cleanly across seconds, minutes, and hours', () {
      expect(TranscriptExporter.formatDuration(0), '0s');
      expect(TranscriptExporter.formatDuration(-5), '0s');
      expect(TranscriptExporter.formatDuration(45), '45s');
      expect(TranscriptExporter.formatDuration(135), '2m 15s');
      expect(TranscriptExporter.formatDuration(3725), '1h 2m 5s');

      expect(TranscriptExporter.formatTimestamp(0), '0:00');
      expect(TranscriptExporter.formatTimestamp(14.9), '0:14');
      expect(TranscriptExporter.formatTimestamp(65.0), '1:05');
      expect(TranscriptExporter.formatTimestamp(3725.0), '1:02:05');
    });

    test('toMarkdown and toPlainText format Verbatim session with custom speakers', () {
      final session = _makeSession(
        title: 'Product Kickoff',
        transcriptionMode: 'verbatim',
        language: 'en-US',
        durationSeconds: 135.0,
        summary: 'Defined MVP scope and timeline.',
      );

      final md = TranscriptExporter.toMarkdown(session);
      expect(md, contains('# Product Kickoff'));
      expect(md, contains('- **Date:** 2026-12-28 10:30'));
      expect(md, contains('- **Duration:** 2m 15s'));
      expect(md, contains('- **Mode:** Verbatim'));
      expect(md, contains('- **Language:** en-US'));
      expect(md, contains('## Summary\n\nDefined MVP scope and timeline.'));
      expect(md, isNot(contains('## Smart Transcript')));
      expect(
        md,
        contains('**Alice** _(0:00 – 0:14)_: Let us finalize the deployment schedule.'),
      );
      expect(
        md,
        contains('**Bob** _(0:14 – 1:05)_: Sounds good, I will prep the release notes.'),
      );

      final plain = TranscriptExporter.toPlainText(session);
      expect(plain, contains('Product Kickoff'));
      expect(plain, contains('Date: 2026-12-28 10:30'));
      expect(plain, contains('Duration: 2m 15s'));
      expect(plain, contains('Mode: Verbatim'));
      expect(plain, contains('Language: en-US'));
      expect(plain, contains('Summary:\nDefined MVP scope and timeline.'));
      expect(plain, isNot(contains('Smart Transcript:')));
      expect(
        plain,
        contains('[0:00 - 0:14] Alice: Let us finalize the deployment schedule.'),
      );
      expect(
        plain,
        contains('[0:14 - 1:05] Bob: Sounds good, I will prep the release notes.'),
      );
      // Ensure no Markdown formatting leaks into plain text
      expect(plain, isNot(contains('**')));
      expect(plain, isNot(contains('## ')));
      expect(plain, isNot(contains('# ')));
      expect(plain, isNot(contains('_(')));
    });

    test('toMarkdown and toPlainText handle Smart sessions with both Smart Transcript and segments', () {
      final session = _makeSession(
        title: 'Smart Review',
        transcriptionMode: 'smart',
        smartTranscript: 'We agreed to ship the release candidate on Friday.',
        hasSmartTranscript: true,
        summary: 'Ship RC on Friday.',
        durationSeconds: 3725.0,
        segments: [
          Segment(
            speaker: 'Dr. Rivera',
            speakerId: 0,
            text: 'Let us ship on Friday.',
            start: 3660.0,
            end: 3725.0,
          ),
        ],
      );

      final md = TranscriptExporter.toMarkdown(session);
      expect(md, contains('- **Mode:** Smart'));
      expect(md, contains('- **Duration:** 1h 2m 5s'));
      expect(md, contains('## Summary\n\nShip RC on Friday.'));
      expect(
        md,
        contains('## Smart Transcript\n\nWe agreed to ship the release candidate on Friday.'),
      );
      expect(
        md,
        contains('**Dr. Rivera** _(1:01:00 – 1:02:05)_: Let us ship on Friday.'),
      );

      final plain = TranscriptExporter.toPlainText(session);
      expect(plain, contains('Mode: Smart'));
      expect(plain, contains('Duration: 1h 2m 5s'));
      expect(
        plain,
        contains('Smart Transcript:\nWe agreed to ship the release candidate on Friday.'),
      );
      expect(
        plain,
        contains('[1:01:00 - 1:02:05] Dr. Rivera: Let us ship on Friday.'),
      );
    });

    test('omits missing Summary and Transcript sections and handles blank speaker/title', () {
      final session = _makeSession(
        title: '   ',
        summary: '   ',
        transcriptionMode: 'smart',
        smartTranscript: 'Only smart prose here.',
        hasSmartTranscript: true,
        durationSeconds: 0.0,
        segments: const [],
      );

      final md = TranscriptExporter.toMarkdown(session);
      expect(md, contains('# Untitled Conversation'));
      expect(md, contains('- **Duration:** 0s'));
      expect(md, isNot(contains('## Summary')));
      expect(md, contains('## Smart Transcript\n\nOnly smart prose here.'));
      expect(md, isNot(contains('## Transcript')));

      final plain = TranscriptExporter.toPlainText(session);
      expect(plain, startsWith('Untitled Conversation\n'));
      expect(plain, isNot(contains('Summary:')));
      expect(plain, contains('Smart Transcript:\nOnly smart prose here.'));
      expect(plain, isNot(contains('\nTranscript:')));

      final blankSpeakerSession = _makeSession(
        summary: '',
        segments: [
          Segment(
            speaker: '   ',
            speakerId: 2,
            text: 'Fallback speaker test.',
            start: 1.0,
            end: 4.0,
          ),
        ],
      );
      expect(
        TranscriptExporter.toMarkdown(blankSpeakerSession),
        contains('**Speaker 3** _(0:01 – 0:04)_: Fallback speaker test.'),
      );
      expect(
        TranscriptExporter.toPlainText(blankSpeakerSession),
        contains('[0:01 - 0:04] Speaker 3: Fallback speaker test.'),
      );
    });

    test('hasExportableContent returns false only when summary, smart transcript, and segments are all empty', () {
      final empty = _makeSession(
        summary: '  ',
        smartTranscript: '',
        segments: const [],
      );
      expect(TranscriptExporter.hasExportableContent(empty), isFalse);
      expect(
        TranscriptExporter.hasExportableContent(empty.copyWith(summary: 'Hi')),
        isTrue,
      );
      expect(
        TranscriptExporter.hasExportableContent(
          empty.copyWith(smartTranscript: 'Cleaned'),
        ),
        isTrue,
      );
      expect(
        TranscriptExporter.hasExportableContent(
          empty.copyWith(
            segments: [
              Segment(speaker: 'S1', speakerId: 0, text: 'Hello', start: 0, end: 1),
            ],
          ),
        ),
        isTrue,
      );
    });
  });

  group('ShareService unit tests', () {
    tearDown(() {
      ShareService.instance.resetForTesting();
      TestDefaultBinaryMessengerBinding.instance.defaultBinaryMessenger
          .setMockMethodCallHandler(
        const MethodChannel(ShareService.channelName),
        null,
      );
      TestDefaultBinaryMessengerBinding.instance.defaultBinaryMessenger
          .setMockMethodCallHandler(SystemChannels.platform, null);
    });

    test('invokes com.omi.pixel/share MethodChannel with text and subject', () async {
      MethodCall? capturedCall;
      TestDefaultBinaryMessengerBinding.instance.defaultBinaryMessenger
          .setMockMethodCallHandler(
        const MethodChannel(ShareService.channelName),
        (call) async {
          capturedCall = call;
          return true;
        },
      );

      final outcome = await ShareService.instance.shareText(
        text: '# Title\nBody',
        subject: 'Title',
      );

      expect(outcome, ShareOutcome.shared);
      expect(capturedCall?.method, 'shareText');
      expect(capturedCall?.arguments, {
        'text': '# Title\nBody',
        'subject': 'Title',
      });
    });

    test('falls back to Clipboard.setData when platform channel throws MissingPluginException', () async {
      String? copiedText;
      TestDefaultBinaryMessengerBinding.instance.defaultBinaryMessenger
          .setMockMethodCallHandler(
        const MethodChannel(ShareService.channelName),
        null,
      );
      TestDefaultBinaryMessengerBinding.instance.defaultBinaryMessenger
          .setMockMethodCallHandler(SystemChannels.platform, (call) async {
        if (call.method == 'Clipboard.setData') {
          copiedText = (call.arguments as Map<dynamic, dynamic>)['text'] as String?;
        }
        return null;
      });

      final outcome = await ShareService.instance.shareText(
        text: 'Fallback markdown content',
        subject: 'Fallback',
      );

      expect(outcome, ShareOutcome.copiedToClipboard);
      expect(copiedText, 'Fallback markdown content');
    });
  });

  group('Session error_message serialization & cache round-trip', () {
    test('round-trips error_message in fromJson, toJson, toIndexJson, copyWith, and metadataEquals', () {
      final raw = {
        'id': 'sess_err_1',
        'device_id': 'omi_cv1',
        'title': 'Failed Session',
        'summary': '',
        'audio_url': '/api/sessions/sess_err_1/audio',
        'has_audio': true,
        'status': 'failed',
        'error_message': 'Vertex AI diarization quota exceeded (429).',
        'language': 'en',
        'transcription_mode': 'verbatim',
        'duration_seconds': 42.0,
        'started_at': '2026-12-28T10:00:00.000Z',
        'created_at': '2026-12-28T10:00:00.000Z',
        'segments': const <dynamic>[],
      };

      final parsed = Session.fromJson(raw);
      expect(parsed.status, SessionStatus.failed);
      expect(parsed.errorMessage, 'Vertex AI diarization quota exceeded (429).');

      final indexJson = parsed.toIndexJson();
      expect(indexJson['error_message'], 'Vertex AI diarization quota exceeded (429).');

      final fullJson = parsed.toJson();
      expect(fullJson['error_message'], 'Vertex AI diarization quota exceeded (429).');

      final reParsedIndex = Session.fromJson(indexJson);
      expect(reParsedIndex.errorMessage, parsed.errorMessage);
      expect(reParsedIndex.metadataEquals(parsed), isTrue);

      final cleared = parsed.copyWith(
        status: SessionStatus.processing,
        errorMessage: '',
      );
      expect(cleared.errorMessage, isEmpty);
      expect(cleared.toIndexJson().containsKey('error_message'), isFalse);
      expect(cleared.toJson().containsKey('error_message'), isFalse);
      expect(cleared.metadataEquals(parsed), isFalse);
    });

    test('persists error_message across SessionCacheStore and clears on processing/completed transition', () async {
      SharedPreferences.setMockInitialValues({});
      await SettingsService.instance.init();
      final tempDir = await Directory.systemTemp.createTemp('omi_err_cache_test_');
      final cacheStore = SessionCacheStore(baseDirProvider: () async => tempDir);
      SessionManager.instance.setCacheStoreForTesting(cacheStore);
      addTearDown(() async {
        await SessionManager.instance.flushCacheWritesForTesting();
        SessionManager.instance.setCacheStoreForTesting(SessionCacheStore());
        if (await tempDir.exists()) {
          await tempDir.delete(recursive: true);
        }
      });

      await SessionManager.instance.clearCachedSessions();

      final failed = _makeSession(
        id: 'sess_cache_err',
        status: SessionStatus.failed,
        errorMessage: 'Upstream diarization timed out after 180s.',
        segments: const [],
      );
      SessionManager.instance.updateCachedSession(failed);
      await SessionManager.instance.flushCacheWritesForTesting();

      final index = await cacheStore.loadIndex();
      expect(index.single.errorMessage, 'Upstream diarization timed out after 180s.');

      final detail = await cacheStore.loadDetail('sess_cache_err');
      expect(detail?.errorMessage, 'Upstream diarization timed out after 180s.');

      // Transitioning back to processing automatically clears stale errorMessage
      SessionManager.instance.updateCachedSession(
        failed.copyWith(status: SessionStatus.processing),
      );
      await SessionManager.instance.flushCacheWritesForTesting();

      final refreshedIndex = await cacheStore.loadIndex();
      expect(refreshedIndex.single.status, SessionStatus.processing);
      expect(refreshedIndex.single.errorMessage, isEmpty);
    });
  });

  group('SessionDetailScreen Export / Share UI & Accessibility', () {
    String? clipboardText;

    setUp(() async {
      clipboardText = null;
      SharedPreferences.setMockInitialValues({});
      await SettingsService.instance.init();
      AuthService.instance.resetForTesting();
      ShareService.instance.resetForTesting();
      TestDefaultBinaryMessengerBinding.instance.defaultBinaryMessenger
          .setMockMethodCallHandler(SystemChannels.platform, (call) async {
        if (call.method == 'Clipboard.setData') {
          clipboardText =
              (call.arguments as Map<dynamic, dynamic>)['text'] as String?;
        }
        return null;
      });
    });

    tearDown(() {
      ShareService.instance.resetForTesting();
      TestDefaultBinaryMessengerBinding.instance.defaultBinaryMessenger
          .setMockMethodCallHandler(SystemChannels.platform, null);
    });

    testWidgets('hides Export/Share AppBar button when session has no exportable content', (tester) async {
      final emptySession = _makeSession(
        summary: '',
        smartTranscript: '',
        segments: const [],
      );

      await tester.pumpWidget(
        _wrapWithScale(
          child: SessionDetailScreen(session: emptySession),
        ),
      );
      await tester.pump();

      expect(find.byKey(const Key('export_share_button')), findsNothing);
      expect(find.byTooltip('Export or share transcript'), findsNothing);
    });

    testWidgets('opens Export/Share sheet and handles Copy Markdown, Copy Plain Text, and Share as Markdown', (tester) async {
      final session = _makeSession(
        title: 'Quarterly Planning',
        summary: 'Finalized Q1 OKRs.',
        transcriptionMode: 'smart',
        smartTranscript: 'Team agreed on three core objectives for Q1.',
        hasSmartTranscript: true,
      );

      String? sharedText;
      String? sharedSubject;

      await tester.pumpWidget(
        _wrapWithScale(
          child: SessionDetailScreen(
            session: session,
            shareHandler: ({required String text, String? subject}) async {
              sharedText = text;
              sharedSubject = subject;
              return ShareOutcome.shared;
            },
          ),
        ),
      );
      await tester.pump();

      final exportBtn = find.byKey(const Key('export_share_button'));
      expect(exportBtn, findsOneWidget);
      expect(find.byTooltip('Export or share transcript'), findsOneWidget);
      final exportBtnSize = tester.getSize(exportBtn);
      expect(exportBtnSize.width, greaterThanOrEqualTo(48));
      expect(exportBtnSize.height, greaterThanOrEqualTo(48));

      // 1. Copy Markdown
      await tester.tap(exportBtn);
      await tester.pumpAndSettle();
      expect(find.text('Export or Share'), findsOneWidget);
      expect(find.text('Share as Markdown'), findsOneWidget);
      expect(find.text('Copy Markdown'), findsOneWidget);
      expect(find.text('Copy Plain Text'), findsOneWidget);

      await tester.tap(find.byKey(const Key('export_copy_markdown_action')));
      await tester.pumpAndSettle();
      expect(clipboardText, TranscriptExporter.toMarkdown(session));
      expect(find.text('Markdown transcript copied to clipboard'), findsOneWidget);

      // 2. Copy Plain Text
      await tester.tap(exportBtn);
      await tester.pumpAndSettle();
      await tester.tap(find.byKey(const Key('export_copy_plain_text_action')));
      await tester.pumpAndSettle();
      expect(clipboardText, TranscriptExporter.toPlainText(session));
      expect(find.text('Plain-text transcript copied to clipboard'), findsOneWidget);

      // 3. Share as Markdown
      await tester.tap(exportBtn);
      await tester.pumpAndSettle();
      await tester.tap(find.byKey(const Key('export_share_markdown_action')));
      await tester.pumpAndSettle();
      expect(sharedSubject, 'Quarterly Planning');
      expect(sharedText, TranscriptExporter.toMarkdown(session));
    });

    testWidgets('Export/Share sheet scales cleanly at 2.0x text scale with >= 48dp targets and TalkBack semantics', (tester) async {
      _setViewport(tester, const Size(360, 640));
      final semantics = tester.ensureSemantics();
      try {
        final session = _makeSession(title: 'Accessibility Scaling Review');
        await tester.pumpWidget(
          _wrapWithScale(
            textScale: 2.0,
            child: SessionDetailScreen(session: session),
          ),
        );
        await tester.pump();
        expect(tester.takeException(), isNull);

        await tester.tap(find.byKey(const Key('export_share_button')));
        await tester.pumpAndSettle();
        expect(tester.takeException(), isNull);

        for (final key in const [
          Key('export_share_markdown_action'),
          Key('export_copy_markdown_action'),
          Key('export_copy_plain_text_action'),
        ]) {
          final finder = find.byKey(key);
          expect(finder, findsOneWidget);
          final size = tester.getSize(finder);
          expect(size.height, greaterThanOrEqualTo(48));
        }
      } finally {
        semantics.dispose();
      }
    });
  });

  group('SessionDetailScreen Failed Diarization Banner & Retry', () {
    setUp(() async {
      SharedPreferences.setMockInitialValues({
        'cloud_run_url': 'https://omi.example.run.app',
      });
      await SettingsService.instance.init();
      AuthService.instance.resetForTesting();
      AppHttpClient.resetForTesting();
    });

    tearDown(() async {
      AppHttpClient.resetForTesting();
    });

    testWidgets('renders sanitized error_message with liveRegion semantics when status is failed', (tester) async {
      final semantics = tester.ensureSemantics();
      try {
        final failedSession = _makeSession(
          id: 'sess_failed_msg',
          status: SessionStatus.failed,
          hasAudio: true,
          errorMessage: 'Diarization model rejected audio: unsupported sample rate.',
          summary: '',
          segments: const [],
        );

        await tester.pumpWidget(
          _wrapWithScale(
            child: SessionDetailScreen(
              session: failedSession,
              audioLoader: (_, {headers}) async {},
              sessionDetailFetcher: (_) async => null,
            ),
          ),
        );
        await tester.pump();

        expect(find.byKey(const Key('failed_diarization_banner')), findsOneWidget);
        expect(find.text('Diarization failed'), findsOneWidget);
        expect(
          find.text('Diarization model rejected audio: unsupported sample rate.'),
          findsOneWidget,
        );

        final retryBtn = find.byKey(const Key('retry_diarization_button'));
        expect(retryBtn, findsOneWidget);
        expect(find.text('Retry Diarization'), findsOneWidget);
        expect(tester.getSize(retryBtn).height, greaterThanOrEqualTo(48));

        // Verify liveRegion semantics are present inside the failed banner
        final liveRegionFinder = find.descendant(
          of: find.byKey(const Key('failed_diarization_banner')),
          matching: find.byWidgetPredicate(
            (w) => w is Semantics && w.properties.liveRegion == true,
          ),
        );
        expect(liveRegionFinder, findsAtLeastNWidgets(1));
      } finally {
        semantics.dispose();
      }
    });

    testWidgets('renders fallback message when failed session has empty error_message', (tester) async {
      final failedSession = _makeSession(
        id: 'sess_failed_empty',
        status: SessionStatus.failed,
        hasAudio: true,
        errorMessage: '   ',
        summary: '',
        segments: const [],
      );

      await tester.pumpWidget(
        _wrapWithScale(
          child: SessionDetailScreen(
            session: failedSession,
            audioLoader: (_, {headers}) async {},
            sessionDetailFetcher: (_) async => null,
          ),
        ),
      );
      await tester.pump();

      expect(find.text('Diarization failed'), findsOneWidget);
      expect(
        find.text('Server-side audio processing failed. Check your connection or retry.'),
        findsOneWidget,
      );
    });

    testWidgets('Retry Diarization calls /api/sessions/{id}/reprocess, disables while in flight, and transitions to processing on 202', (tester) async {
      final completer = Completer<http.Response>();
      Uri? capturedUri;
      String? capturedMethod;

      AppHttpClient.setClientForTesting(
        MockClient((request) async {
          capturedUri = request.url;
          capturedMethod = request.method;
          return completer.future;
        }),
      );

      final failedSession = _makeSession(
        id: 'sess_retry_202',
        title: 'Client Briefing',
        status: SessionStatus.failed,
        hasAudio: true,
        errorMessage: 'Temporary Vertex AI timeout.',
        summary: '',
        segments: const [],
      );

      int pollCount = 0;
      await tester.pumpWidget(
        _wrapWithScale(
          child: SessionDetailScreen(
            session: failedSession,
            audioLoader: (_, {headers}) async {},
            sessionDetailFetcher: (id) async {
              pollCount++;
              if (pollCount == 1) return null; // initial mount fetch
              return failedSession.copyWith(
                status: SessionStatus.completed,
                errorMessage: '',
                summary: 'Diarization succeeded on retry.',
              );
            },
          ),
        ),
      );
      await tester.pump();

      final retryFinder = find.byKey(const Key('retry_diarization_button'));
      await tester.tap(retryFinder);
      await tester.pump();

      // In-flight busy state: button disabled and label changes to Retrying...
      expect(capturedMethod, 'POST');
      expect(capturedUri?.path, '/api/sessions/sess_retry_202/reprocess');
      expect(find.text('Retrying...'), findsOneWidget);
      final inFlightButton = tester.widget<FilledButton>(retryFinder);
      expect(inFlightButton.onPressed, isNull);

      // Complete HTTP 202 response
      completer.complete(
        http.Response(
          jsonEncode({
            'id': 'sess_retry_202',
            'device_id': 'omi_cv1',
            'title': 'Client Briefing',
            'has_audio': true,
            'status': 'processing',
            'started_at': '2026-12-28T10:30:00.000Z',
            'created_at': '2026-12-28T10:30:00.000Z',
          }),
          202,
        ),
      );
      await tester.pump();
      await tester.pump(const Duration(milliseconds: 100));

      // Transitions out of failed banner into processing banner
      expect(find.byKey(const Key('failed_diarization_banner')), findsNothing);
      expect(find.text('Diarizing in Background…'), findsOneWidget);
      expect(find.text('Diarization retry started.'), findsOneWidget);

      // Cached session updated with cleared errorMessage
      final cached = SessionManager.instance.cachedSessions
          .where((s) => s.id == 'sess_retry_202')
          .firstOrNull;
      expect(cached?.status, SessionStatus.processing);
      expect(cached?.errorMessage, isEmpty);

      // Polling timer fires after 4s and transitions to completed
      await tester.pump(const Duration(seconds: 4));
      await tester.pump();
      expect(find.text('Diarization succeeded on retry.'), findsOneWidget);
      expect(find.text('Diarizing in Background…'), findsNothing);
    });

    testWidgets('Retry Diarization handles HTTP 429 and 500 errors gracefully without leaving failed state', (tester) async {
      int attempt = 0;
      AppHttpClient.setClientForTesting(
        MockClient((request) async {
          attempt++;
          if (attempt == 1) {
            return http.Response(
              jsonEncode({'error': 'Please wait 30 seconds before retrying.'}),
              429,
            );
          }
          return http.Response(
            jsonEncode({'error': 'Internal worker error'}),
            500,
          );
        }),
      );

      final failedSession = _makeSession(
        id: 'sess_retry_err',
        status: SessionStatus.failed,
        hasAudio: true,
        errorMessage: 'Initial diarization error.',
        summary: '',
        segments: const [],
      );

      await tester.pumpWidget(
        _wrapWithScale(
          child: SessionDetailScreen(
            session: failedSession,
            audioLoader: (_, {headers}) async {},
            sessionDetailFetcher: (_) async => null,
          ),
        ),
      );
      await tester.pump();

      // First attempt -> HTTP 429
      await tester.tap(find.byKey(const Key('retry_diarization_button')));
      await tester.pumpAndSettle();
      expect(find.byKey(const Key('failed_diarization_banner')), findsOneWidget);
      expect(
        find.textContaining('HTTP 429'),
        findsOneWidget,
      );
      expect(find.text('Retry Diarization'), findsOneWidget);

      // Second attempt -> HTTP 500
      await tester.tap(find.byKey(const Key('retry_diarization_button')));
      await tester.pumpAndSettle();
      expect(find.byKey(const Key('failed_diarization_banner')), findsOneWidget);
      expect(
        find.textContaining('HTTP 500'),
        findsOneWidget,
      );
    });

    testWidgets('omits Retry Diarization when hasAudio is false and surfaces Retry Upload when pending WAV exists', (tester) async {
      final noAudioSession = _makeSession(
        id: 'sess_no_audio_fail',
        status: SessionStatus.failed,
        hasAudio: false,
        audioUrl: '',
        errorMessage: 'No audio was received from the Omi device.',
        summary: '',
        segments: const [],
      );

      await tester.pumpWidget(
        _wrapWithScale(
          child: SessionDetailScreen(
            session: noAudioSession,
            sessionDetailFetcher: (_) async => null,
          ),
        ),
      );
      await tester.pump();

      expect(find.byKey(const Key('failed_diarization_banner')), findsOneWidget);
      expect(find.byKey(const Key('retry_diarization_button')), findsNothing);
      expect(
        find.textContaining('No server audio recording is stored'),
        findsOneWidget,
      );
      expect(find.byKey(const Key('failed_retry_upload_button')), findsNothing);

      // Now enqueue a real local pending WAV via RecordingFileStore inside tester.runAsync
      Directory? tempDir;
      await tester.runAsync(() async {
        tempDir = await Directory.systemTemp.createTemp('omi_pending_fail_');
        final fileStore = RecordingFileStore(baseDirProvider: () async => tempDir!);
        SessionManager.instance.setFileStoreForTesting(fileStore);
        final wavFile = File('${tempDir!.path}/sess_local_wav.wav');
        await wavFile.writeAsBytes(List<int>.filled(100, 1));
        await SessionManager.instance.finalizeStoppedSession(
          session: _makeSession(
            id: 'sess_local_wav',
            status: SessionStatus.recording,
            hasAudio: false,
            audioUrl: '',
            summary: '',
            segments: const [],
          ),
          wavFile: wavFile,
          liveTranscript: '',
          finishTime: DateTime(2026, 12, 28, 11, 0),
          durationSec: 12.0,
          apiConfigured: false,
        );
        await SessionManager.instance.flushCacheWritesForTesting();
      });
      addTearDown(() async {
        SessionManager.instance.setFileStoreForTesting(RecordingFileStore());
        if (tempDir != null && await tempDir!.exists()) {
          await tempDir!.delete(recursive: true);
        }
      });

      final failedWithPending = _makeSession(
        id: 'sess_local_wav',
        status: SessionStatus.failed,
        hasAudio: false,
        audioUrl: '',
        errorMessage: 'Previous upload interrupted.',
        summary: '',
        segments: const [],
      );

      await tester.pumpWidget(
        _wrapWithScale(
          child: SessionDetailScreen(
            key: const ValueKey('sess_local_wav'),
            session: failedWithPending,
            sessionDetailFetcher: (_) async => null,
          ),
        ),
      );
      await tester.pump();

      expect(find.byKey(const Key('failed_diarization_banner')), findsOneWidget);
      expect(find.byKey(const Key('retry_diarization_button')), findsNothing);
      expect(find.byKey(const Key('failed_retry_upload_button')), findsOneWidget);
      expect(find.text('Retry Upload'), findsOneWidget);
    });
  });
}

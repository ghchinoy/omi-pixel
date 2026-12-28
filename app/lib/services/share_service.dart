import 'package:flutter/foundation.dart';
import 'package:flutter/services.dart';

/// Result of attempting to share plain text via the native share sheet.
enum ShareOutcome {
  /// Handed off to the native OS share chooser (`Intent.ACTION_SEND`).
  shared,

  /// Platform share channel was unavailable (`MissingPluginException`), so the
  /// text was copied to the system clipboard instead.
  copiedToClipboard,
}

typedef ShareTextCallback = Future<ShareOutcome> Function({
  required String text,
  String? subject,
});

/// Lightweight zero-dependency wrapper over the Android `Intent.ACTION_SEND`
/// platform channel (`com.omi.pixel/share`), with graceful clipboard fallback
/// when the native plugin is unavailable.
class ShareService {
  static const String channelName = 'com.omi.pixel/share';
  static const MethodChannel _channel = MethodChannel(channelName);

  static final ShareService instance = ShareService._();
  ShareService._();

  ShareTextCallback? _shareOverrideForTesting;

  @visibleForTesting
  void setShareHandlerForTesting(ShareTextCallback? handler) {
    _shareOverrideForTesting = handler;
  }

  @visibleForTesting
  void resetForTesting() {
    _shareOverrideForTesting = null;
  }

  /// Opens the native Android share sheet for [text] with an optional [subject].
  ///
  /// Falls back to copying [text] to the system clipboard if the platform
  /// channel throws [MissingPluginException] (e.g. non-Android or unit tests).
  Future<ShareOutcome> shareText({
    required String text,
    String? subject,
  }) async {
    final override = _shareOverrideForTesting;
    if (override != null) {
      return override(text: text, subject: subject);
    }

    final cleanSubject = subject?.trim();
    try {
      await _channel.invokeMethod<bool>('shareText', <String, dynamic>{
        'text': text,
        if (cleanSubject != null && cleanSubject.isNotEmpty)
          'subject': cleanSubject,
      });
      return ShareOutcome.shared;
    } on MissingPluginException {
      await Clipboard.setData(ClipboardData(text: text));
      return ShareOutcome.copiedToClipboard;
    }
  }
}

import 'package:material_ui/material_ui.dart';
import 'package:shared_preferences/shared_preferences.dart';

import 'backend_url_validator.dart';

class SettingsService {
  static final SettingsService instance = SettingsService._();
  SettingsService._();

  static const String _keyCloudRunUrl = 'cloud_run_url';
  static const String _keyLiveModel = 'live_model';
  static const String _keyBatchModel = 'batch_model';
  static const String _keySummaryModel = 'summary_model';
  static const String _keyLanguage = 'preferred_language';
  static const String _keyGenerateSummary = 'generate_summary';
  static const String _keyLiveTranscriptionMode = 'live_transcription_mode';
  static const String _keyThemeMode = 'theme_mode';
  static const String _keyHardwareButtonEnabled = 'hardware_button_enabled';
  static const String _keyOnboardingSkipped = 'onboarding_skipped';

  static const String serverDefaultSummaryModel = 'auto';
  static const String defaultSummaryModel = serverDefaultSummaryModel;
  static const List<String> supportedSummaryModels = [
    serverDefaultSummaryModel,
    'gemini-helium',
    'gemini-4-hydrogen',
    'gemini-3.8-flash',
  ];

  static bool isServerDefaultModelValue(String? value) {
    final clean = value?.trim() ?? '';
    return clean.isEmpty || clean == serverDefaultSummaryModel;
  }

  final ValueNotifier<ThemeMode> themeModeNotifier = ValueNotifier<ThemeMode>(ThemeMode.system);
  final ValueNotifier<String> liveModeNotifier = ValueNotifier<String>('verbatim');
  final ValueNotifier<String> cloudRunUrlNotifier = ValueNotifier<String>('');

  SharedPreferences? _prefs;

  Future<void> init() async {
    _prefs = await SharedPreferences.getInstance();
    themeModeNotifier.value = _parseThemeMode(themeModePreference);
    liveModeNotifier.value = liveTranscriptionMode;
    cloudRunUrlNotifier.value = cloudRunUrl;
  }

  static ThemeMode _parseThemeMode(String pref) {
    switch (pref) {
      case 'light':
        return ThemeMode.light;
      case 'dark':
        return ThemeMode.dark;
      default:
        return ThemeMode.system;
    }
  }

  String get themeModePreference => _prefs?.getString(_keyThemeMode) ?? 'system';
  set themeModePreference(String value) {
    final normalized = (value == 'light' || value == 'dark') ? value : 'system';
    _prefs?.setString(_keyThemeMode, normalized);
    themeModeNotifier.value = _parseThemeMode(normalized);
  }

  /// Returns `true` if `SharedPreferences` contains a non-empty legacy or
  /// disallowed backend URL (such as a remote `http://` endpoint) that was
  /// rejected by [BackendUrlValidator].
  bool get hasInvalidStoredCloudRunUrl {
    final stored = _prefs?.getString(_keyCloudRunUrl)?.trim() ?? '';
    if (stored.isEmpty) return false;
    return !BackendUrlValidator.validate(stored).isValid;
  }

  String get cloudRunUrl {
    final stored = _prefs?.getString(_keyCloudRunUrl) ?? '';
    if (stored.trim().isEmpty) return '';
    return BackendUrlValidator.normalizeIfValid(stored) ?? '';
  }

  set cloudRunUrl(String value) {
    final trimmed = value.trim();
    if (trimmed.isEmpty) {
      _prefs?.setString(_keyCloudRunUrl, '');
      cloudRunUrlNotifier.value = '';
      return;
    }
    final validation = BackendUrlValidator.validate(trimmed);
    if (!validation.isValid || validation.normalizedUrl == null) {
      debugPrint(
        '[SettingsService] Rejected disallowed backend URL: ${validation.errorMessage}',
      );
      return;
    }
    final normalized = validation.normalizedUrl!;
    _prefs?.setString(_keyCloudRunUrl, normalized);
    cloudRunUrlNotifier.value = normalized;
  }

  bool get onboardingSkipped => _prefs?.getBool(_keyOnboardingSkipped) ?? false;
  set onboardingSkipped(bool value) => _prefs?.setBool(_keyOnboardingSkipped, value);

  bool get shouldShowSetupWizard => cloudRunUrl.isEmpty && !onboardingSkipped;

  String get liveModel => _prefs?.getString(_keyLiveModel) ?? 'gemini-transcribe-live-1';
  set liveModel(String value) => _prefs?.setString(_keyLiveModel, value.trim());

  String get batchModel => _prefs?.getString(_keyBatchModel) ?? 'gemini-transcribe-1';
  set batchModel(String value) => _prefs?.setString(_keyBatchModel, value.trim());

  String get summaryModel {
    final stored = _prefs?.getString(_keySummaryModel);
    if (stored != null && supportedSummaryModels.contains(stored)) {
      return stored;
    }
    return defaultSummaryModel;
  }

  bool get isServerDefaultSummaryModel =>
      isServerDefaultModelValue(summaryModel);

  set summaryModel(String value) {
    final clean = value.trim();
    _prefs?.setString(
      _keySummaryModel,
      supportedSummaryModels.contains(clean) ? clean : defaultSummaryModel,
    );
  }

  String get preferredLanguage => _prefs?.getString(_keyLanguage) ?? 'en';
  set preferredLanguage(String value) => _prefs?.setString(_keyLanguage, value.trim());

  String get liveTranscriptionMode => _prefs?.getString(_keyLiveTranscriptionMode) ?? 'verbatim';
  set liveTranscriptionMode(String value) {
    final normalized = value.trim().toLowerCase() == 'smart' ? 'smart' : 'verbatim';
    _prefs?.setString(_keyLiveTranscriptionMode, normalized);
    liveModeNotifier.value = normalized;
  }

  bool get generateSummary => _prefs?.getBool(_keyGenerateSummary) ?? true;
  set generateSummary(bool value) => _prefs?.setBool(_keyGenerateSummary, value);

  bool get hardwareButtonEnabled => _prefs?.getBool(_keyHardwareButtonEnabled) ?? true;
  set hardwareButtonEnabled(bool value) => _prefs?.setBool(_keyHardwareButtonEnabled, value);
}

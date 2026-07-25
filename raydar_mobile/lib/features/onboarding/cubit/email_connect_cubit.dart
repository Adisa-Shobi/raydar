import 'dart:async';
import 'package:flutter/widgets.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:raydar_mobile/core/analytics/analytics_service.dart';
import 'package:raydar_mobile/core/analytics/analytics_events.dart';
import 'package:raydar_mobile/core/di/service_locator.dart';
import 'package:raydar_mobile/core/network/network.dart';
import 'package:raydar_mobile/core/utils/app_logger.dart';
import 'package:raydar_mobile/core/data/job_repository.dart';
import 'package:raydar_mobile/core/jobs/job_poller.dart';
import 'package:raydar_mobile/features/onboarding/cubit/email_connect_state.dart';
import 'package:raydar_mobile/features/onboarding/data/onboarding_repository.dart';
import 'package:flutter_web_auth_2/flutter_web_auth_2.dart';
import 'package:raydar_mobile/core/events/app_event_bus.dart';
import 'package:raydar_mobile/core/events/app_event.dart';

class EmailConnectCubit extends Cubit<EmailConnectState>
    with WidgetsBindingObserver {
  EmailConnectCubit({
    required OnboardingRepository repository,
    required JobRepository jobRepository,
    required AppEventBus appEventBus,
    required JobPoller jobPoller,
    this.triggerScanOnSuccess = true,
  }) : _repository = repository,
       _jobRepository = jobRepository,
       _appEventBus = appEventBus,
       _jobPoller = jobPoller,
       super(const EmailConnectState()) {
    WidgetsBinding.instance.addObserver(this);

    _jobPoller.statusStream.listen(
      (status) {
        if (isClosed) return;
        if (status.status != 'completed' && status.status != 'failed') {
          emit(
            state.copyWith(
              scanProgress: status.progress,
              scanProcessedMessages: status.metadata['processed'] as int? ?? 0,
            ),
          );
        }

        if (status.status == 'completed' || status.status == 'failed') {
          if (status.status == 'completed') {
            _appEventBus.emit(const DataRefreshRequestedEvent());
          }
          emit(
            state.copyWith(
              status: EmailConnectStatus.initial,
              isScanning: false,
              scanProgress: 0,
              scanProcessedMessages: 0,
            ),
          );
        }
      },
      onError: (e) {
        if (isClosed) return;
        emit(
          state.copyWith(status: EmailConnectStatus.initial, isScanning: false),
        );
      },
    );

    _init();
  }

  final OnboardingRepository _repository;
  final JobRepository _jobRepository;
  final AppEventBus _appEventBus;
  final JobPoller _jobPoller;
  final bool triggerScanOnSuccess;

  @override
  void didChangeAppLifecycleState(AppLifecycleState state) {
    if (state == AppLifecycleState.resumed &&
        this.state.status == EmailConnectStatus.launched) {
      _checkConnectionStatus();
    }
  }

  Future<void> _init() async {
    try {
      final results = await Future.wait([
        _repository.fetchEmailProviders(),
        _repository.checkConnectionStatus(),
      ]);
      if (isClosed) return;

      emit(
        state.copyWith(
          isLoadingProviders: false,
          providers: List.unmodifiable(results[0] as List),
          connectedProviders: List.unmodifiable(results[1] as List),
        ),
      );
    } on ApiException catch (e) {
      if (isClosed) return;
      AppLogger.warning('Could not initialize providers: ${e.message}');
      emit(state.copyWith(isLoadingProviders: false));
    }
  }

  Future<void> connectProvider(String code) async {
    final provider = state.providers.where((p) => p.code == code).firstOrNull;
    final oauthCode = provider?.oauthProvider ?? code;

    emit(
      state.copyWith(
        status: EmailConnectStatus.loading,
        connectingProvider: code,
      ),
    );

    try {
      final url = await _repository.getOAuthUrl(oauthCode);

      try {
        await FlutterWebAuth2.authenticate(
          url: url,
          callbackUrlScheme: "raydar",
        );
      } on Exception catch (e, stackTrace) {
        // The user manually closed the browser, or the deep link was blocked, or the plugin crashed.
        // We log it but proceed to check the backend anyway. If they actually finished the flow
        // before this error occurred, the backend will have the connection saved.
        AppLogger.error('Auth flow interrupted or cancelled', e, stackTrace);
      }

      // Regardless of how the browser closed, check the real source of truth (the backend).
      emit(state.copyWith(status: EmailConnectStatus.launched));
      final previousCount = state.connectedProviders.length;
      await _checkConnectionStatus();
      if (state.connectedProviders.length > previousCount) {
        unawaited(
          sl<AnalyticsService>().track(AnalyticsEvents.emailProviderConnected, {
            AnalyticsParams.provider: oauthCode,
          }),
        );
        await _startScan();
      } else {
        emit(state.copyWith(status: EmailConnectStatus.initial));
      }
    } on ApiException catch (e) {
      emit(
        state.copyWith(
          status: EmailConnectStatus.failure,
          errorMessage: e.message,
        ),
      );
    } catch (e, stackTrace) {
      AppLogger.error('Provider connect failed', e, stackTrace);
      emit(
        state.copyWith(
          status: EmailConnectStatus.failure,
          errorMessage: 'Something went wrong. Please try again.',
        ),
      );
    }
  }

  Future<void> _startScan() async {
    if (!triggerScanOnSuccess) return;
    emit(state.copyWith(status: EmailConnectStatus.scanning, isScanning: true));
    try {
      final jobId = await _jobRepository.startScan(
        lookbackDays: JobRepository.onboardingLookbackDays,
      );
      if (isClosed) return;

      _jobPoller.start(jobId);
    } on ApiException catch (e) {
      if (e.code == 'CONFLICT') {
        // Scan already running, just clear the scanning state so user can proceed
        AppLogger.info('Scan already running, ignoring 409');
        emit(
          state.copyWith(status: EmailConnectStatus.initial, isScanning: false),
        );
      } else {
        AppLogger.warning('Inbox scan failed to start: ${e.message}');
        emit(
          state.copyWith(status: EmailConnectStatus.initial, isScanning: false),
        );
      }
    }
  }

  Future<void>? _activeCheckFuture;

  Future<void> _checkConnectionStatus() async {
    if (isClosed) return;

    if (_activeCheckFuture != null) {
      await _activeCheckFuture;
      return;
    }

    _activeCheckFuture = _doCheckConnectionStatus();
    try {
      await _activeCheckFuture;
    } finally {
      _activeCheckFuture = null;
    }
  }

  Future<void> _doCheckConnectionStatus() async {
    emit(state.copyWith(status: EmailConnectStatus.checking));

    try {
      final connected = await _repository.checkConnectionStatus();
      if (isClosed) return;

      if (!state.isScanning) {
        emit(
          state.copyWith(
            status: EmailConnectStatus.initial,
            connectedProviders: List.unmodifiable(connected),
          ),
        );
      } else {
        emit(state.copyWith(connectedProviders: List.unmodifiable(connected)));
      }
    } on ApiException catch (e) {
      if (isClosed) return;
      emit(
        state.copyWith(
          status: EmailConnectStatus.failure,
          errorMessage: e.message,
        ),
      );
    }
  }

  Future<void> disconnectProvider(String code) async {
    final provider = state.providers.where((p) => p.code == code).firstOrNull;
    final oauthCode = provider?.oauthProvider ?? code;

    emit(state.copyWith(disconnectingProvider: code));

    try {
      await _repository.disconnectProvider(oauthCode);
      if (isClosed) return;

      final updated = state.connectedProviders
          .where((c) => c.provider != oauthCode)
          .toList();
      emit(
        state.copyWith(
          connectedProviders: List.unmodifiable(updated),
          disconnectingProvider: null,
        ),
      );
    } on ApiException catch (e) {
      if (isClosed) return;
      emit(
        state.copyWith(
          status: EmailConnectStatus.failure,
          errorMessage: e.message,
          disconnectingProvider: null,
        ),
      );
    }
  }

  void proceed() {
    if (isClosed) return;
    emit(state.copyWith(status: EmailConnectStatus.done));
  }

  @override
  Future<void> close() {
    WidgetsBinding.instance.removeObserver(this);
    _jobPoller.dispose();
    return super.close();
  }
}

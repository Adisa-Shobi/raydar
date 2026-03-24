import 'package:flutter/widgets.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:raydar_mobile/core/network/network.dart';
import 'package:raydar_mobile/core/utils/app_logger.dart';
import 'package:raydar_mobile/features/auth/cubit/auth_cubit.dart';
import 'package:raydar_mobile/features/onboarding/cubit/email_connect_state.dart';
import 'package:raydar_mobile/features/onboarding/data/onboarding_repository.dart';
import 'package:url_launcher/url_launcher.dart';

class EmailConnectCubit extends Cubit<EmailConnectState>
    with WidgetsBindingObserver {
  EmailConnectCubit({
    required OnboardingRepository repository,
    required AuthCubit authCubit,
  }) : _repository = repository,
       _authCubit = authCubit,
       super(const EmailConnectState()) {
    WidgetsBinding.instance.addObserver(this);
    _init();
  }

  final OnboardingRepository _repository;
  final AuthCubit _authCubit;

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

      final providers = results[0] as List;
      final connected = results[1] as List<String>;
      emit(
        state.copyWith(
          isLoadingProviders: false,
          providers: List.unmodifiable(providers),
          connectedProviders: connected.toSet(),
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
      final uri = Uri.parse(url);
      final launched = await launchUrl(uri, mode: LaunchMode.platformDefault);

      if (!launched) {
        emit(
          state.copyWith(
            status: EmailConnectStatus.failure,
            errorMessage: 'Could not open browser. Please try again.',
          ),
        );
        return;
      }

      emit(state.copyWith(status: EmailConnectStatus.launched));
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

  Future<void> _checkConnectionStatus() async {
    if (isClosed) return;
    emit(state.copyWith(status: EmailConnectStatus.checking));

    try {
      final connected = await _repository.checkConnectionStatus();
      if (isClosed) return;

      final connectedSet = connected.toSet();
      final newlyConnected = connectedSet
          .difference(state.connectedProviders)
          .isNotEmpty;

      if (newlyConnected) {
        emit(
          state.copyWith(
            status: EmailConnectStatus.initial,
            connectedProviders: connectedSet,
          ),
        );
      } else {
        emit(
          state.copyWith(
            status: EmailConnectStatus.initial,
            errorMessage: 'Connection was not completed. Please try again.',
          ),
        );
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

  Future<void> proceed() async {
    await _completeOnboarding();
    if (isClosed) return;
    emit(state.copyWith(status: EmailConnectStatus.done));
  }

  Future<void> _completeOnboarding() async {
    try {
      await _repository.completeOnboarding();
    } on ApiException catch (e) {
      AppLogger.warning('Could not notify backend of onboarding: ${e.message}');
    }
    try {
      await _authCubit.markOnboardingComplete();
    } catch (e, stackTrace) {
      AppLogger.error(
        'Could not persist onboarding state locally',
        e,
        stackTrace,
      );
    }
  }

  @override
  Future<void> close() {
    WidgetsBinding.instance.removeObserver(this);
    return super.close();
  }
}

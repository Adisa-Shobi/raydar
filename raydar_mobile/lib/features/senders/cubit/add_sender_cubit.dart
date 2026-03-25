import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:raydar_mobile/core/network/network.dart';
import 'package:raydar_mobile/features/senders/cubit/add_sender_state.dart';
import 'package:raydar_mobile/features/senders/data/sender_repository.dart';

class AddSenderCubit extends Cubit<AddSenderState> {
  AddSenderCubit({required SenderRepository repository})
    : _repository = repository,
      super(const AddSenderState());

  final SenderRepository _repository;

  void updateProviderName(String value) {
    emit(state.copyWith(providerName: value));
  }

  void updateEmailPattern(String value) {
    emit(state.copyWith(emailPattern: value));
  }

  Future<void> submit() async {
    if (!state.isFormValid) return;

    emit(state.copyWith(status: AddSenderStatus.submitting));

    try {
      await _repository.createSender(
        providerName: state.providerName.trim(),
        emailProvider: SenderRepository.defaultEmailProvider,
        emailPattern: state.emailPattern.trim(),
      );
      if (isClosed) return;
      emit(state.copyWith(status: AddSenderStatus.success));
    } on ApiException catch (e) {
      if (isClosed) return;
      emit(
        state.copyWith(
          status: AddSenderStatus.failure,
          errorMessage: e.message,
        ),
      );
    }
  }
}

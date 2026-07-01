import 'package:raydar_mobile/core/models/models.dart';

abstract class AppEvent {
  const AppEvent();
}

class TransactionUpdatedEvent extends AppEvent {
  const TransactionUpdatedEvent(this.transaction);
  final Transaction transaction;
}

class DataRefreshRequestedEvent extends AppEvent {
  const DataRefreshRequestedEvent();
}

class TemplateSubmissionUpdatedEvent extends AppEvent {
  const TemplateSubmissionUpdatedEvent();
}

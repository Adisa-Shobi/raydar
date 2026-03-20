import 'package:flutter/foundation.dart';

enum HomeStatus { initial, loading, success, failure }

@immutable
class HomeState {
  const HomeState({this.status = HomeStatus.initial, this.counter = 0});

  final HomeStatus status;
  final int counter;

  HomeState copyWith({HomeStatus? status, int? counter}) {
    return HomeState(
      status: status ?? this.status,
      counter: counter ?? this.counter,
    );
  }
}

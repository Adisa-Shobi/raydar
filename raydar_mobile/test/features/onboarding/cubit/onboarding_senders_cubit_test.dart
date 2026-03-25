import 'package:bloc_test/bloc_test.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mocktail/mocktail.dart';
import 'package:raydar_mobile/core/network/network.dart';
import 'package:raydar_mobile/features/onboarding/cubit/onboarding_senders_cubit.dart';
import 'package:raydar_mobile/features/onboarding/cubit/onboarding_senders_state.dart';

import '../../../helpers/mocks.dart';

void main() {
  late MockSenderRepository senderRepository;
  late MockOnboardingRepository onboardingRepository;
  late MockAuthCubit authCubit;

  setUp(() {
    senderRepository = MockSenderRepository();
    onboardingRepository = MockOnboardingRepository();
    authCubit = MockAuthCubit();
  });

  /// Builds cubit with stubs for _init().
  OnboardingSendersCubit buildCubit() {
    when(
      () => senderRepository.fetchRegions(),
    ).thenAnswer((_) async => testRegions);
    when(
      () => senderRepository.fetchTemplates(region: any(named: 'region')),
    ).thenAnswer((_) async => testTemplates);
    when(
      () => senderRepository.fetchTemplates(),
    ).thenAnswer((_) async => testTemplates);
    return OnboardingSendersCubit(
      senderRepository: senderRepository,
      onboardingRepository: onboardingRepository,
      authCubit: authCubit,
    );
  }

  /// Delays act so _init() completes first.
  Future<void> Function(OnboardingSendersCubit) actAfterInit(
    void Function(OnboardingSendersCubit) action,
  ) {
    return (cubit) async {
      await Future.delayed(const Duration(milliseconds: 50));
      action(cubit);
    };
  }

  group('OnboardingSendersCubit', () {
    test('initial state is correct', () {
      final cubit = buildCubit();
      expect(cubit.state.status, OnboardingSendersStatus.initial);
      expect(cubit.state.regions, isEmpty);
      expect(cubit.state.selectedRegion, isNull);
      expect(cubit.state.templates, isEmpty);
      expect(cubit.state.selectedTemplateIds, isEmpty);
      expect(cubit.state.isLoadingTemplates, isTrue);
      expect(cubit.state.customProviderName, '');
      expect(cubit.state.customEmailPattern, '');
      expect(cubit.state.customSenders, isEmpty);
      expect(cubit.state.isCustomExpanded, isFalse);
    });

    group('_init', () {
      blocTest<OnboardingSendersCubit, OnboardingSendersState>(
        'loads regions and templates on construction',
        build: buildCubit,
        wait: const Duration(milliseconds: 100),
        expect: () => [
          isA<OnboardingSendersState>()
              .having((s) => s.regions.length, 'regions.length', 3)
              .having((s) => s.templates.length, 'templates.length', 3)
              .having(
                (s) => s.isLoadingTemplates,
                'isLoadingTemplates',
                isFalse,
              ),
        ],
      );

      blocTest<OnboardingSendersCubit, OnboardingSendersState>(
        'handles API error gracefully',
        setUp: () {
          when(() => senderRepository.fetchRegions()).thenAnswer(
            (_) async =>
                throw const ApiException(code: '500', message: 'Server error'),
          );
          when(() => senderRepository.fetchTemplates()).thenAnswer(
            (_) async =>
                throw const ApiException(code: '500', message: 'Server error'),
          );
        },
        build: () => OnboardingSendersCubit(
          senderRepository: senderRepository,
          onboardingRepository: onboardingRepository,
          authCubit: authCubit,
        ),
        wait: const Duration(milliseconds: 100),
        expect: () => [
          isA<OnboardingSendersState>()
              .having(
                (s) => s.isLoadingTemplates,
                'isLoadingTemplates',
                isFalse,
              )
              .having(
                (s) => s.status,
                'status',
                OnboardingSendersStatus.failure,
              )
              .having((s) => s.errorMessage, 'errorMessage', 'Server error'),
        ],
      );
    });

    group('selectRegion', () {
      blocTest<OnboardingSendersCubit, OnboardingSendersState>(
        'sets region and reloads templates',
        build: () {
          when(
            () => senderRepository.fetchRegions(),
          ).thenAnswer((_) async => testRegions);
          when(
            () => senderRepository.fetchTemplates(),
          ).thenAnswer((_) async => testTemplates);
          when(
            () => senderRepository.fetchTemplates(region: any(named: 'region')),
          ).thenAnswer((_) async => testTemplates);
          when(
            () => senderRepository.fetchTemplates(region: 'us'),
          ).thenAnswer((_) async => [testTemplates.first]);
          return OnboardingSendersCubit(
            senderRepository: senderRepository,
            onboardingRepository: onboardingRepository,
            authCubit: authCubit,
          );
        },
        act: actAfterInit((cubit) => cubit.selectRegion('us')),
        wait: const Duration(milliseconds: 200),
        skip: 1,
        expect: () => [
          isA<OnboardingSendersState>()
              .having((s) => s.selectedRegion, 'selectedRegion', 'us')
              .having(
                (s) => s.isLoadingTemplates,
                'isLoadingTemplates',
                isTrue,
              ),
          isA<OnboardingSendersState>()
              .having((s) => s.templates.length, 'templates.length', 1)
              .having(
                (s) => s.isLoadingTemplates,
                'isLoadingTemplates',
                isFalse,
              ),
        ],
      );
    });

    group('clearRegion', () {
      blocTest<OnboardingSendersCubit, OnboardingSendersState>(
        'clears region and reloads all templates',
        build: buildCubit,
        act: actAfterInit((cubit) => cubit.clearRegion()),
        wait: const Duration(milliseconds: 200),
        skip: 1,
        expect: () => [
          isA<OnboardingSendersState>()
              .having((s) => s.selectedRegion, 'selectedRegion', isNull)
              .having(
                (s) => s.isLoadingTemplates,
                'isLoadingTemplates',
                isTrue,
              ),
          isA<OnboardingSendersState>().having(
            (s) => s.isLoadingTemplates,
            'isLoadingTemplates',
            isFalse,
          ),
        ],
      );
    });

    group('toggleTemplate', () {
      blocTest<OnboardingSendersCubit, OnboardingSendersState>(
        'adds template to selection',
        build: buildCubit,
        act: actAfterInit((cubit) => cubit.toggleTemplate('tmpl-1')),
        wait: const Duration(milliseconds: 200),
        skip: 1,
        expect: () => [
          isA<OnboardingSendersState>().having(
            (s) => s.selectedTemplateIds,
            'selectedTemplateIds',
            {'tmpl-1'},
          ),
        ],
      );

      blocTest<OnboardingSendersCubit, OnboardingSendersState>(
        'removes template from selection when already selected',
        build: buildCubit,
        act: actAfterInit((cubit) {
          cubit.toggleTemplate('tmpl-1');
          cubit.toggleTemplate('tmpl-1');
        }),
        wait: const Duration(milliseconds: 200),
        skip: 1,
        expect: () => [
          isA<OnboardingSendersState>().having(
            (s) => s.selectedTemplateIds,
            'selectedTemplateIds',
            {'tmpl-1'},
          ),
          isA<OnboardingSendersState>().having(
            (s) => s.selectedTemplateIds,
            'selectedTemplateIds',
            isEmpty,
          ),
        ],
      );
    });

    group('toggleCustomExpanded', () {
      blocTest<OnboardingSendersCubit, OnboardingSendersState>(
        'flips isCustomExpanded',
        build: buildCubit,
        act: actAfterInit((cubit) => cubit.toggleCustomExpanded()),
        wait: const Duration(milliseconds: 200),
        skip: 1,
        expect: () => [
          isA<OnboardingSendersState>().having(
            (s) => s.isCustomExpanded,
            'isCustomExpanded',
            isTrue,
          ),
        ],
      );
    });

    group('updateCustomProviderName', () {
      blocTest<OnboardingSendersCubit, OnboardingSendersState>(
        'updates custom provider name',
        build: buildCubit,
        act: actAfterInit((cubit) => cubit.updateCustomProviderName('M-Pesa')),
        wait: const Duration(milliseconds: 200),
        skip: 1,
        expect: () => [
          isA<OnboardingSendersState>().having(
            (s) => s.customProviderName,
            'customProviderName',
            'M-Pesa',
          ),
        ],
      );
    });

    group('updateCustomEmailPattern', () {
      blocTest<OnboardingSendersCubit, OnboardingSendersState>(
        'updates custom email pattern',
        build: buildCubit,
        act: actAfterInit(
          (cubit) => cubit.updateCustomEmailPattern('alerts@mpesa.co.ke'),
        ),
        wait: const Duration(milliseconds: 200),
        skip: 1,
        expect: () => [
          isA<OnboardingSendersState>().having(
            (s) => s.customEmailPattern,
            'customEmailPattern',
            'alerts@mpesa.co.ke',
          ),
        ],
      );
    });

    group('addCustomSender', () {
      blocTest<OnboardingSendersCubit, OnboardingSendersState>(
        'adds valid custom sender and clears form',
        build: buildCubit,
        act: actAfterInit((cubit) {
          cubit.updateCustomProviderName('M-Pesa');
          cubit.updateCustomEmailPattern('alerts@mpesa.co.ke');
          cubit.addCustomSender();
        }),
        wait: const Duration(milliseconds: 200),
        skip: 1,
        expect: () => [
          // updateCustomProviderName
          isA<OnboardingSendersState>().having(
            (s) => s.customProviderName,
            'customProviderName',
            'M-Pesa',
          ),
          // updateCustomEmailPattern
          isA<OnboardingSendersState>().having(
            (s) => s.customEmailPattern,
            'customEmailPattern',
            'alerts@mpesa.co.ke',
          ),
          // addCustomSender
          isA<OnboardingSendersState>()
              .having((s) => s.customSenders.length, 'customSenders.length', 1)
              .having(
                (s) => s.customSenders.first.providerName,
                'first sender name',
                'M-Pesa',
              )
              .having((s) => s.customProviderName, 'customProviderName', '')
              .having((s) => s.customEmailPattern, 'customEmailPattern', ''),
        ],
      );

      blocTest<OnboardingSendersCubit, OnboardingSendersState>(
        'does nothing when form is invalid',
        build: buildCubit,
        act: actAfterInit((cubit) => cubit.addCustomSender()),
        wait: const Duration(milliseconds: 200),
        skip: 1,
        expect: () => [],
      );
    });

    group('removeCustomSender', () {
      blocTest<OnboardingSendersCubit, OnboardingSendersState>(
        'removes custom sender at given index',
        build: buildCubit,
        act: actAfterInit((cubit) {
          // First add a sender, then remove it
          cubit.updateCustomProviderName('M-Pesa');
          cubit.updateCustomEmailPattern('alerts@mpesa.co.ke');
          cubit.addCustomSender();
          cubit.removeCustomSender(0);
        }),
        wait: const Duration(milliseconds: 200),
        skip: 1,
        expect: () => [
          // updateCustomProviderName
          isA<OnboardingSendersState>(),
          // updateCustomEmailPattern
          isA<OnboardingSendersState>(),
          // addCustomSender
          isA<OnboardingSendersState>().having(
            (s) => s.customSenders.length,
            'customSenders.length',
            1,
          ),
          // removeCustomSender
          isA<OnboardingSendersState>().having(
            (s) => s.customSenders,
            'customSenders',
            isEmpty,
          ),
        ],
      );
    });

    group('totalSelected', () {
      test('counts templates plus custom senders', () {
        final state = OnboardingSendersState(
          selectedTemplateIds: const {'tmpl-1', 'tmpl-2'},
          customSenders: [
            CustomSenderEntry(
              providerName: 'Test',
              emailPattern: 'test@test.com',
            ),
          ],
        );
        expect(state.totalSelected, 3);
      });
    });

    group('isCustomFormValid', () {
      test('returns false when provider name is empty', () {
        const state = OnboardingSendersState(
          customEmailPattern: 'test@test.com',
        );
        expect(state.isCustomFormValid, isFalse);
      });

      test('returns false when email pattern is empty', () {
        const state = OnboardingSendersState(customProviderName: 'Test Bank');
        expect(state.isCustomFormValid, isFalse);
      });

      test('returns true when both fields are filled', () {
        const state = OnboardingSendersState(
          customProviderName: 'Test Bank',
          customEmailPattern: 'test@test.com',
        );
        expect(state.isCustomFormValid, isTrue);
      });
    });

    group('proceed', () {
      blocTest<OnboardingSendersCubit, OnboardingSendersState>(
        'imports templates, completes onboarding, and emits done',
        setUp: () {
          when(
            () => senderRepository.importFromTemplates(
              templateIds: any(named: 'templateIds'),
              emailProvider: any(named: 'emailProvider'),
            ),
          ).thenAnswer((_) async => [testSender]);
          when(
            () => onboardingRepository.completeOnboarding(),
          ).thenAnswer((_) async {});
          when(
            () => authCubit.markOnboardingComplete(),
          ).thenAnswer((_) async {});
        },
        build: buildCubit,
        act: actAfterInit((cubit) {
          cubit.toggleTemplate('tmpl-1');
          cubit.proceed();
        }),
        wait: const Duration(milliseconds: 300),
        skip: 1,
        expect: () => [
          // toggleTemplate
          isA<OnboardingSendersState>().having(
            (s) => s.selectedTemplateIds,
            'selectedTemplateIds',
            {'tmpl-1'},
          ),
          // proceed: submitting
          isA<OnboardingSendersState>().having(
            (s) => s.status,
            'status',
            OnboardingSendersStatus.submitting,
          ),
          // proceed: done
          isA<OnboardingSendersState>().having(
            (s) => s.status,
            'status',
            OnboardingSendersStatus.done,
          ),
        ],
        verify: (_) {
          verify(
            () => senderRepository.importFromTemplates(
              templateIds: any(named: 'templateIds'),
              emailProvider: 'gmail',
            ),
          ).called(1);
          verify(() => onboardingRepository.completeOnboarding()).called(1);
          verify(() => authCubit.markOnboardingComplete()).called(1);
        },
      );

      blocTest<OnboardingSendersCubit, OnboardingSendersState>(
        'creates custom senders when present',
        setUp: () {
          when(
            () => senderRepository.bulkCreate(senders: any(named: 'senders')),
          ).thenAnswer((_) async => [testSender]);
          when(
            () => onboardingRepository.completeOnboarding(),
          ).thenAnswer((_) async {});
          when(
            () => authCubit.markOnboardingComplete(),
          ).thenAnswer((_) async {});
        },
        build: buildCubit,
        act: actAfterInit((cubit) {
          cubit.updateCustomProviderName('M-Pesa');
          cubit.updateCustomEmailPattern('alerts@mpesa.co.ke');
          cubit.addCustomSender();
          cubit.proceed();
        }),
        wait: const Duration(milliseconds: 300),
        skip: 1,
        expect: () => [
          // updateCustomProviderName
          isA<OnboardingSendersState>(),
          // updateCustomEmailPattern
          isA<OnboardingSendersState>(),
          // addCustomSender
          isA<OnboardingSendersState>().having(
            (s) => s.customSenders.length,
            'customSenders.length',
            1,
          ),
          // proceed: submitting
          isA<OnboardingSendersState>().having(
            (s) => s.status,
            'status',
            OnboardingSendersStatus.submitting,
          ),
          // proceed: done
          isA<OnboardingSendersState>().having(
            (s) => s.status,
            'status',
            OnboardingSendersStatus.done,
          ),
        ],
        verify: (_) {
          verify(
            () => senderRepository.bulkCreate(senders: any(named: 'senders')),
          ).called(1);
        },
      );

      blocTest<OnboardingSendersCubit, OnboardingSendersState>(
        'still completes onboarding even if sender creation fails',
        setUp: () {
          when(
            () => senderRepository.importFromTemplates(
              templateIds: any(named: 'templateIds'),
              emailProvider: any(named: 'emailProvider'),
            ),
          ).thenThrow(
            const ApiException(code: '500', message: 'Import failed'),
          );
          when(
            () => onboardingRepository.completeOnboarding(),
          ).thenAnswer((_) async {});
          when(
            () => authCubit.markOnboardingComplete(),
          ).thenAnswer((_) async {});
        },
        build: buildCubit,
        act: actAfterInit((cubit) {
          cubit.toggleTemplate('tmpl-1');
          cubit.proceed();
        }),
        wait: const Duration(milliseconds: 300),
        skip: 1,
        expect: () => [
          // toggleTemplate
          isA<OnboardingSendersState>().having(
            (s) => s.selectedTemplateIds,
            'selectedTemplateIds',
            {'tmpl-1'},
          ),
          // proceed: submitting
          isA<OnboardingSendersState>().having(
            (s) => s.status,
            'status',
            OnboardingSendersStatus.submitting,
          ),
          // proceed: done (despite import failure)
          isA<OnboardingSendersState>().having(
            (s) => s.status,
            'status',
            OnboardingSendersStatus.done,
          ),
        ],
        verify: (_) {
          verify(() => onboardingRepository.completeOnboarding()).called(1);
        },
      );
    });

    group('skip', () {
      blocTest<OnboardingSendersCubit, OnboardingSendersState>(
        'completes onboarding without creating senders',
        setUp: () {
          when(
            () => onboardingRepository.completeOnboarding(),
          ).thenAnswer((_) async {});
          when(
            () => authCubit.markOnboardingComplete(),
          ).thenAnswer((_) async {});
        },
        build: buildCubit,
        act: actAfterInit((cubit) => cubit.skip()),
        wait: const Duration(milliseconds: 300),
        skip: 1,
        expect: () => [
          isA<OnboardingSendersState>().having(
            (s) => s.status,
            'status',
            OnboardingSendersStatus.submitting,
          ),
          isA<OnboardingSendersState>().having(
            (s) => s.status,
            'status',
            OnboardingSendersStatus.done,
          ),
        ],
        verify: (_) {
          verifyNever(
            () => senderRepository.importFromTemplates(
              templateIds: any(named: 'templateIds'),
              emailProvider: any(named: 'emailProvider'),
            ),
          );
          verify(() => onboardingRepository.completeOnboarding()).called(1);
          verify(() => authCubit.markOnboardingComplete()).called(1);
        },
      );
    });
  });
}

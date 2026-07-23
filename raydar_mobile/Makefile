.PHONY: run run-staging run-production \
	build-android-dev build-android-staging build-android-production \
	build-ios-dev build-ios-staging build-ios-production \
	deploy-ios-staging deploy-ios-production \
	test analyze

run:
	flutter run --flavor dev --dart-define-from-file=env.json

run-staging:
	flutter run --flavor staging --dart-define-from-file=env.staging.json

run-production:
	flutter run --flavor production --dart-define-from-file=env.production.json

build-android-dev:
	flutter build apk --flavor dev --dart-define-from-file=env.json

build-android-staging:
	flutter build apk --flavor staging --dart-define-from-file=env.staging.json

build-android-production:
	flutter build apk --flavor production --dart-define-from-file=env.production.json

build-ios-dev:
	flutter build ipa --flavor dev --dart-define-from-file=env.json

build-ios-staging:
	flutter build ipa --flavor staging --dart-define-from-file=env.staging.json

build-ios-production:
	flutter build ipa --flavor production --dart-define-from-file=env.production.json

# Requires ASC_*/MATCH_* env vars exported locally (see ios/fastlane/Fastfile).
deploy-ios-staging:
	cd ios && bundle exec fastlane deploy flavor:staging

deploy-ios-production:
	cd ios && bundle exec fastlane deploy flavor:production

test:
	flutter test

analyze:
	dart analyze --fatal-infos

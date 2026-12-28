# Omi-Pixel Makefile
# Convenient workflows for development, testing, authorization, and Cloud Run deployment.

SHELL := /usr/bin/env bash
.DEFAULT_GOAL := help

# Load environment configuration safely if present.
# Precedence: Make CLI override > Shell environment > infra/.env > Makefile defaults.
_OMI_MK_DIR := $(dir $(lastword $(MAKEFILE_LIST)))
OMI_ENV_FILE ?= $(_OMI_MK_DIR)infra/.env
_OMI_HASH := \#
_OMI_EMPTY :=
define _OMI_NL


endef
ifneq ($(wildcard $(OMI_ENV_FILE)),)
  _OMI_RS := $(shell printf '\036')
  _OMI_ENV_RAW := $(shell bash "$(_OMI_MK_DIR)infra/_env.sh" --make "$(OMI_ENV_FILE)")
  $(eval $(subst $(_OMI_RS),$(_OMI_NL),$(value _OMI_ENV_RAW)))
endif
export
unexport _OMI_MK_DIR OMI_ENV_FILE _OMI_HASH _OMI_EMPTY _OMI_RS _OMI_NL _OMI_ENV_RAW

GOOGLE_CLOUD_PROJECT ?= your-gcp-project-id
GOOGLE_CLOUD_LOCATION ?= global
FIRESTORE_DATABASE ?= omi-pixel
GCS_BUCKET ?= $(GOOGLE_CLOUD_PROJECT)-omi-pixel-audio
ifeq ($(strip $(GCS_BUCKET)),)
  GCS_BUCKET := $(GOOGLE_CLOUD_PROJECT)-omi-pixel-audio
endif
FIREBASE_API_KEY ?=
FIREBASE_APP_ID ?=
FIREBASE_ANDROID_API_KEY ?=
FIREBASE_ANDROID_APP_ID ?=
FIREBASE_MESSAGING_SENDER_ID ?=
PORT ?= 8080

DART_DEFINES :=
ifneq ($(strip $(FIREBASE_ANDROID_API_KEY)),)
ifneq ($(strip $(FIREBASE_ANDROID_APP_ID)),)
  DART_DEFINES := --dart-define=FIREBASE_API_KEY=$(FIREBASE_ANDROID_API_KEY) \
    --dart-define=FIREBASE_APP_ID=$(FIREBASE_ANDROID_APP_ID)
  ifneq ($(strip $(GOOGLE_CLOUD_PROJECT)),)
  ifneq ($(strip $(GOOGLE_CLOUD_PROJECT)),your-gcp-project-id)
    DART_DEFINES += --dart-define=FIREBASE_PROJECT_ID=$(GOOGLE_CLOUD_PROJECT)
  endif
  endif
  ifneq ($(strip $(FIREBASE_MESSAGING_SENDER_ID)),)
    DART_DEFINES += --dart-define=FIREBASE_MESSAGING_SENDER_ID=$(FIREBASE_MESSAGING_SENDER_ID)
  endif
endif
endif

.PHONY: help run-local run-local-noauth run-app adb-reverse configure-firebase sync-firebase-env doctor-app check-omi-firmware fetch-omi-firmware bench-battery authorize deauthorize setup preflight deploy postflight release teardown test test-infra analyze build-docker build-apk install-apk icons vendor-lustrous clean

## help: Display this help message
help:
	@echo "======================================================================="
	@echo "                      OMI-PIXEL DEVELOPMENT WORKFLOW                  "
	@echo "======================================================================="
	@echo ""
	@echo "Local Development:"
	@echo "  make run-local           Run Go backend locally (Firebase Auth active)"
	@echo "  make run-local-noauth    Run Go backend locally with AUTH_DISABLED=true"
	@echo "  make run-app             Run Flutter app on connected Android Pixel device"
	@echo "  make adb-reverse         Reverse proxy port $(PORT) from Pixel to local Mac"
	@echo "  make configure-firebase  Generate Firebase app configs via flutterfire CLI & sync to infra/.env"
	@echo "  make sync-firebase-env   Copy Firebase Web & Android keys from firebase_options.local.dart into infra/.env"
	@echo ""
	@echo "User Authorization:"
	@echo "  make authorize EMAIL=user@domain.com [ADMIN=true]  Authorize user in Firestore"
	@echo "  make deauthorize EMAIL=user@domain.com            Remove user from Firestore"
	@echo ""
	@echo "Cloud Infrastructure & Deployment:"
	@echo "  make setup             Provision APIs, Firebase Web App, Firestore DB, and GCS bucket"
	@echo "  make preflight         Run pre-deployment validation checks"
	@echo "  make deploy            Build and deploy Go service to Google Cloud Run"
	@echo "  make postflight        Verify Cloud Run health, Firestore, and GCS"
	@echo "  make release           Execute preflight -> deploy -> postflight pipeline"
	@echo "  make teardown          Preview or delete Omi-Pixel GCP resources (dry-run by default)"
	@echo ""
	@echo "Quality & Testing:"
	@echo "  make test              Run unit tests for Go backend, Flutter app, and infra/tools"
	@echo "  make test-infra        Run bash syntax checks, infra tests, and Python tools tests"
	@echo "  make analyze           Run linter and static analysis on Go and Flutter"
	@echo "  make build-docker      Build local Go service container image (omi-pixel-service:local)"
	@echo "  make doctor-app          Check local Flutter/ADB/Firebase mobile build readiness"
	@echo "  make check-omi-firmware  Scan nearby Omi over BLE and check upstream firmware updates"
	@echo "  make fetch-omi-firmware  Download required Omi OTA ZIP(s) and push to Pixel Downloads"
	@echo "  make bench-battery       Capture Android Pixel battery/energy stats via ADB (MD=1, CMD=run)"
	@echo "  make build-apk           Build release Android APK (app-release.apk)"
	@echo "  make install-apk         Build and install release APK onto connected Pixel"
	@echo "  make icons               Regenerate all Android/iOS app launcher icons"
	@echo "  make vendor-lustrous     Rebuild vendored @ghchinoy/lustrous-lit ES module bundle"
	@echo "  make clean               Clean Flutter/Gradle build caches and Go binary"
	@echo ""

## run-local: Run Go backend locally with Firebase Auth and ADC Vertex AI
run-local:
	@echo "==> Starting Omi-Pixel service on port $(PORT) (Project: $(GOOGLE_CLOUD_PROJECT), Auth: Enabled)..."
	cd service && \
	GOOGLE_CLOUD_PROJECT="$(GOOGLE_CLOUD_PROJECT)" \
	GOOGLE_CLOUD_LOCATION="$(GOOGLE_CLOUD_LOCATION)" \
	FIRESTORE_DATABASE="$(FIRESTORE_DATABASE)" \
	GCS_BUCKET="$(GCS_BUCKET)" \
	FIREBASE_API_KEY="$(FIREBASE_API_KEY)" \
	FIREBASE_APP_ID="$(FIREBASE_APP_ID)" \
	FIREBASE_MESSAGING_SENDER_ID="$(FIREBASE_MESSAGING_SENDER_ID)" \
	AUTH_DISABLED=false \
	PORT="$(PORT)" \
	go run .

## run-local-noauth: Run Go backend locally in isolated offline mode (AUTH_DISABLED=true, in-memory stores)
run-local-noauth:
	@echo "==> Starting Omi-Pixel service on port $(PORT) (Offline mode: AUTH_DISABLED=true, in-memory stores)..."
	cd service && \
	unset GOOGLE_CLOUD_PROJECT FIRESTORE_DATABASE GCS_BUCKET GOOGLE_APPLICATION_CREDENTIALS FIREBASE_API_KEY FIREBASE_APP_ID FIREBASE_MESSAGING_SENDER_ID FIREBASE_AUTH_DOMAIN FIREBASE_STORAGE_BUCKET && \
	AUTH_DISABLED=true \
	WEB_DEV_DIR="$${WEB_DEV_DIR-web/assets}" \
	PORT="$(PORT)" \
	go run .

## run-app: Run Flutter companion app on connected device/emulator
run-app:
	@echo "==> Running Flutter companion app on connected device..."
	cd app && flutter run $(DART_DEFINES)

## configure-firebase: Run flutterfire configure for GOOGLE_CLOUD_PROJECT and sync keys to infra/.env
configure-firebase:
	@if [ -z "$(GOOGLE_CLOUD_PROJECT)" ] || [ "$(GOOGLE_CLOUD_PROJECT)" = "your-gcp-project-id" ]; then \
		echo "Error: Set GOOGLE_CLOUD_PROJECT in infra/.env or pass GOOGLE_CLOUD_PROJECT=your-project-id"; \
		exit 1; \
	fi
	@echo "==> Configuring Firebase for project $(GOOGLE_CLOUD_PROJECT)..."
	cd app && flutterfire configure --project=$(GOOGLE_CLOUD_PROJECT) --platforms=android,web --out=lib/firebase_options.local.dart
	@./infra/sync-firebase-env.sh

## sync-firebase-env: Sync Firebase Web & Android keys from app/lib/firebase_options.local.dart into infra/.env
sync-firebase-env:
	@./infra/sync-firebase-env.sh

## adb-reverse: Set up ADB reverse port forwarding for local testing over USB
adb-reverse:
	@echo "==> Setting up ADB reverse tcp:$(PORT) -> tcp:$(PORT)..."
	adb reverse tcp:$(PORT) tcp:$(PORT)
	@echo "✓ Pixel can now connect to Cloud Run service at http://localhost:$(PORT)"

## authorize: Authorize an email address in the Firestore allowlist (e.g. make authorize EMAIL=you@gmail.com ADMIN=true)
authorize:
	@if [ -z "$(EMAIL)" ]; then \
		echo "Error: EMAIL is required. Example: make authorize EMAIL=user@domain.com [ADMIN=true]"; \
		exit 1; \
	fi
	@./infra/authorize-user.sh $(EMAIL) $(if $(filter true,$(ADMIN)),--admin,)

## deauthorize: Remove an email address from the Firestore allowlist
deauthorize:
	@if [ -z "$(EMAIL)" ]; then \
		echo "Error: EMAIL is required. Example: make deauthorize EMAIL=user@domain.com"; \
		exit 1; \
	fi
	@./infra/authorize-user.sh $(EMAIL) --remove

## setup: Provision Google Cloud project resources (Firestore, Storage, APIs)
setup:
	@./infra/setup.sh

## preflight: Validate GCP project, APIs, databases, and authorization
preflight:
	@./infra/preflight.sh

## deploy: Deploy the Go backend service to Google Cloud Run
deploy:
	@./infra/deploy.sh

## postflight: Verify deployed Cloud Run service health and bindings
postflight:
	@./infra/postflight.sh

## release: Full deployment pipeline (preflight -> deploy -> postflight)
release: preflight deploy postflight

## teardown: Preview or delete Omi-Pixel GCP resources (dry-run by default; pass EXECUTE=true [DELETE_DATA=true])
teardown:
	@./infra/teardown.sh $(if $(filter true,$(EXECUTE)),--execute,) $(if $(filter true,$(DELETE_DATA)),--delete-data,) $(if $(CONFIRM_PROJECT),--confirm-project "$(CONFIRM_PROJECT)",) $(TEARDOWN_ARGS)

## test-infra: Validate shell scripts and run infra & Python tools unit tests
test-infra:
	@echo "==> Checking shell script syntax..."
	bash -n infra/*.sh service/web/vendor-lustrous.sh
	@echo "==> Running infra script unit tests..."
	bash infra/test-sync-firebase-env.sh
	bash infra/test-env-and-makefile.sh
	@echo "==> Running Python tools unit tests..."
	PYTHONDONTWRITEBYTECODE=1 python3 -m unittest discover -s tools -p 'test_*.py' -v

## test: Run unit tests across infra/tools, Go backend, and Flutter mobile companion
test: test-infra
	@echo ""
	@echo "==> Running Go backend unit tests..."
	cd service && go test -v ./...
	@echo ""
	@echo "==> Running Flutter app unit tests..."
	cd app && flutter test

## build-docker: Build local Go service container image from service/Dockerfile
build-docker:
	@echo "==> Building omi-pixel-service:local container image..."
	docker build -t omi-pixel-service:local -f service/Dockerfile service/

## analyze: Run static analysis and linting checks
analyze:
	@echo "==> Running Go vet..."
	cd service && go vet ./...
	@echo ""
	@echo "==> Running Flutter analyze..."
	cd app && flutter analyze

## doctor-app: Verify Flutter, ADB, and Firebase config readiness for building/installing the Pixel app
doctor-app:
	@echo "==> Checking Pixel mobile app build readiness..."
	@command -v flutter >/dev/null 2>&1 && echo "✓ flutter: $$(flutter --version | head -n 1)" || { echo "✗ flutter not found (install Flutter 3.50+ / Dart 3.14+)"; exit 1; }
	@command -v adb >/dev/null 2>&1 && echo "✓ adb: $$(adb version | head -n 1)" || echo "! adb not found (needed only for USB/wireless Pixel sideloading)"
	@if command -v adb >/dev/null 2>&1; then \
		DEV_COUNT=$$(adb devices | awk 'NR>1 && $$2=="device" {c++} END {print c+0}'); \
		echo "  Connected Android devices: $$DEV_COUNT"; \
	fi
	@if [ -f app/android/app/google-services.json ]; then \
		echo "✓ Firebase Android config found (app/android/app/google-services.json)"; \
	elif [ -n "$(FIREBASE_ANDROID_API_KEY)" ] && [ -n "$(FIREBASE_ANDROID_APP_ID)" ]; then \
		echo "✓ Firebase Android --dart-define keys loaded (FIREBASE_ANDROID_API_KEY/APP_ID; note: run 'make configure-firebase' for google-services.json / Google Sign-In)"; \
	else \
		echo "! No Firebase Android config yet (FIREBASE_ANDROID_API_KEY / FIREBASE_ANDROID_APP_ID unset) — offline builds still work; run 'make configure-firebase' to enable Google Sign-In"; \
	fi
	@if [ -f app/android/key.properties ]; then \
		echo "✓ Release keystore configured (app/android/key.properties)"; \
	else \
		echo "ℹ Using debug signing for release APK sideloading (optional: add app/android/key.properties for custom release signing)"; \
	fi

## check-omi-firmware: Scan nearby Omi wearable over BLE and check upstream BasedHardware/omi releases (optional: FROM=3.0.18 MODEL=cv1)
check-omi-firmware:
	@command -v uv >/dev/null 2>&1 || { echo "Error: 'uv' is required for BLE firmware tooling (https://docs.astral.sh/uv/)"; exit 1; }
	@uv run tools/omi-firmware.py check $(if $(FROM),--from $(FROM),) $(if $(MODEL),--model $(MODEL),) $(if $(TARGET),--target $(TARGET),) $(if $(JSON),--json,)

## fetch-omi-firmware: Download required Omi OTA ZIP(s) and push to connected Pixel Downloads for nRF Connect Device Manager
fetch-omi-firmware:
	@command -v uv >/dev/null 2>&1 || { echo "Error: 'uv' is required for BLE firmware tooling (https://docs.astral.sh/uv/)"; exit 1; }
	@uv run tools/omi-firmware.py fetch $(if $(FROM),--from $(FROM),) $(if $(MODEL),--model $(MODEL),) $(if $(TARGET),--target $(TARGET),) $(if $(NO_PUSH),--no-push,)

## bench-battery: Capture Android Pixel battery & energy stats via ADB (CMD=snapshot|reset|run, STATE=, DURATION=, PKG=, MD=1, JSON=1, UNPLUG=1, OUT=)
bench-battery:
	@command -v adb >/dev/null 2>&1 || { echo "Error: 'adb' is required for Pixel battery benchmarking"; exit 1; }
	@python3 tools/omi-battery-bench.py $(if $(PKG),--package $(PKG),) $(if $(SERIAL),--serial $(SERIAL),) $(or $(CMD),snapshot) $(if $(STATE),--state $(STATE),) $(if $(DURATION),--duration $(DURATION),) $(if $(SINCE),--since $(SINCE),) $(if $(OUT),--out $(OUT),) $(if $(JSON),--json,) $(if $(MD),--markdown,) $(if $(UNPLUG),--unplug-sim,)

## build-apk: Build standalone release APK for Google Pixel sideloading
build-apk:
	@echo "==> Building Flutter release APK..."
	cd app && flutter build apk --release $(DART_DEFINES)
	@echo "✓ Release APK: app/build/app/outputs/flutter-apk/app-release.apk"

## install-apk: Build release APK and install onto connected Android Pixel via ADB
install-apk: build-apk
	@echo "==> Installing release APK onto connected Pixel via ADB..."
	adb install -r app/build/app/outputs/flutter-apk/app-release.apk
	@echo "✓ Installed Omi-Pixel onto connected device"

## icons: Regenerate app launcher icons from master asset
icons:
	@echo "==> Regenerating launcher icons..."
	cd app && dart run flutter_launcher_icons

## vendor-lustrous: Rebuild vendored @ghchinoy/lustrous-lit ES module bundle (LUSTROUS_VERSION=0.8.0)
vendor-lustrous:
	@echo "==> Vendoring @ghchinoy/lustrous-lit@$(or $(LUSTROUS_VERSION),0.8.0)..."
	@./service/web/vendor-lustrous.sh $(or $(LUSTROUS_VERSION),0.8.0)

## clean: Clean build artifacts
clean:
	@echo "==> Cleaning build artifacts..."
	cd app && flutter clean
	rm -f service/service

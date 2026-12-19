# Makefile for building, signing, installing, and testing nativeForms Android Demo.
#
# Usage (from repo root or cmd/android-demo):
#   make -C cmd/android-demo debug
#   make -C cmd/android-demo release KEYSTORE=/path/to/release.jks KEY_ALIAS=mykey KEYSTORE_PASS=***
#   make -C cmd/android-demo run

SHELL := /usr/bin/env bash
.SHELLFLAGS := -euo pipefail -c
.DEFAULT_GOAL := help

DEMO_DIR    := $(abspath $(dir $(lastword $(MAKEFILE_LIST))))
REPO_ROOT   := $(abspath $(DEMO_DIR)/../..)
ANDROID_DIR := $(DEMO_DIR)/android
LIBS_DIR    := $(ANDROID_DIR)/app/libs
AAR_OUT     := $(LIBS_DIR)/nativeforms-demo.aar
AAR_SRC_JAR := $(LIBS_DIR)/nativeforms-demo-sources.jar
APK_DIR     := $(ANDROID_DIR)/app/build/outputs/apk
AAB_DIR     := $(ANDROID_DIR)/app/build/outputs/bundle

DEBUG_APK          := $(APK_DIR)/debug/app-debug.apk
RELEASE_APK_RAW    := $(APK_DIR)/release/app-release-unsigned.apk
RELEASE_APK_ALIGN  := $(APK_DIR)/release/app-release-aligned.apk
RELEASE_APK_SIGNED := $(APK_DIR)/release/app-release.apk
RELEASE_AAB        := $(AAB_DIR)/release/app-release.aab

APP_ID        := dev.nativeforms.demo
MAIN_ACTIVITY := .MainActivity
GO_PKG        := ./cmd/android-demo/mobile

# --- Toolchain & SDK/NDK configuration (override via env or CLI) ---
GO              ?= go
GOMOBILE        ?= gomobile
ANDROID_API     ?= 24
# Use "android" for all ABIs or e.g. "android/arm64" for faster local iterations.
ANDROID_TARGETS ?= android

ANDROID_HOME ?= $(or $(ANDROID_SDK_ROOT),$(HOME)/Library/Android/sdk)
ANDROID_NDK_HOME ?= $(shell ls -d "$(ANDROID_HOME)"/ndk/* 2>/dev/null | sort -V | tail -n 1)

HOST_OS := $(shell uname -s)
ifeq ($(HOST_OS),Darwin)
  NDK_HOST_TAG := darwin-x86_64
else
  NDK_HOST_TAG := linux-x86_64
endif
NDK_CLANG_ARM64 := $(ANDROID_NDK_HOME)/toolchains/llvm/prebuilt/$(NDK_HOST_TAG)/bin/aarch64-linux-android$(ANDROID_API)-clang

ADB       ?= $(if $(wildcard $(ANDROID_HOME)/platform-tools/adb),$(ANDROID_HOME)/platform-tools/adb,adb)
BUILD_TOOLS_DIR := $(shell ls -d "$(ANDROID_HOME)"/build-tools/* 2>/dev/null | sort -V | tail -n 1)
ZIPALIGN  ?= $(if $(wildcard $(BUILD_TOOLS_DIR)/zipalign),$(BUILD_TOOLS_DIR)/zipalign,zipalign)
APKSIGNER ?= $(if $(wildcard $(BUILD_TOOLS_DIR)/apksigner),$(BUILD_TOOLS_DIR)/apksigner,apksigner)
GRADLE    := $(if $(wildcard $(ANDROID_DIR)/gradlew),./gradlew,gradle)

# Release signing parameters (optional for unsigned build, required for sign-release)
KEYSTORE      ?=
KEY_ALIAS     ?=
KEYSTORE_PASS ?=
KEY_PASS      ?= $(KEYSTORE_PASS)

# Common gomobile flags
GOMOBILE_DEBUG_FLAGS   := -target=$(ANDROID_TARGETS) -androidapi $(ANDROID_API)
GOMOBILE_RELEASE_FLAGS := -target=$(ANDROID_TARGETS) -androidapi $(ANDROID_API) -trimpath -ldflags="-s -w"

export ANDROID_HOME
export ANDROID_SDK_ROOT := $(ANDROID_HOME)
export ANDROID_NDK_HOME

.PHONY: help check-env check-gomobile setup-gomobile \
        aar-debug aar-release \
        debug release sign-release bundle-release \
        install-debug install-release run logcat \
        verify-cgo test bench clean

help: ## Show available targets and key variables
	@printf "nativeForms Android Demo Makefile\n\n"
	@printf "Targets:\n"
	@awk 'BEGIN {FS = ":.*## "} /^[a-zA-Z0-9_-]+:.*## / {printf "  \033[36m%-18s\033[0m %s\n", $$1, $$2}' $(MAKEFILE_LIST)
	@printf "\nVariables (override via CLI or env):\n"
	@printf "  ANDROID_HOME      = %s\n" "$(ANDROID_HOME)"
	@printf "  ANDROID_NDK_HOME  = %s\n" "$(ANDROID_NDK_HOME)"
	@printf "  ANDROID_API       = %s\n" "$(ANDROID_API)"
	@printf "  ANDROID_TARGETS   = %s (e.g. android or android/arm64)\n" "$(ANDROID_TARGETS)"
	@printf "  KEYSTORE          = %s\n" "$(or $(KEYSTORE),(unset - release APK stays unsigned))"

check-env: ## Verify Go, Android SDK, and NDK paths
	@command -v $(GO) >/dev/null 2>&1 || { echo "ERROR: '$(GO)' not found in PATH"; exit 1; }
	@test -d "$(ANDROID_HOME)" || { echo "ERROR: ANDROID_HOME not found: $(ANDROID_HOME)"; exit 1; }
	@test -d "$(ANDROID_NDK_HOME)" || { echo "ERROR: ANDROID_NDK_HOME not found under $(ANDROID_HOME)/ndk"; exit 1; }

check-gomobile: check-env ## Verify gomobile and Gradle availability
	@command -v $(GOMOBILE) >/dev/null 2>&1 || { \
		echo "ERROR: '$(GOMOBILE)' not found in PATH."; \
		echo "Run 'make -C cmd/android-demo setup-gomobile' first."; \
		exit 1; \
	}
	@if [ ! -x "$(ANDROID_DIR)/gradlew" ]; then \
		command -v gradle >/dev/null 2>&1 || { echo "ERROR: neither gradlew nor gradle found"; exit 1; }; \
	fi

setup-gomobile: check-env ## Install gomobile & gobind and run gomobile init
	$(GO) install golang.org/x/mobile/cmd/gomobile@latest
	$(GO) install golang.org/x/mobile/cmd/gobind@latest
	$(GOMOBILE) init

aar-debug: check-gomobile ## Build debug nativeforms-demo.aar (with symbols)
	@mkdir -p "$(LIBS_DIR)"
	@echo "==> Building DEBUG AAR ($(ANDROID_TARGETS), API $(ANDROID_API))..."
	cd "$(REPO_ROOT)" && $(GOMOBILE) bind $(GOMOBILE_DEBUG_FLAGS) -o "$(AAR_OUT)" $(GO_PKG)
	@ls -lh "$(AAR_OUT)"

aar-release: check-gomobile ## Build stripped release nativeforms-demo.aar (-trimpath -s -w)
	@mkdir -p "$(LIBS_DIR)"
	@echo "==> Building RELEASE AAR ($(ANDROID_TARGETS), API $(ANDROID_API))..."
	cd "$(REPO_ROOT)" && $(GOMOBILE) bind $(GOMOBILE_RELEASE_FLAGS) -o "$(AAR_OUT)" $(GO_PKG)
	@ls -lh "$(AAR_OUT)"

debug: aar-debug ## Full debug build (AAR + debug APK)
	@echo "==> Building DEBUG APK..."
	cd "$(ANDROID_DIR)" && $(GRADLE) assembleDebug
	@echo "Built: $(DEBUG_APK)"
	@ls -lh "$(DEBUG_APK)"

release: aar-release ## Full release build (stripped AAR + release APK, signed if KEYSTORE is set)
	@echo "==> Building RELEASE APK..."
	cd "$(ANDROID_DIR)" && $(GRADLE) assembleRelease
	@if [ -n "$(KEYSTORE)" ]; then \
		$(MAKE) -f "$(lastword $(MAKEFILE_LIST))" sign-release \
			KEYSTORE="$(KEYSTORE)" KEY_ALIAS="$(KEY_ALIAS)" \
			KEYSTORE_PASS="$(KEYSTORE_PASS)" KEY_PASS="$(KEY_PASS)"; \
	else \
		echo "Built unsigned APK: $(RELEASE_APK_RAW)"; \
		echo "Tip: pass KEYSTORE=... KEY_ALIAS=... KEYSTORE_PASS=... to produce signed $(RELEASE_APK_SIGNED)"; \
	fi

sign-release: check-env ## Zipalign and sign the built release APK
	@test -f "$(RELEASE_APK_RAW)" || { echo "ERROR: $(RELEASE_APK_RAW) not found; run 'make release' first"; exit 1; }
	@test -n "$(KEYSTORE)" && test -f "$(KEYSTORE)" || { echo "ERROR: KEYSTORE file is required"; exit 1; }
	@test -n "$(KEY_ALIAS)" || { echo "ERROR: KEY_ALIAS is required"; exit 1; }
	@test -n "$(KEYSTORE_PASS)" || { echo "ERROR: KEYSTORE_PASS is required"; exit 1; }
	@echo "==> Zipaligning & signing release APK..."
	"$(ZIPALIGN)" -f -p 4 "$(RELEASE_APK_RAW)" "$(RELEASE_APK_ALIGN)"
	"$(APKSIGNER)" sign \
		--ks "$(KEYSTORE)" \
		--ks-key-alias "$(KEY_ALIAS)" \
		--ks-pass "pass:$(KEYSTORE_PASS)" \
		--key-pass "pass:$(KEY_PASS)" \
		--out "$(RELEASE_APK_SIGNED)" \
		"$(RELEASE_APK_ALIGN)"
	"$(APKSIGNER)" verify --print-certs "$(RELEASE_APK_SIGNED)"
	@rm -f "$(RELEASE_APK_ALIGN)"
	@echo "Signed: $(RELEASE_APK_SIGNED)"
	@ls -lh "$(RELEASE_APK_SIGNED)"

bundle-release: aar-release ## Build release Android App Bundle (.aab)
	@echo "==> Building RELEASE AAB..."
	cd "$(ANDROID_DIR)" && $(GRADLE) bundleRelease
	@echo "Built: $(RELEASE_AAB)"
	@ls -lh "$(RELEASE_AAB)"

install-debug: debug ## Build and install debug APK via adb
	"$(ADB)" install -r "$(DEBUG_APK)"

install-release: ## Install signed release APK via adb
	@test -f "$(RELEASE_APK_SIGNED)" || { echo "ERROR: $(RELEASE_APK_SIGNED) not found; build with KEYSTORE=..."; exit 1; }
	"$(ADB)" install -r "$(RELEASE_APK_SIGNED)"

run: install-debug ## Build, install, and launch debug APK on connected device/emulator
	"$(ADB)" shell am start -n "$(APP_ID)/$(MAIN_ACTIVITY)"

logcat: ## Stream filtered demo logs from device
	"$(ADB)" logcat -s GoLog nativeforms NativeFormsView AndroidRuntime:E *:S

verify-cgo: check-env ## Cross-compile & vet Android arm64 CGo packages via NDK (no gomobile needed)
	@test -x "$(NDK_CLANG_ARM64)" || { echo "ERROR: NDK clang not found: $(NDK_CLANG_ARM64)"; exit 1; }
	@echo "==> Verifying android/arm64 CGo vet & build with $(NDK_CLANG_ARM64)..."
	cd "$(REPO_ROOT)" && GOOS=android GOARCH=arm64 CGO_ENABLED=1 CC="$(NDK_CLANG_ARM64)" $(GO) vet ./platform/android/... ./cmd/android-demo/...
	cd "$(REPO_ROOT)" && GOOS=android GOARCH=arm64 CGO_ENABLED=1 CC="$(NDK_CLANG_ARM64)" $(GO) build ./platform/android/... ./cmd/android-demo/...
	@echo "OK: android/arm64 CGo vet & build succeeded"

test: ## Run Go race tests for Android bridge and demo
	cd "$(REPO_ROOT)" && $(GO) test -race ./platform/android/... ./cmd/android-demo/...

bench: ## Run Android GPU bridge and demo benchmarks
	cd "$(REPO_ROOT)" && $(GO) test -run=^$$ -bench=. -benchmem ./platform/android ./cmd/android-demo/mobile

clean: ## Remove generated AAR and Gradle build outputs
	rm -f "$(AAR_OUT)" "$(AAR_SRC_JAR)"
	rm -rf "$(ANDROID_DIR)/app/build" "$(ANDROID_DIR)/.gradle" "$(ANDROID_DIR)/build" "$(ANDROID_DIR)/.kotlin";  \

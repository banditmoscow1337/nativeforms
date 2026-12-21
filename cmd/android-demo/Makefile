# Makefile for building, signing, installing, and testing nativeForms Android Demo
# directly with Go -buildmode=c-shared + Android NDK (no gomobile required).
#
# Usage (from repo root or cmd/android-demo):
#   make -C cmd/android-demo debug
#   make -C cmd/android-demo debug ANDROID_ABIS=arm64-v8a
#   make -C cmd/android-demo release KEYSTORE=/path/to/release.jks KEY_ALIAS=mykey KEYSTORE_PASS=***
#   make -C cmd/android-demo run

SHELL := /usr/bin/env bash
.SHELLFLAGS := -euo pipefail -c
.DEFAULT_GOAL := help

DEMO_DIR    := $(abspath $(dir $(lastword $(MAKEFILE_LIST))))
REPO_ROOT   := $(abspath $(DEMO_DIR)/../..)
ANDROID_DIR := $(DEMO_DIR)/android
JNILIBS_DIR := $(ANDROID_DIR)/app/src/main/jniLibs
APK_DIR     := $(ANDROID_DIR)/app/build/outputs/apk
AAB_DIR     := $(ANDROID_DIR)/app/build/outputs/bundle

DEBUG_APK          := $(APK_DIR)/debug/app-debug.apk
RELEASE_APK_RAW    := $(APK_DIR)/release/app-release-unsigned.apk
RELEASE_APK_ALIGN  := $(APK_DIR)/release/app-release-aligned.apk
RELEASE_APK_SIGNED := $(APK_DIR)/release/app-release.apk
RELEASE_AAB        := $(AAB_DIR)/release/app-release.aab

APP_ID        := dev.nativeforms.demo
MAIN_ACTIVITY := .MainActivity
CSHARED_PKG   := ./cmd/android-demo/cshared
SO_NAME       := libnativeforms_demo.so

# --- Toolchain & SDK/NDK configuration (override via env or CLI) ---
GO           ?= go
ANDROID_API  ?= 24
# Space-separated Android ABIs: arm64-v8a, armeabi-v7a, x86_64, x86
ANDROID_ABIS ?= arm64-v8a armeabi-v7a x86_64

ANDROID_HOME     ?= $(or $(ANDROID_SDK_ROOT),$(HOME)/Library/Android/sdk)
ANDROID_NDK_HOME ?= $(shell ls -d "$(ANDROID_HOME)"/ndk/* 2>/dev/null | sort -V | tail -n 1)

HOST_OS := $(shell uname -s)
ifeq ($(HOST_OS),Darwin)
  NDK_HOST_TAG := darwin-x86_64
else
  NDK_HOST_TAG := linux-x86_64
endif
NDK_LLVM_BIN    := $(ANDROID_NDK_HOME)/toolchains/llvm/prebuilt/$(NDK_HOST_TAG)/bin
NDK_CLANG_ARM64 := $(NDK_LLVM_BIN)/aarch64-linux-android$(ANDROID_API)-clang

ADB             ?= $(if $(wildcard $(ANDROID_HOME)/platform-tools/adb),$(ANDROID_HOME)/platform-tools/adb,adb)
BUILD_TOOLS_DIR := $(shell ls -d "$(ANDROID_HOME)"/build-tools/* 2>/dev/null | sort -V | tail -n 1)
ZIPALIGN        ?= $(if $(wildcard $(BUILD_TOOLS_DIR)/zipalign),$(BUILD_TOOLS_DIR)/zipalign,zipalign)
APKSIGNER       ?= $(if $(wildcard $(BUILD_TOOLS_DIR)/apksigner),$(BUILD_TOOLS_DIR)/apksigner,apksigner)
GRADLE          := $(if $(wildcard $(ANDROID_DIR)/gradlew),./gradlew,gradle)

# Release signing parameters (optional for unsigned build, required for sign-release)
KEYSTORE      ?=
KEY_ALIAS     ?=
KEYSTORE_PASS ?=
KEY_PASS      ?= $(KEYSTORE_PASS)

# 16 KB page alignment required for Android 15+ / Google Play on 64-bit ABIs.
CGO_LDFLAGS_COMMON := -Wl,-z,max-page-size=16384
GO_DEBUG_FLAGS     := -buildmode=c-shared
GO_RELEASE_FLAGS   := -buildmode=c-shared -trimpath -ldflags="-s -w"

export ANDROID_HOME
export ANDROID_SDK_ROOT := $(ANDROID_HOME)
export ANDROID_NDK_HOME

.PHONY: help check-env check-gradle \
        so-debug so-release \
        debug release sign-release bundle-release \
        install-debug install-release run logcat \
        verify-cgo test bench clean

help: ## Show available targets and key variables
	@printf "nativeForms Android Demo Makefile (direct NDK c-shared, no gomobile)\n\n"
	@printf "Targets:\n"
	@awk 'BEGIN {FS = ":.*## "} /^[a-zA-Z0-9_-]+:.*## / {printf "  \033[36m%-18s\033[0m %s\n", $$1, $$2}' $(MAKEFILE_LIST)
	@printf "\nVariables (override via CLI or env):\n"
	@printf "  ANDROID_HOME      = %s\n" "$(ANDROID_HOME)"
	@printf "  ANDROID_NDK_HOME  = %s\n" "$(ANDROID_NDK_HOME)"
	@printf "  ANDROID_API       = %s\n" "$(ANDROID_API)"
	@printf "  ANDROID_ABIS      = %s\n" "$(ANDROID_ABIS)"
	@printf "  KEYSTORE          = %s\n" "$(or $(KEYSTORE),(unset - release APK stays unsigned))"

check-env: ## Verify Go, Android SDK, and NDK paths
	@command -v $(GO) >/dev/null 2>&1 || { echo "ERROR: '$(GO)' not found in PATH"; exit 1; }
	@test -d "$(ANDROID_HOME)" || { echo "ERROR: ANDROID_HOME not found: $(ANDROID_HOME)"; exit 1; }
	@test -d "$(ANDROID_NDK_HOME)" || { echo "ERROR: ANDROID_NDK_HOME not found under $(ANDROID_HOME)/ndk"; exit 1; }
	@test -d "$(NDK_LLVM_BIN)" || { echo "ERROR: NDK LLVM toolchain not found: $(NDK_LLVM_BIN)"; exit 1; }

check-gradle: check-env ## Verify Gradle availability
	@if [ ! -x "$(ANDROID_DIR)/gradlew" ]; then \
		command -v gradle >/dev/null 2>&1 || { echo "ERROR: neither gradlew nor gradle found"; exit 1; }; \
	fi

define build_cshared
	@for abi in $(ANDROID_ABIS); do \
		case "$$abi" in \
			arm64-v8a)   goarch="arm64"; goarm=""; cc="$(NDK_LLVM_BIN)/aarch64-linux-android$(ANDROID_API)-clang" ;; \
			armeabi-v7a) goarch="arm";   goarm="7"; cc="$(NDK_LLVM_BIN)/armv7a-linux-androideabi$(ANDROID_API)-clang" ;; \
			x86_64)      goarch="amd64"; goarm=""; cc="$(NDK_LLVM_BIN)/x86_64-linux-android$(ANDROID_API)-clang" ;; \
			x86)         goarch="386";   goarm=""; cc="$(NDK_LLVM_BIN)/i686-linux-android$(ANDROID_API)-clang" ;; \
			*) echo "ERROR: unsupported ABI '$$abi' (expected arm64-v8a, armeabi-v7a, x86_64, or x86)"; exit 1 ;; \
		esac; \
		test -x "$$cc" || { echo "ERROR: NDK compiler not found: $$cc"; exit 1; }; \
		out_dir="$(JNILIBS_DIR)/$$abi"; \
		mkdir -p "$$out_dir"; \
		echo "==> Building $(1) $(SO_NAME) for $$abi (GOARCH=$$goarch, API $(ANDROID_API))..."; \
		( \
			cd "$(REPO_ROOT)" && \
			GOOS=android GOARCH="$$goarch" GOARM="$$goarm" CGO_ENABLED=1 \
			CC="$$cc" CGO_LDFLAGS="$(CGO_LDFLAGS_COMMON)" \
			$(GO) build $(2) -o "$$out_dir/$(SO_NAME)" $(CSHARED_PKG) \
		); \
		rm -f "$$out_dir/$(SO_NAME:.so=.h)"; \
		ls -lh "$$out_dir/$(SO_NAME)"; \
	done
endef

so-debug: check-env ## Build debug libnativeforms_demo.so for ANDROID_ABIS into jniLibs
	$(call build_cshared,DEBUG,$(GO_DEBUG_FLAGS))

so-release: check-env ## Build stripped release libnativeforms_demo.so for ANDROID_ABIS into jniLibs
	$(call build_cshared,RELEASE,$(GO_RELEASE_FLAGS))

debug: check-gradle so-debug ## Full debug build (c-shared .so + debug APK)
	@echo "==> Building DEBUG APK..."
	cd "$(ANDROID_DIR)" && $(GRADLE) assembleDebug
	@echo "Built: $(DEBUG_APK)"
	@ls -lh "$(DEBUG_APK)"

release: check-gradle so-release ## Full release build (stripped c-shared .so + release APK, signed if KEYSTORE is set)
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

bundle-release: check-gradle so-release ## Build release Android App Bundle (.aab)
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

verify-cgo: check-env ## Cross-compile & vet Android arm64 CGo packages and c-shared .so via NDK
	@test -x "$(NDK_CLANG_ARM64)" || { echo "ERROR: NDK clang not found: $(NDK_CLANG_ARM64)"; exit 1; }
	@echo "==> Verifying android/arm64 CGo vet & build with $(NDK_CLANG_ARM64)..."
	cd "$(REPO_ROOT)" && GOOS=android GOARCH=arm64 CGO_ENABLED=1 CC="$(NDK_CLANG_ARM64)" $(GO) vet ./platform/android/... ./cmd/android-demo/...
	cd "$(REPO_ROOT)" && GOOS=android GOARCH=arm64 CGO_ENABLED=1 CC="$(NDK_CLANG_ARM64)" CGO_LDFLAGS="$(CGO_LDFLAGS_COMMON)" $(GO) build -buildmode=c-shared -o /tmp/libnativeforms_demo_verify.so $(CSHARED_PKG)
	@rm -f /tmp/libnativeforms_demo_verify.so /tmp/libnativeforms_demo_verify.h
	@echo "OK: android/arm64 CGo vet & c-shared build succeeded"

test: ## Run Go race tests for Android bridge and demo
	cd "$(REPO_ROOT)" && $(GO) test -race ./platform/android/... ./cmd/android-demo/...

bench: ## Run Android GPU bridge and demo benchmarks
	cd "$(REPO_ROOT)" && $(GO) test -run=^$$ -bench=. -benchmem ./platform/android ./cmd/android-demo/mobile

clean: ## Remove generated jniLibs and Gradle build outputs
	rm -rf "$(JNILIBS_DIR)"
	rm -rf "$(ANDROID_DIR)/app/build" "$(ANDROID_DIR)/.gradle" "$(ANDROID_DIR)/build" "$(ANDROID_DIR)/.kotlin"

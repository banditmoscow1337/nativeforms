#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "${SCRIPT_DIR}/../.." && pwd)"
AAR_OUT="${SCRIPT_DIR}/android/app/libs/nativeforms-demo.aar"

mkdir -p "$(dirname "${AAR_OUT}")"

echo "==> Building AAR with gomobile bind..."
(
  cd "${REPO_ROOT}"
  gomobile bind \
    -target=android \
    -androidapi 24 \
    -o "${AAR_OUT}" \
    ./cmd/android-demo/mobile
)

echo "==> Building APK with Gradle..."
(
  cd "${SCRIPT_DIR}/android"
  if [[ -x "./gradlew" ]]; then
    ./gradlew assembleDebug
  else
    gradle assembleDebug
  fi
)

echo "Done: ${SCRIPT_DIR}/android/app/build/outputs/apk/debug/app-debug.apk"

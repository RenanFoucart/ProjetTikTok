#!/usr/bin/env bash
set -euo pipefail

# Smoke-test script for verifying ffmpeg + yt-dlp availability.
if ! command -v ffmpeg >/dev/null 2>&1; then
  echo "ffmpeg missing" >&2
  exit 1
fi

if ! command -v yt-dlp >/dev/null 2>&1; then
  echo "yt-dlp missing" >&2
  exit 1
fi

echo "ffmpeg version: $(ffmpeg -version | head -n 1)"
echo "yt-dlp version: $(yt-dlp --version)"

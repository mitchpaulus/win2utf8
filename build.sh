#!/usr/bin/env bash

set -euo pipefail

env \
  GOCACHE="${GOCACHE:-/tmp/go-build}" \
  GOOS=windows \
  GOARCH=amd64 \
  CGO_ENABLED=0 \
  go build -o win2utf8.exe

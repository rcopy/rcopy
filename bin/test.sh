#!/bin/sh
set -eu

export GOCACHE="${GOCACHE:-${TMPDIR:-/tmp}/rcopy-go-build-cache}"

cd "$(dirname "$0")/.."

go test ./... -count=1

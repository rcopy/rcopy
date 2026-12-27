#!/usr/bin/env bash
set -o errexit -o nounset

export GOCACHE="${GOCACHE:-${TMPDIR:-/tmp}/rcopy-go-build-cache}"

cd "$(dirname "$0")/.."

go build -o rcopy ./cmd/rcopy


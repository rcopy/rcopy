#!/bin/sh

cd "$(dirname "$0")/../cmd"

go run rcopy.go $@ | tee "../log"

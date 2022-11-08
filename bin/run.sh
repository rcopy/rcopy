#!/bin/sh
DIR=$(dirname "$0")

cd "$(dirname "$0")/../cmd"

go run $DIR/rcopy.go $@

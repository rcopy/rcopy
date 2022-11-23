#!/bin/sh
cd "$(dirname "$0")/.."

go test ./... -test.count=1 # test.count=1 to force to don't use cache

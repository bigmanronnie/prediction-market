#!/bin/bash
# Run all backend Go tests
export PATH="$HOME/.go/bin:$PATH"
cd "$(dirname "$0")/../backend"
go test -v -race -count=1 ./... 2>&1
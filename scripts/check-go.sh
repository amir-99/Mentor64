#!/bin/sh
set -eu
test -z "$(gofmt -l cmd db internal integration prompts content)"
go mod verify
packages="./cmd/... ./db ./prompts ./content ./internal/... ./integration"
go build ./cmd/... ./db ./prompts ./content ./internal/...
go vet -tags=integration $packages
staticcheck -tags=integration $packages
go test -count=1 -tags=integration -race $packages
go test -count=1 -tags=integration -coverpkg=./cmd/...,./db,./prompts,./content,./internal/... \
  -covermode=atomic -coverprofile=coverage.out $packages
go tool cover -func=coverage.out
awk -f scripts/coverage.awk coverage.out

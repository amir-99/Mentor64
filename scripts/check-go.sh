#!/bin/sh
set -eu
test -z "$(gofmt -l cmd db internal integration)"
go mod verify
packages="./cmd/... ./db ./internal/... ./integration"
go build ./cmd/... ./db ./internal/...
go vet -tags=integration $packages
staticcheck -tags=integration $packages
go test -count=1 -tags=integration -race $packages
go test -count=1 -tags=integration -coverpkg=./cmd/...,./db,./internal/... \
  -covermode=atomic -coverprofile=coverage.out $packages
go tool cover -func=coverage.out
awk -f scripts/coverage.awk coverage.out

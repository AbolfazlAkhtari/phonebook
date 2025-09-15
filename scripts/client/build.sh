#!/usr/bin/env bash

export $(grep -v '^#' .env | xargs)
go build -o builds/client cmd/client/main.go

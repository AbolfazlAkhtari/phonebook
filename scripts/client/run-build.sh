#!/usr/bin/env bash

export $(grep -v '^#' .env | xargs)
go build cmd/client/main.go
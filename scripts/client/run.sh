#!/usr/bin/env bash

export $(grep -v '^#' .env | xargs)
SERVER_URL=$1

go run cmd/client/main.go "$SERVER_URL"

#!/usr/bin/env bash

export $(grep -v '^#' .env | xargs)
docker compose -f docker/server/compose.yml up --build -d
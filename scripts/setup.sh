#!/usr/bin/env bash

export $(grep -v '^#' .env | xargs)
docker network create phonebook_network
docker compose -f docker/server/infra.yml up -d


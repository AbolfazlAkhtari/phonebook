#!/usr/bin/env bash

export $(grep -v '^#' .env | xargs)
SERVER_URL=$1

./builds/client "$SERVER_URL"
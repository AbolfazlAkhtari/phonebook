#!/usr/bin/env bash

export $(grep -v '^#' .env | xargs)
./builds/client
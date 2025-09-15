# Phonebook App
This project contains a Go-based application with Dockerized infrastructure.

This document explain how to run the application. 
If you are a developer aiming to extend this app, take a look at `develop.md` for more technical details

## Prerequisites
1. Copy .env.example and make .env : `cp .env.example .env`
2. Docker & Docker Compose

## Step-by-Step Guide to Run the app
### 1. Setup Infrastructure

Sets up the required infrastructure (Postgres DB for now) using Docker Compose:

```sh   
make phonebook-setup
```


### 2. Build the Application
Running the following command will run phone book server on `SERVER_PORT` of `.env`
```sh
make pbserver-build
```

### 3. Run the Application

if `./builds/client` is empty, generate the binary by running:
```sh
make pbclient-build
```

Now the phonebook can be interacted with using the client :

```bash
make pbclient ARGS="http://127.0.0.1:1234"
``` 

** replace 1234 with value of `SERVER_PORT` in `.env` **


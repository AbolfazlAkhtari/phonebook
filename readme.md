# Weather App
This project contains a Go-based application with Dockerized infrastructure.


## Prerequisites
1. Copy .env.example and make .env : `cp .env.example .env`
2. Docker & Docker Compose

## Available Commands
We use a `Makefile` to simplify common tasks. The scripts are located under `scripts/`.

## Step-by-Step Guide to Run the app
### 1. Setup Infrastructure

Sets up the required infrastructure (Postgres DB for now) using Docker Compose:

```sh   
make phonebook-setup
```


### 2. Build the Applications
  - ```sh
    make pbserver-build
    ```
  - ```sh
    make pbclient-build
    ```

Now the phonebook can be interacted with using :
`./pbclient http://127.0.0.1:1234` -> replace 1234 with value of `SERVER_PORT` in `.env`


# Phonebook App Technical Docs
This documents contains all technical details about this project

- ## Migrations
  - migrations are handled using go goose package
  - migrations run automatically on each run / build of server application
  - in order to create a new migration:
    - first install goose by running :  
    `go install github.com/pressly/goose/v3/cmd/goose@latest`
    - then you can create a migration by running:  
    `make migrate-create name=somename`
- ## Local Development
  - It is suggested to run both servers and client with local installation of go because it removes the build time
  - Local installation of go is required for this way
  - following commands will run the application using `go run`:
    - `pbserver-run` -> Server on port `SERVER_PORT` from .env
    - `pbclient-run` -> Run client cli
  - Important: By using this method, in order to connect to postgres you have to change the value of DB_URL from `...@postgres:5432...` to `...@localhost:5432...` 
  
    this is because `@postgres` is accessible when server runs inside a docker container (build process), but the server runs on your local host machine (no docker container) when using this method, so it does not know `@postgres` host and `@localhost:5432` is accessible instead.

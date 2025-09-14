# Phonebook App Technical Docs
This documents contains all technical details about this project

- ## Migrations
  - migrations are handled using go goose package
  - migrations run automatically on each run / build of server application
  - in order to create a new migration:
    - first install goose by running :  go install github.com/pressly/goose/v3/cmd/goose@latest
    - then you can create a migration by running:
```bash
make migrate-create name=somename
```
- ## Local Development
  - It is suggested to run both servers and client with local installation of go because it removes the build time
  - following commands will run the application using `go run`:
    - `pbserver-run` -> Server on port `SERVER_PORT` from .env
    - `pbclient-run` -> Run client cli
  - Important: In order to connect to postgres db from local go run you have to change the value of DB_URL from `...@postgres:5432...` to `...@localhost:5432...` 

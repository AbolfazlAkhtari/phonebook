.PHONY: weather-setup weather-run weather-build

phonebook-setup:
	@bash scripts/setup.sh

pbserver-run:
	@bash scripts/server/run.sh

pbclient-run:
	@bash scripts/client/run.sh

pbserver-build:
	@bash scripts/server/build.sh

pbclient-docs:
	@bash scripts/client/build.sh

migrate-create:
ifndef name
	$(error Please specify name, like: make migrate-create name=users)
endif
	goose -dir migrations create $(name) sql

migrate-up:
	@export $$(cat .env | xargs); \
	echo "Running migrations on $$DB_URL..."; \
	goose -dir migrations postgres "$$DB_URL" up
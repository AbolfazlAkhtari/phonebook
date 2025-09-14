phonebook-setup:
	@bash scripts/setup.sh

pbserver-run:
	@bash scripts/server/run.sh

pbclient-run:
	@bash scripts/client/run.sh $(ARGS)

pbclient:
	@bash scripts/client/run-build.sh $(ARGS)

pbserver-build:
	@bash scripts/server/build.sh

pbclient-build:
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
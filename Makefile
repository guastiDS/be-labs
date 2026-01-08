MODULE_NAME=$(shell grep ^module go.mod | cut -d " " -f2 | rev | cut -d "/" -f1 | rev)
MIG_PATH := ./internal/db/migrations
SEED_PATH := ./internal/db/seeds

.PHONY: lint
lint:
	@golangci-lint run

.PHONY: lint-fix 
lint-fix:
	@gofumpt -w .
	@golangci-lint run --fix

.PHONY: api
api:
	@go run cmd/api/main.go

.PHONY: build
build:	generate
	@go build -o ./bin/api ./cmd/api

.PHONY: grpc
grpc:
	@go run cmd/grpc/main.go

.PHONY: lambda
lambda:
	@go run cmd/lambda/main.go  

.PHONY: lambda-build
lambda-build:
	@rm -rf ./bin/$(MODULE_NAME).zip
	@CGO_ENABLED=1 go build -o ./bin/bootstrap ./cmd/lambda
	@zip -j ./bin/$(MODULE_NAME).zip ./bin/*
	@rm ./bin/bootstrap

.PHONY: docker-stop
docker-stop:
	@docker-compose -f ./build/package/docker-compose.yaml stop

.PHONY: docker
docker:
	@docker-compose -f ./build/docker-compose.yaml up

.PHONY: generate
generate: build-dep swagger
	@go generate ./...

.PHONY: test
test:
	@go test -coverpkg ./... -race -coverprofile coverage.out ./...

.PHONY: cover
cover: test
	@go tool cover -html=coverage.out

.PHONY: loadtest
loadtest:
	@API_BASE_URL="http://localhost:8080" K6_WEB_DASHBOARD=true K6_WEB_DASHBOARD_PERIOD=1s K6_WEB_DASHBOARD_OPEN=true k6 run loadtest/script.js

.PHONY: build-dep
build-dep:
	@go install github.com/golang/mock/mockgen@v1.5.0

.PHONY: hot
hot:
	@air	

.PHONY: swagger
swagger:
	@go run github.com/swaggo/swag/cmd/swag@v1.6.7 init -g cmd/api/main.go -o cmd/api/docs

.PHONY: optimize
optimize:
	@fieldalignment -fix ./... 

.PHONY: sync-repository
sync-repository:
	@git fetch --all
	@git merge template/main --allow-unrelated-histories

.PHONY: migration/create
# Usage: make migration/create name="create_database_foo" 
migration/create:
	echo "Creating a new SQL migration..."
	@goose -dir $(MIG_PATH) create $(name) sql

.PHONY: migration/status
migration/status:
	@echo "Checking migration status..."
	goose -dir $(MIG_PATH) postgres "$(DB_DSN)" status

.PHONY: migration/up
migration/up:
	@echo "Migrating up..."
	goose -allow-missing -dir $(MIG_PATH) postgres "$(DB_DSN)" up

.PHONY: migration/down
migration/down:
	@echo "Migrating down..."
	goose -dir $(MIG_PATH) postgres "$(DB_DSN)" down

.PHONY: seed/create
# Usage: make seed/create NAME="create_seed_foo" 
seed/create:
	@echo "Creating a new SQL seed migration..."
	goose -dir $(SEED_PATH) create $(NAME) sql

.PHONY: seed/up
seed/up:
	@echo "Running seed migration up..."
	goose -allow-missing -dir $(SEED_PATH) postgres "$(DB_DSN)" up

.PHONY: seed/down
seed/down:
	@echo "Running seed migration down..."
	goose -dir $(SEED_PATH) postgres "$(DB_DSN)" down

.PHONY: setup-hooks
setup-hooks:
	./scripts/setup-hooks.sh
	
.PHONY: gen/crud
# Usage: make gen/crud name="users" public=true
gen/crud:
	@node scripts/domainGen/index.mjs "$(name)" $(public)
	@make lint || true
	@echo "--- [ SUCCESS ] ---"
	@echo "CRUD files generated for $(name) in pkg/domain/$(name)/"
	@echo "Please check the files and make any necessary adjustments."

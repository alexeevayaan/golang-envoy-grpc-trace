DB_MIGRATE_URL = postgres://login:pass@localhost:5432/postgres?sslmode=disable
MIGRATE_PATH = ./migrations

up:
	docker compose up --build --force-recreate

down:
	docker compose down

migrate-install:
	go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@v4.18.1

migrate-create:
	@read -p "Name:" name; \
	migrate create -ext sql -dir "$(MIGRATE_PATH)" $$name

migrate-up:
	migrate -database "$(DB_MIGRATE_URL)" -path "$(MIGRATE_PATH)" up

migrate-down:
	migrate -database "$(DB_MIGRATE_URL)" -path "$(MIGRATE_PATH)" down -all

grpc-gen:
	mkdir -p ./gen/grpc/customer
	protoc \
	  --proto_path=api/proto \
	  --go_out=./gen/grpc/customer --go_opt=paths=source_relative \
	  --go-grpc_out=./gen/grpc/customer --go-grpc_opt=paths=source_relative \
	  customer.proto
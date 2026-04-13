.PHONY: build run migrate-up migrate-down seed test hash

build:
	go build -o bin/taskflow-api ./src/main.go

run:
	go run ./src/main.go

migrate-up:
	migrate -path migrations -database "$(DATABASE_URL)" up

migrate-down:
	migrate -path migrations -database "$(DATABASE_URL)" down

seed:
	migrate -path migrations -database "$(DATABASE_URL)" goto 4

test:
	go test ./...

# Generate bcrypt hash for seed data: make hash PASSWORD=password123
hash:
	go run ./src/cmd/genhash/main.go $(PASSWORD)

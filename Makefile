DB_URL=postgres://senizdegen:admin@localhost:5432/taskmanager?sslmode=disable

migrate-up:
	migrate -path migrations -database "$(DB_URL)" up

migrate-down:
	migrate -path migrations -database "$(DB_URL)" down 1

migrate-create:
	migrate create -ext sql -dir migrations -seq $(name)

run:
	go run ./cmd/api
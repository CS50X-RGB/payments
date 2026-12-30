.PHONE : migrate-up migrate-down migrate-version 

DB_URL := postgres://payments:payments_dev@localhost:5432/payments?sslmode=disable

migrate-up:
	migrate -path migrations -database "$(DB_URL)" up

migrate-down:
	migrate -path migrations -database "$(DB_URL)" down 1

migrate-version:
	migrate -path migrations -database "$(DB_URL)" version

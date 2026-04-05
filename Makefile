.PHONY: up down seed swagger test lint

# Запуск проекта
up:
	docker compose up -d --build

# Остановка проекта
down:
	docker compose down

# Заполнение бдшки начальными данными
seed:
	docker compose exec -T app /app/seed

# Генерация swagger документации
swagger:
	go generate ./cmd/app

# Запуск тестов
test:
	go test ./...

# Запуск линтера
lint:
	docker run --rm --platform linux/amd64 -v "$${PWD}:/app" -w /app golangci/golangci-lint:v2.8.0 golangci-lint run


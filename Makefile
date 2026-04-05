.PHONY: up seed swagger

# Запуск проекта
up:
	docker compose up -d --build

# Заполнение бдшки начальными данными
seed:
	docker compose exec -T app /app/seed

# Генерация swagger документации
swagger:
	go generate ./cmd/app

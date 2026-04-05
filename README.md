# Meeting room booking service

Сервис бронирования переговорных комнат с JWT-аутентификацией, расписаниями, предгенерацией слотов и Swagger-документацией.

### Запуск через Docker Compose

Запуск сервиса и зависимостей:

```bash
make up
```

Наполнение БД тестовыми данными:

```bash
make seed
```

После запуска доступны:

- API: `http://localhost:8080`
- Swagger UI: `http://localhost:8080/swagger/index.html`
- Lifecheck: `http://localhost:8080/_info`

Тестовые пользователи после `make seed`:

- `admin@aboba.com` / `admin322`
- `user@aboba.com` / `user228`

### Остановка

Остановка сервиса:

```bash
make down
```

## Структура проекта

```text
test-backend-MSGR04/
├── .github/
│   └── workflows/
│       └── classroom.yml
├── cmd/
│   ├── app/
│   │   └── main.go
│   └── seed/
│       └── main.go
├── docs/
│   ├── docs.go
│   ├── swagger.json
│   └── swagger.yaml
├── internal/
│   ├── adapters/
│   │   ├── auth/
│   │   │   ├── jwt/
│   │   │   │   ├── service.go
│   │   │   │   └── service_test.go
│   │   │   └── password/
│   │   │       ├── service.go
│   │   │       └── service_test.go
│   │   ├── clock/
│   │   │   └── system/
│   │   │       ├── clock.go
│   │   │       └── clock_test.go
│   │   ├── conference/
│   │   │   └── mock/
│   │   │       ├── client.go
│   │   │       └── client_test.go
│   │   ├── http/
│   │   │   ├── middleware/
│   │   │   │   ├── auth.go
│   │   │   │   └── auth_test.go
│   │   │   └── rest/
│   │   │       ├── errors.go
│   │   │       ├── handlers_auth.go
│   │   │       ├── handlers_bookings.go
│   │   │       ├── handlers_info.go
│   │   │       ├── handlers_rooms.go
│   │   │       ├── handlers_schedules.go
│   │   │       ├── handlers_slots.go
│   │   │       ├── mappers.go
│   │   │       ├── request_models.go
│   │   │       ├── response_models.go
│   │   │       ├── router.go
│   │   │       ├── router_test.go
│   │   │       └── server.go
│   │   └── storage/
│   │       ├── memory/
│   │       │   ├── store.go
│   │       │   └── store_test.go
│   │       └── postgres/
│   │           ├── client.go
│   │           ├── migrator.go
│   │           ├── seeder.go
│   │           ├── store.go
│   │           └── store_test.go
│   ├── app/
│   │   ├── config.go
│   │   ├── config_test.go
│   │   ├── container.go
│   │   ├── container_test.go
│   │   └── seed.go
│   ├── core/
│   │   ├── auth/
│   │   │   ├── models.go
│   │   │   ├── ports.go
│   │   │   ├── service.go
│   │   │   └── service_test.go
│   │   ├── booking/
│   │   │   ├── models.go
│   │   │   ├── ports.go
│   │   │   ├── service.go
│   │   │   └── service_test.go
│   │   ├── room/
│   │   │   ├── models.go
│   │   │   ├── ports.go
│   │   │   ├── service.go
│   │   │   └── service_test.go
│   │   ├── schedule/
│   │   │   ├── models.go
│   │   │   ├── ports.go
│   │   │   ├── service.go
│   │   │   └── service_test.go
│   │   ├── shared/
│   │   │   ├── clock.go
│   │   │   ├── errors.go
│   │   │   ├── pagination.go
│   │   │   └── roles.go
│   │   └── slot/
│   │       ├── models.go
│   │       ├── ports.go
│   │       ├── service.go
│   │       └── service_test.go
│   └── testutil/
│       └── clock.go
├── migrations/
│   └── 001_init.sql
├── tests/
│   └── e2e/
│       └── booking_flow_test.go
├── .dockerignore
├── .golangci.yaml
├── api.yaml
├── docker-compose.yaml
├── Dockerfile
├── go.mod
├── go.sum
├── INSTRUCTIONS.md
├── Makefile
├── README.md
└── TASK.md
```

## Архитектура

Проект построен на принципах **Hexagonal Architecture (Ports & Adapters)** и **SOLID**.

### Принципы архитектуры

1. **Разделение на слои:**

   Бизнес-логика находится в `internal/core`, внешние интеграции и транспортный слой вынесены в `internal/adapters`, а сборка зависимостей реализована в `internal/app`.

2. **Dependency Inversion:**

   Core-слой определяет интерфейсы в `ports.go`, а конкретные реализации находятся в адаптерах. Например, `internal/core/booking/ports.go` задает контракты, а `internal/adapters/storage/postgres/store.go` и `internal/adapters/storage/memory/store.go` их реализуют.

3. **Чистые доменные модели:**

   Доменные модели находятся в `internal/core/*/models.go` и не содержат `json`- или `db`-тегов. Маппинг в HTTP DTO выполняется в `internal/adapters/http/rest/mappers.go`, а работа с SQL-моделью скрыта внутри Postgres-адаптера.

### Бизнес-правила

- Один слот может быть занят только одной активной бронью.
- Слоты одной переговорки не должны пересекаться по времени.
- Если для переговорки нет расписания, слоты для неё не создаются — такая переговорка считается всегда недоступной для бронирования.
- Все даты и время хранятся и передаются в UTC.
- Администратор не может создавать брони — бронирование доступно только роли user.
- Отмена брони является идемпотентной операцией: повторный вызов на уже отменённой брони не является ошибкой и возвращает 200 с актуальным состоянием брони.
- В 99.9% случаев пользователи запрашивают для бронирования доступные слоты в пределах ближайших 7 дней от текущей даты.
- Нельзя создать бронь на слот, временной интервал которого находится в прошлом — такой запрос возвращает ошибку 400.
- Список броней текущего пользователя (`/bookings/my`) возвращает только брони на будущие слоты; брони на уже прошедшие слоты в ответ не включаются.

## Middleware

Реализован middleware для JWT-аутентификации HTTP-запросов в `internal/adapters/http/middleware/auth.go`.

Middleware делает следующее:

- читает заголовок `Authorization`
- ожидает формат `Bearer <token>`
- валидирует JWT через `TokenParser`
- извлекает `user_id` и `role`
- кладёт пользователя в `context`
- возвращает `401 UNAUTHORIZED`, если токен отсутствует или невалиден

Middleware применяется ко всем защищённым эндпоинтам автоматически при сборке роутера в `internal/adapters/http/rest/router.go`.

## API

Сервис предоставляет следующие эндпоинты:

- `GET /_info`
- `POST /register`
- `POST /login`
- `POST /dummyLogin`
- `GET /rooms/list`
- `POST /rooms/create`
- `POST /rooms/{roomId}/schedule/create`
- `GET /rooms/{roomId}/slots/list`
- `POST /bookings/create`
- `GET /bookings/list`
- `GET /bookings/my`
- `POST /bookings/{bookingId}/cancel`
- `GET /swagger/index.html`
- `GET /`

Полная спецификация API доступна в `api.yaml`.

## Тестирование

### Интеграционные тесты

Реализованы HTTP- и E2E-тесты:

1. **TestRouter_InfoEndpoint** в `internal/adapters/http/rest/router_test.go`  
   Проверяет, что `GET /_info` возвращает `200 OK`.

2. **TestRouter_RegisterAndLoginFlow** в `internal/adapters/http/rest/router_test.go`  
   Проверяет сценарий регистрации пользователя и последующего логина через HTTP API.

3. **TestRouter_UnauthorizedRoomsList** в `internal/adapters/http/rest/router_test.go`  
   Проверяет, что доступ к защищённому эндпоинту без токена завершается `401`.

4. **TestBookingCreationFlow** в `tests/e2e/booking_flow_test.go`  
   Полный E2E-сценарий: `dummyLogin(admin)` -> создание переговорки -> создание расписания -> получение слотов -> создание брони пользователем.

5. **TestBookingCancelFlow** в `tests/e2e/booking_flow_test.go`  
   E2E-сценарий создания и последующей отмены брони через HTTP API.

Помимо этого проект покрыт unit-тестами для core-сервисов, middleware, JWT, password-адаптера и storage-адаптеров.

### Запуск тестов

Полный запуск тестов:

```bash
make test
```

Команда выполняет:

```bash
go test ./...
```

### Тестирование через Postman

Сервис можно протестировать вручную через Postman для проверки всех эндпоинтов и бизнес-логики.

**Типичный сценарий тестирования:**

1. **Проверка доступности сервиса:**
   - `GET /_info`
   - Проверка: сервис отвечает `200 OK`

2. **Получение тестового токена администратора:**
   - `POST /dummyLogin`
   - Проверка: возвращается JWT с ролью `admin`

3. **Получение тестового токена пользователя:**
   - `POST /dummyLogin`
   - Проверка: возвращается JWT с ролью `user`

4. **Регистрация нового пользователя:**
   - `POST /register`
   - Проверка: пользователь создаётся, возвращается его профиль

5. **Логин пользователя:**
   - `POST /login`
   - Проверка: по email и password возвращается JWT

6. **Создание переговорки:**
   - `POST /rooms/create`
   - Проверка: переговорка создаётся, доступна в `GET /rooms/list`

7. **Создание расписания:**
   - `POST /rooms/{roomId}/schedule/create`
   - Проверка: расписание создаётся для выбранной переговорки

8. **Получение доступных слотов:**
   - `GET /rooms/{roomId}/slots/list?date=YYYY-MM-DD`
   - Проверка: возвращается список доступных слотов на выбранную дату

9. **Создание брони:**
   - `POST /bookings/create`
   - Проверка: бронь создаётся для пользователя из JWT, слот становится недоступен

10. **Проверка пользовательских броней:**
    - `GET /bookings/my`
    - Проверка: возвращаются только будущие брони текущего пользователя

11. **Проверка списка всех броней:**
    - `GET /bookings/list`
    - Проверка: эндпоинт доступен только администратору и поддерживает пагинацию

12. **Отмена брони:**
    - `POST /bookings/{bookingId}/cancel`
    - Проверка: статус меняется на `cancelled`, повторный запрос остаётся идемпотентным

13. **Попытка создать бронь администратором:**
    - `POST /bookings/create`
    - Проверка: возвращается ошибка доступа

14. **Попытка создать бронь на прошедший слот:**
    - `POST /bookings/create`
    - Проверка: возвращается ошибка `400`

**Примеры запросов:**

- **Получить тестовый токен:** `POST /dummyLogin`

  ```json
  {
    "role": "user"
  }
  ```

- **Зарегистрировать пользователя:** `POST /register`

  ```json
  {
    "email": "tester@example.com",
    "password": "secret123",
    "role": "user"
  }
  ```

- **Создать переговорку:** `POST /rooms/create`

  ```json
  {
    "name": "Blue Room",
    "description": "Main meeting room",
    "capacity": 8
  }
  ```

- **Создать расписание:** `POST /rooms/{roomId}/schedule/create`

  ```json
  {
    "daysOfWeek": [1, 2, 3, 4, 5],
    "startTime": "02:00",
    "endTime": "17:00"
  }
  ```

- **Создать бронь:** `POST /bookings/create`

  ```json
  {
    "slotId": "slot-uuid",
    "createConferenceLink": true
  }
  ```

- **Получить свои брони:** `GET /bookings/my`

Все эндпоинты протестированы и работают согласно спецификации OpenAPI.

## Conference Link (Реализация 2 доп задания и принятые решения)

В `POST /bookings/create` поддерживается опциональный параметр `createConferenceLink`.

Если он передан как `true`, сервис:

1. получает слот для бронирования
2. вызывает внешний `Conference Service`
3. получает ссылку на конференцию
4. сохраняет ссылку вместе с созданной бронью

Реальный внешний сервис не используется. Вместо него реализован mock-адаптер в `internal/adapters/conference/mock/client.go`, который имитирует успешное создание ссылки.

### Поведение при сбоях

Какие решения были приняты:

- если `createConferenceLink=false`, то внешний сервис не вызывается
- если внешний сервис недоступен или возвращает ошибку, бронь не создаётся и клиент получает ошибку `conference provider error`
- если внешний сервис успешно вернул ссылку, но сохранение брони в БД завершилось ошибкой, то запрос считается неуспешным и мы возвращаем ошибку БД клиенту

Такое поведение делает операцию предсказуемой:

- без успешного ответа внешнего сервиса бронь не создаётся
- при ошибке сохранения не возникает “успешной” брони без записи в БД

## Линтер

Проект использует `golangci-lint` для проверки качества кода.

### Конфигурация

Конфигурация находится в `.golangci.yaml` в корне проекта.

Используются следующие проверки:

- **errcheck** - проверка обработки ошибок
- **gocritic** - дополнительные замечания по качеству кода
- **govet** - базовый статический анализ Go
- **ineffassign** - поиск бесполезных присваиваний
- **misspell** - поиск опечаток
- **revive** - стиль и базовые правила качества кода
- **staticcheck** - расширенный статический анализ
- **unused** - поиск неиспользуемого кода
- **gofmt** - проверка форматирования как formatter

Даннаая конфигурация исключает сгенерированные Swagger-файлы в `docs/` и использует только практичные проверки.

### Запуск линтера

```bash
make lint
```

`make lint` запускает `golangci-lint` в Docker, поэтому локальная установка линтера не требуется.

## Makefile

Доступные команды:

```bash
make up       # Запустить сервисы через Docker Compose
make down     # Остановить сервисы
make seed     # Заполнить БД тестовыми данными
make swagger  # Сгенерировать Swagger-документацию
make test     # Запустить все Go-тесты
make lint     # Запустить линтер

```

## База данных

Используется PostgreSQL 16. Миграции применяются автоматически при запуске приложения.

Схема БД:

- `users` - пользователи, пароль, роль, дата создания
- `rooms` - переговорные комнаты
- `schedules` - недельные расписания переговорок
- `slots` - 30-минутные слоты для бронирования
- `bookings` - брони пользователей

Миграции находятся в `migrations/001_init.sql`.

## Дополнительные задания

Выполнены следующие дополнительные задания:

- реализованы `POST /register` и `POST /login`
- добавлен `Makefile` с командами запуска, остановки, наполнения БД, тестов, Swagger и линтера
- реализовано опциональное создание conference link при бронировании через mock внешнего сервиса
- реализована Swagger-документация и кодогенерация через `swaggo/swag`
- добавлена конфигурация линтера `.golangci.yaml`
- настроен запуск линтера через Docker без локальной установки `golangci-lint`

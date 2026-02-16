# Subscription Aggregator

Сервис для учёта подписок и расчёта суммарной стоимости за период. Реализован в архитектуре DDD.

## Возможности

- **CRUDL по подпискам**: создание, чтение, обновление, удаление и список с фильтрами
- **Суммарная стоимость за период** с фильтрацией по пользователю и названию сервиса
- PostgreSQL, миграции, конфигурация через `.env` и `config.yaml`
- Swagger-документация API
- Запуск через Docker Compose

## Требования

- Go 1.22+
- PostgreSQL 15 (или запуск через Docker Compose)

## Конфигурация

### Переменные окружения (`.env`)

```env
DB_USER=postgres
DB_PASSWORD=postgres
DB_HOST=localhost
DB_PORT=5433
DB_NAME=subscriptions
APP_PORT=8080
```

### YAML (`config.yaml`)

Опционально. Если файл есть, значения переопределяют переменные окружения:

```yaml
server:
  port: "8080"

database:
  host: "localhost"
  port: "5433"
  user: "postgres"
  password: "postgres"
  name: "subscriptions"
```

## Запуск

### Локально

1. Поднять PostgreSQL (или использовать существующий).
2. Создать `.env` с параметрами подключения к БД.
3. Запустить приложение:

```bash
go run ./cmd/subscriptions
```

Миграции выполняются при старте автоматически.

### Docker Compose

```bash
docker compose up --build
```

- API: **http://localhost:8080**
- Swagger UI: **http://localhost:8080/swagger/index.html**
- Health: **http://localhost:8080/health**

Порт можно изменить через `APP_PORT` в `.env`.

## API

| Метод | Путь | Описание |
|-------|------|----------|
| POST | `/subscriptions` | Создать подписку |
| GET | `/subscriptions` | Список подписок (limit, offset, user_id, service_name) |
| GET | `/subscriptions/total` | Суммарная стоимость за период (start_date, end_date, user_id, service_name) |
| GET | `/subscriptions/{id}` | Подписка по ID |
| PUT | `/subscriptions/{id}` | Обновить подписку |
| DELETE | `/subscriptions/{id}` | Удалить подписку |

Даты в запросах — формат **MM-YYYY** (месяц и год). Стоимость — целые рубли.

### Пример создания подписки

```json
POST /subscriptions
Content-Type: application/json

{
  "service_name": "Yandex Plus",
  "price": 400,
  "user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
  "start_date": "07-2025"
}
```

Опционально можно указать `end_date` в том же формате.

### Пример расчёта суммы за период

```
GET /subscriptions/total?start_date=01-2025&end_date=12-2025&user_id=60601fee-2bf1-4721-ae6f-7636e79a0cba
```

## Swagger

Интерактивная документация:

- **UI:** http://localhost:8080/swagger/index.html
- **Спецификация (JSON):** http://localhost:8080/swagger/doc.json

После изменения аннотаций в коде перегенерировать docs:

```bash
go run github.com/swaggo/swag/cmd/swag@latest init -g cmd/subscriptions/main.go --parseInternal -d . -o docs
```

## Структура проекта (DDD)

```
cmd/subscriptions/     # Точка входа, сборка
internal/
  config/             # Загрузка .env и config.yaml
  domain/             # Сущности, порты (интерфейс репозитория)
  repository/postgres/ # Реализация репозитория
  usecase/            # Сценарии (CRUDL, расчёт суммы)
  transport/http/     # HTTP-обработчики, роутер, Swagger
pkg/
  migrate/            # Запуск SQL-миграций
  postgres/           # Подключение к БД
migrations/           # SQL-миграции (up/down)
docs/                 # Сгенерированная Swagger-документация
config.yaml           # Пример конфигурации
```

## Сборка

```bash
go build -o subscriptions ./cmd/subscriptions
```

# WebHook Collector

Сервис для отладки веб-хуков: создаёт уникальные URL, принимает HTTP-запросы любым методом и сохраняет метод, путь, заголовки, тело, IP и время в PostgreSQL. История доступна через API.

Стек: Go 1.26, Echo v4, PostgreSQL.

## Запуск

Нужны Go 1.26+, Docker Compose и [Goose](https://github.com/pressly/goose) для миграций. Команды выполняются из корня проекта.

```bash
# Запустить БД и дождаться готовности
docker compose up -d --wait postgres

# Применить миграции
goose -dir migrations postgres "host=localhost port=5433 user=hookcatcher password=hookcatcher dbname=hookcatcher sslmode=disable" up

# Запустить сервис
HC_DB_PORT=5433 go run .
```

Сервер доступен по адресу `http://localhost:8080`. PostgreSQL в Compose использует порт `5433`, поэтому при запуске задан `HC_DB_PORT`.

## Конфигурация

Настройки читаются из [config.json](config.json) и переопределяются переменными окружения:

| Переменная | Назначение |
|---|---|
| `HC_CONFIG_FILE` | Путь к конфигу (по умолчанию `config.json`) |
| `HC_PORT` | Порт HTTP-сервера |
| `HC_BASE_URL` | Публичный адрес для URL каналов (по умолчанию `http://localhost:<port>`) |
| `HC_DB_HOST`, `HC_DB_PORT` | Адрес PostgreSQL |
| `HC_DB_NAME`, `HC_DB_USER`, `HC_DB_PASSWORD` | База данных и учётные данные |

## API

| Метод | Путь | Назначение |
|---|---|---|
| `POST` | `/api/v1/hooks` | Создать канал, получить `id` и `url` |
| `ANY` | `/wh/{id}` | Сохранить входящий запрос |
| `GET` | `/api/v1/hooks/{id}/requests` | Получить историю канала |

Пример (нужны `curl` и `jq`):

```bash
ID=$(curl -s -X POST http://localhost:8080/api/v1/hooks | jq -r .id)
curl -X POST "http://localhost:8080/wh/$ID" \
  -H "Content-Type: application/json" \
  -d '{"event":"test"}'
curl -s "http://localhost:8080/api/v1/hooks/$ID/requests" | jq
```

## Структура и проверки

Основные слои: `controller` → `service` → `repository`. Доменная модель находится в `entity`, модели API — в `model`, конфигурация — в `config`, подключение к БД — в `conn`, миграции — в `migrations`. Зависимости собираются в `main.go`.

```bash
go test ./...
go vet ./...
```

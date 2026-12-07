# Task Catalog API V2

REST API на Go для управления пользователями, категориями и задачами. Проект является продолжением [Task Catalog API](https://github.com/JawharVal/task-catalog-api), разработанного в первом семестре.

## Возможности

- Создание и просмотр пользователей и категорий.
- Создание, просмотр, изменение статуса и удаление задач.
- Фильтрация задач по статусу и пользователей по имени.
- Отправка и получение событий задач через Kafka, подсчёт полученных событий.
- Повторные попытки при временных ошибках Kafka, тестирование и профилирование.

## Технологии

Go 1.26.3, `net/http`, PostgreSQL 16 (`database/sql`, `lib/pq`), Apache Kafka и Confluent REST Proxy 7.7.1, Docker Compose, `testing`, `httptest`, `pprof`.

## Архитектура и структура проекта

HTTP-обработчики принимают запросы и передают их сервисному слою. Сервис выполняет бизнес-логику, работает с PostgreSQL через репозитории и публикует события в Kafka через REST Proxy. Consumer получает события и обновляет счётчики.

```text
task-catalog-api-v2/
├── cmd/server/         # Запуск приложения
├── internal/
│   ├── events/         # События и счётчики
│   ├── generic/        # Обобщённая фильтрация
│   ├── handler/        # HTTP-обработчики
│   ├── kafka/          # Producer и consumer
│   ├── model/          # Модели данных
│   ├── repository/     # Работа с PostgreSQL
│   ├── retry/          # Повторные попытки
│   └── service/        # Бизнес-логика и Functional Options
├── migrations/         # SQL-схема
├── scripts/            # Запуск, демонстрация, профилирование
├── docker-compose.yml
├── go.mod
└── go.sum
```

## Установка и запуск

Необходимы Go 1.26.3, Git, Docker Desktop с Docker Compose и PowerShell.

```powershell
git clone https://github.com/JawharVal/task-catalog-api-v2.git
cd task-catalog-api-v2
```

Запустите Docker Desktop, затем выполните в PowerShell:

```powershell
$env:CGO_ENABLED = "0"
$env:HTTP_ADDR = "127.0.0.1:18080"
powershell -ExecutionPolicy Bypass -File .\scripts\start.ps1
```

Скрипт запускает контейнеры, проверяет готовность PostgreSQL и Kafka, загружает зависимости и запускает сервер. Миграция базы применяется автоматически.

| Компонент | Адрес |
|---|---|
| HTTP API | `http://127.0.0.1:18080` |
| PostgreSQL | `127.0.0.1:5433` |
| Kafka REST Proxy | `http://127.0.0.1:8082` |
| Kafka (в сети Docker) | `kafka:29092` |

Настройки можно изменить через переменные `HTTP_ADDR`, `DATABASE_URL` и `KAFKA_REST_URL`. По умолчанию сервер использует порт 8080; в примерах выбран 18080, соответствующий `scripts/demo.ps1`. Учётные данные PostgreSQL в Docker Compose предназначены для локальной разработки.

### Демонстрация

Не закрывая сервер, откройте второй терминал в корне проекта:

```powershell
powershell -ExecutionPolicy Bypass -File .\scripts\demo.ps1
```

Скрипт проверяет создание пользователя, категории и задачи, изменение статуса, фильтрацию, удаление задачи и получение трёх типов событий Kafka.

Для остановки сервера нажмите Ctrl+C, затем выполните `docker compose down` (данные в томах сохраняются).

## REST API

Формат данных — JSON. Статусы задач: `new`, `in_progress`, `done`.

| Метод | Путь | Назначение |
|---|---|---|
| POST | `/users` | Создать пользователя |
| GET | `/users` | Список пользователей (`?name=...`) |
| GET | `/users/{id}` | Получить пользователя |
| POST | `/categories` | Создать категорию |
| GET | `/categories` | Список категорий |
| POST | `/tasks` | Создать задачу |
| GET | `/tasks` | Список задач (`?status=done`) |
| GET | `/tasks/{id}` | Получить задачу |
| PATCH | `/tasks/{id}/status` | Изменить статус |
| DELETE | `/tasks/{id}` | Удалить задачу |
| GET | `/events/stats` | Счётчики событий Kafka |

## Реализация второго семестра

| Тема | Реализация | Код |
|---|---|---|
| Дженерики | `Filter[T]` для задач и пользователей; тесты для `int`, `string`, `model.Task` | [generic](internal/generic) |
| Паттерны | Functional Options: `WithPublisher`, `WithRetryPolicy` | [service](internal/service) |
| Повторные попытки | До трёх попыток при временных ошибках, задержки 200 и 400 мс, логирование ошибок | [retry](internal/retry) |
| Kafka | Producer, consumer, topic и consumer group | [kafka](internal/kafka) |
| Синхронизация | `sync.Mutex` защищает общие счётчики, при чтении возвращается копия map | [events](internal/events) |
| Профилирование | CPU- и memory-профили под воспроизводимой нагрузкой | [handler_test.go](internal/handler/handler_test.go) |

## Kafka

- Topic: `task-events` (3 партиции).
- Consumer group: `task-catalog-grade3`.
- Ключ сообщения — ID задачи, значение — JSON.
- Типы событий: `task.created`, `task.status_changed`, `task.deleted`.

Producer отправляет события после успешных операций с задачами. Consumer подписывается на топик через REST Proxy и обновляет счётчики. При временной ошибке или исчезновении consumer-сессии выполняются ограниченные повторные попытки.

```powershell
Invoke-RestMethod http://127.0.0.1:18080/events/stats
docker compose exec -T kafka kafka-consumer-groups --bootstrap-server kafka:29092 --describe --group task-catalog-grade3
```

Счётчики хранятся в памяти процесса, offset фиксируется автоматически. Гарантированная доставка событий при длительном отказе Kafka не предусмотрена: после исчерпания попыток ошибка записывается в журнал.

## Тестирование

```powershell
$env:CGO_ENABLED = "0"
go test ./... -short -count=1
go vet ./...
```

Проверка гонок данных в Docker (без установки GCC на Windows):

```powershell
docker run --rm --mount "type=bind,source=$($PWD.Path),target=/app" -w /app -e CGO_ENABLED=1 golang:1.26.3 go test -race ./... -short -count=1
```

## Профилирование

```powershell
powershell -ExecutionPolicy Bypass -File .\scripts\profiles.ps1
```

Тест `TestProfileWorkload` выполняет 10 000 запросов `GET /tasks?status=done` к HTTP-обработчику с фиксированным набором из 500 задач в памяти. SQL-запросы и работа Kafka в эту нагрузку не входят.

Профили `cpu.prof`, `memory.prof` и тестовый файл `handler.test.exe` сохраняются в локальной папке `profiles/`. Скрипт также выводит результаты анализа через `go tool pprof`.

При проверке, демонстрация с PostgreSQL и Kafka и модульные тесты прошли успешно; race detector в Docker не обнаружил гонок в выполненных тестах. Получены оба профиля.

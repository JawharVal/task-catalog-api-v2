# Task Catalog API

REST API на Go для управления пользователями, категориями и задачами.

## Стек

- Go
- Chi
- PostgreSQL
- Docker
- net/http
- database/sql

## Функциональность

Сервис позволяет:

- создавать пользователей;
- получать список пользователей;
- получать пользователя по ID;
- создавать категории;
- получать список категорий;
- создавать задачи;
- получать список задач;
- получать задачу по ID;
- обновлять статус задачи;
- удалять задачу.

## Структура проекта

```text
task-catalog-api/
├── cmd/
│   └── server/
│       └── main.go
├── internal/
│   ├── config/
│   ├── handler/
│   │   ├── dto.go
│   │   └── handler.go
│   ├── model/
│   │   ├── category.go
│   │   ├── task.go
│   │   └── user.go
│   ├── repository/
│   │   ├── interfaces.go
│   │   └── postgres.go
│   └── service/
│       ├── service.go
│       └── service_test.go
├── migrations/
│   └── init.sql
├── docker-compose.yml
├── go.mod
├── go.sum
└── README.md
```

## Запуск базы данных

```powershell
docker compose up -d
```

## Применение миграции

```powershell
Get-Content .\migrations\init.sql | docker exec -i task_catalog_db psql -U postgres -d task_catalog
```

Если таблицы уже созданы, PostgreSQL может вывести ошибку о том, что таблица уже существует. В этом случае можно продолжить работу.

## Запуск сервера

```powershell
go run ./cmd/server
```

Сервер запускается по адресу:

```text
http://localhost:8080
```

В проекте используется подключение к PostgreSQL на порту `5433`:

```go
dsn := "postgres://postgres:postgres@localhost:5433/task_catalog?sslmode=disable"
```

## Эндпоинты

### Users

```text
POST /users
GET /users
GET /users/{id}
```

### Categories

```text
POST /categories
GET /categories
```

### Tasks

```text
POST /tasks
GET /tasks
GET /tasks/{id}
PATCH /tasks/{id}/status
DELETE /tasks/{id}
```

## Примеры запросов

### Создание пользователя

```powershell
curl.exe -X POST http://localhost:8080/users `
  -H "Content-Type: application/json" `
  -d "{\"name\":\"Ali\",\"email\":\"ali@example.com\"}"
```

### Получение пользователей

```powershell
curl.exe http://localhost:8080/users
```

### Получение пользователя по ID

```powershell
curl.exe http://localhost:8080/users/1
```

### Создание категории

```powershell
curl.exe -X POST http://localhost:8080/categories `
  -H "Content-Type: application/json" `
  -d "{\"name\":\"Study\"}"
```

### Получение категорий

```powershell
curl.exe http://localhost:8080/categories
```

### Создание задачи

```powershell
curl.exe -X POST http://localhost:8080/tasks `
  -H "Content-Type: application/json" `
  -d "{\"title\":\"Learn Go\",\"description\":\"Finish practice project\",\"user_id\":1,\"category_id\":1}"
```

### Получение задач

```powershell
curl.exe http://localhost:8080/tasks
```

### Получение задачи по ID

```powershell
curl.exe http://localhost:8080/tasks/1
```

### Обновление статуса задачи

```powershell
curl.exe -X PATCH http://localhost:8080/tasks/1/status `
  -H "Content-Type: application/json" `
  -d "{\"status\":\"done\"}"
```

Допустимые значения статуса:

```text
new
in_progress
done
```

### Удаление задачи

```powershell
curl.exe -X DELETE http://localhost:8080/tasks/1
```

## Тестирование через Postman

Эндпоинты также можно проверить через Postman.

Для запросов `POST` и `PATCH` нужно выбрать:

```text
Body → raw → JSON
```

Пример тела запроса для создания задачи:

```json
{
  "title": "Learn Go",
  "description": "Finish practice project",
  "user_id": 1,
  "category_id": 1
}
```

## Тесты

Запуск тестов:

```powershell
go test ./... -cover
```

результата:

```text
ok      task-catalog-api/internal/service       coverage: 72.4% of statements
```

Покрытие юнит-тестами сделано для сервисного слоя, где находится основная бизнес-логика и валидация входных данных.

## Реализованные требования

- есть инструкция по запуску проекта;
- есть примеры запросов;
- реализовано около 10 эндпоинтов;
- корректно используются HTTP-коды ответа;
- входные данные валидируются;
- используется внедрение зависимостей через интерфейсы;
- SQL-запросы параметризованы, SQL-инъекции исключены;
- ошибки возвращаются клиенту и логируются;
- сервер не использует `panic` и `recover` для обычной обработки ошибок;
- реализован graceful shutdown через `server.Shutdown()`;
- сервер запускается в отдельной goroutine;
- добавлены unit-тесты сервисного слоя.
- Асинхронность - используется goroutine для запуска HTTP-сервера.
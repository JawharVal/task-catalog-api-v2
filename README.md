# Task Catalog API

REST API для управления пользователями, категориями и задачами на языке Go. Проект продолжает разработку сервиса первого семестра: сохраняет работу с PostgreSQL и добавляет обобщённые функции, Functional Options, повторные попытки, обмен событиями через Apache Kafka, синхронизацию общих данных и профилирование.

## Возможности

- Создание и просмотр пользователей и категорий.
- Создание, просмотр, изменение статуса и удаление задач.
- Фильтрация задач по статусу и пользователей по имени.
- Публикация и получение событий жизненного цикла задач через Kafka.
- Счётчики полученных событий, доступные через HTTP API.
- Повторные попытки при временных ошибках Kafka.
- Модульные тесты, проверка гонок данных и воспроизводимое профилирование.

## Технологии

| Компонент | Технология |
|---|---|
| Язык | Go 1.26.3 |
| HTTP API | `net/http`, JSON |
| База данных | PostgreSQL 16, `database/sql`, `github.com/lib/pq` |
| Брокер сообщений | Apache Kafka (Confluent 7.7.1) |
| Взаимодействие с Kafka | Confluent Kafka REST Proxy v2, HTTP-клиент Go |
| Окружение | Docker Compose |
| Тестирование | `testing`, `httptest`, Go race detector |
| Профилирование | `go tool pprof` |

## Архитектура

```mermaid
flowchart LR
    A[HTTP client] --> B[HTTP handlers]
    B --> C[Service]
    C --> D[Repository]
    D --> E[(PostgreSQL)]
    C --> F[Kafka producer + retry]
    F --> G[REST Proxy]
    G --> H[(Kafka: task-events)]
    H --> G
    G --> I[Kafka consumer]
    I --> J[Event counters + Mutex]
    J --> K[GET /events/stats]
```

HTTP-обработчики принимают запросы, проверяют формат данных и вызывают сервисный слой. Сервис содержит бизнес-логику и обращается к репозиториям через интерфейсы. PostgreSQL хранит основные данные. После успешного создания задачи, изменения статуса или удаления сервис публикует событие в Kafka. Consumer получает события и обновляет общие счётчики.

### Структура проекта

```text
task-catalog-api/
├── cmd/server/           # Точка входа, запуск HTTP и Kafka consumer
├── internal/
│   ├── events/           # События и потокобезопасные счётчики
│   ├── generic/          # Обобщённая фильтрация
│   ├── handler/          # HTTP-обработчики и DTO
│   ├── kafka/            # Producer и consumer через REST Proxy
│   ├── model/            # Модели предметной области
│   ├── repository/       # Интерфейсы и PostgreSQL-репозиторий
│   ├── retry/            # Политика повторных попыток
│   └── service/          # Бизнес-логика и Functional Options
├── migrations/           # SQL-схема и её применение
├── scripts/              # Запуск, демонстрация и профилирование
├── docker-compose.yml
├── go.mod
├── go.sum
└── README.md
```

## Запуск

Требуются Go 1.26.3, Docker Desktop (с Linux-контейнерами и Docker Compose), Git и PowerShell для выполнения вспомогательных скриптов.

```powershell
git clone https://github.com/JawharVal/task-catalog-api.git
cd task-catalog-api
```

Если изменения второго семестра опубликованы в отдельной ветке `semester-2`, выполните `git switch semester-2`.

### Windows: запуск через скрипт

Запустите Docker Desktop. В первом терминале PowerShell из корня проекта:

```powershell
$env:CGO_ENABLED = "0"
$env:HTTP_ADDR = "127.0.0.1:18080"
powershell -ExecutionPolicy Bypass -File .\scripts\start.ps1
```

Скрипт запускает контейнеры, ожидает готовности Kafka и PostgreSQL, загружает зависимости и запускает приложение. Миграция применяется при старте. Оставьте терминал открытым.

| Компонент | Адрес |
|---|---|
| HTTP API (при настройке выше) | `http://127.0.0.1:18080` |
| PostgreSQL | `127.0.0.1:5433` |
| Kafka REST Proxy | `http://127.0.0.1:8082` |
| Kafka внутри Docker-сети | `kafka:29092` |

В другом терминале проверьте доступность API:

```powershell
Invoke-RestMethod http://127.0.0.1:18080/events/stats
```

### Ручной запуск

```powershell
docker compose up -d
docker compose ps
Invoke-RestMethod http://127.0.0.1:8082/topics
go mod download
$env:HTTP_ADDR = "127.0.0.1:18080"
go run ./cmd/server
```

Перед запуском Go убедитесь, что PostgreSQL готов принимать подключения, а REST Proxy возвращает тему `task-events`. Скрипт `start.ps1` выполняет эти проверки автоматически.

### Конфигурация

| Переменная окружения | Значение по умолчанию |
|---|---|
| `HTTP_ADDR` | `127.0.0.1:8080` |
| `DATABASE_URL` | `postgres://postgres:postgres@localhost:5433/task_catalog?sslmode=disable` |
| `KAFKA_REST_URL` | `http://127.0.0.1:8082` |

Значения PostgreSQL предназначены только для локального учебного окружения. Не используйте такие учётные данные в публичном развёртывании.

Если порт 8080 занят, используйте 18080, как в примерах. При изменении адреса API проверьте также `$base` в `scripts/demo.ps1`.

Для завершения работы нажмите Ctrl+C в терминале сервера, затем выполните `docker compose down`. Данные сохраняются в Docker volumes. Команда `docker compose down -v` удаляет тома с данными, поэтому для обычной остановки она не нужна.

## REST API

Все тела запросов и ответов с данными используют JSON. Допустимые статусы задач: `new`, `in_progress`, `done`.

| Метод | Путь | Назначение |
|---|---|---|
| POST | `/users` | Создать пользователя |
| GET | `/users` | Получить пользователей; фильтр `?name=...` |
| GET | `/users/{id}` | Получить пользователя по ID |
| POST | `/categories` | Создать категорию |
| GET | `/categories` | Получить категории |
| POST | `/tasks` | Создать задачу |
| GET | `/tasks` | Получить задачи; фильтр `?status=done` |
| GET | `/tasks/{id}` | Получить задачу по ID |
| PATCH | `/tasks/{id}/status` | Изменить статус |
| DELETE | `/tasks/{id}` | Удалить задачу |
| GET | `/events/stats` | Получить счётчики событий Kafka |

### Пример работы (PowerShell)

```powershell
$base = 'http://127.0.0.1:18080'
$tag = [guid]::NewGuid().ToString('N').Substring(0,8)
$user = Invoke-RestMethod "$base/users" -Method Post `
    -ContentType 'application/json' `
    -Body (@{name='Иван'; email="ivan-$tag@example.com"} | ConvertTo-Json)

$category = Invoke-RestMethod "$base/categories" -Method Post `
    -ContentType 'application/json' `
    -Body (@{name="Учёба $tag"} | ConvertTo-Json)

$task = Invoke-RestMethod "$base/tasks" -Method Post `
    -ContentType 'application/json' `
    -Body (@{title='Подготовить отчёт'; description='Go API';
        user_id=$user.id; category_id=$category.id} | ConvertTo-Json)

Invoke-RestMethod "$base/tasks/$($task.id)/status" -Method Patch `
    -ContentType 'application/json' -Body '{"status":"done"}'

Invoke-RestMethod "$base/tasks?status=done"
Invoke-RestMethod "$base/users?name=Иван"
Invoke-RestMethod "$base/tasks/$($task.id)" -Method Delete
Start-Sleep -Seconds 3
Invoke-RestMethod "$base/events/stats"
```

### Автоматическая демонстрация

Во втором терминале проверьте, что `$base` в `scripts/demo.ps1` соответствует адресу сервера (`http://127.0.0.1:18080` в приведённом примере), затем выполните:

```powershell
powershell -ExecutionPolicy Bypass -File .\scripts\demo.ps1
```

Скрипт создаёт пользователя, категорию и задачу, изменяет статус, проверяет фильтры, удаляет задачу и ожидает увеличения счётчиков всех трёх типов событий.

Ожидаемое сообщение:

```text
Demo passed: CRUD, generic filters and Kafka counters.
```

## Реализация второго семестра

| Тема | Реализация | Исходный код |
|---|---|---|
| Дженерики | `Filter[T]`: фильтрация пользователей и задач; тесты для `int`, `string`, `model.Task` | [internal/generic](internal/generic) |
| Паттерны | Functional Options: `WithPublisher`, `WithRetryPolicy` | [internal/service](internal/service) |
| Повторные попытки | Ограниченное число попыток, экспоненциальная задержка, классификация ошибок | [internal/retry](internal/retry), [internal/kafka](internal/kafka) |
| Kafka | Producer, consumer, topic и consumer group | [internal/kafka](internal/kafka) |
| Модель памяти и синхронизация | `sync.Mutex`, защищённая map и копирование при чтении, конкурентный тест | [internal/events](internal/events) |
| Профилирование | CPU и memory profiles под фиксированной нагрузкой | [handler_test.go](internal/handler/handler_test.go), [profiles.ps1](scripts/profiles.ps1) |

### Дженерики

Функция `Filter[T]` принимает срез элементов произвольного типа и предикат `func(T) bool`, возвращая элементы, удовлетворяющие условию. Один алгоритм используется для разных моделей без дублирования кода.

### Functional Options

Конструктор `NewService` принимает репозитории и набор необязательных параметров `Option`. Функции `WithPublisher` и `WithRetryPolicy` позволяют настроить отправку событий и политику повторных попыток без изменения основной сигнатуры конструктора.

### Повторные попытки

`retry.Policy.Do` выполняет операцию до заданного числа попыток. Для producer установлены три попытки, с задержками 200 и 400 мс между ними. Повторяются только ошибки, классифицированные как временные. Ожидание учитывает отмену контекста. После исчерпания попыток ошибка публикации записывается в журнал.

## Kafka

- Topic: `task-events` (3 партиции, replication factor 1 в локальном окружении).
- Consumer group: `task-catalog-grade3`.
- Ключ сообщения: ID задачи в строковом представлении.
- Формат значения: JSON.

| Тип события | Когда публикуется |
|---|---|
| `task.created` | После создания задачи |
| `task.status_changed` | После изменения статуса |
| `task.deleted` | После удаления задачи |

Пример значения сообщения:

```json
{
  "task_id": 1,
  "kind": "task.status_changed",
  "status": "done",
  "occurred_at": "2026-12-07T12:00:00Z"
}
```

Go-клиент отправляет события через HTTP-интерфейс Confluent REST Proxy; сообщения хранятся в реальном брокере Kafka. Consumer создаёт экземпляр в consumer group, подписывается на тему и опрашивает REST Proxy. Используется автоматическая фиксация offset. При временной ошибке или исчезновении экземпляра (`40403`) выполняются ограниченные повторные попытки открытия сессии (до трёх попыток). При исчерпании попыток необходимо перезапустить сервис после устранения ошибки.

Счётчики хранятся в памяти процесса. `sync.Mutex` защищает операции записи и чтения; `Snapshot` возвращает копию map, чтобы HTTP-обработчик не обращался к изменяемым данным без блокировки.

Проверить сообщения напрямую в Kafka можно отдельным консольным consumer:

```powershell
docker compose exec -T kafka kafka-console-consumer --bootstrap-server kafka:29092 --topic task-events --from-beginning --timeout-ms 10000
```

Эта команда читает доступные сообщения и завершается по тайм-ауту при отсутствии новых.

## Тестирование

Из корня проекта:

```powershell
go test ./... -short -count=1
go vet ./...
```

Тесты покрывают обобщённую фильтрацию, бизнес-логику, HTTP-фильтрацию, синхронизацию счётчиков, retry и HTTP-взаимодействие с Kafka REST Proxy, включая повторное создание отсутствующей consumer-сессии. Флаг `-short` пропускает отдельную нагрузочную проверку.

### Race detector

На Windows для `go test -race` нужен CGO и совместимый компилятор C. Вместо установки GCC можно выполнить проверку в официальном Linux-образе Go:

```powershell
docker run --rm --mount "type=bind,source=$($PWD.Path),target=/app" -w /app -e CGO_ENABLED=1 golang:1.26.3 go test -race ./... -short -count=1
```

При наличии поддерживаемого компилятора C на хосте возможен обычный запуск:

```powershell
$env:CGO_ENABLED = "1"
go test -race ./... -short -count=1
```

Если GCC на Windows отсутствует, используйте Docker-вариант. Сообщение `cgo: C compiler "gcc" not found` означает ошибку окружения, а не обнаруженную гонку.

## Профилирование

```powershell
powershell -ExecutionPolicy Bypass -File .\scripts\profiles.ps1
```

Скрипт запускает `TestProfileWorkload`: 10 000 запросов `GET /tasks?status=done` к реальному HTTP-обработчику с детерминированным репозиторием из 500 задач в памяти. Это позволяет воспроизводить нагрузку независимо от состояния PostgreSQL. Профилирование не измеряет время выполнения SQL-запросов или работу Kafka.

Результаты сохраняются локально в `profiles/`:

- `cpu.prof` — профиль CPU;
- `memory.prof` — профиль выделений памяти;
- `handler.test.exe` — тестовый исполняемый файл для анализа профилей.

Повторный анализ:

```powershell
go tool pprof -top .\profiles\handler.test.exe .\profiles\cpu.prof
go tool pprof -top -alloc_space .\profiles\handler.test.exe .\profiles\memory.prof
```

### Результаты проверок

При локальном запуске 7 декабря 2026 г. прошла демонстрация REST API с PostgreSQL и Kafka, включая получение всех трёх типов событий. Модульные тесты прошли в Windows, а проверка `-race` — в Docker с Go 1.26.3 (гонок данных в выполненных тестах не обнаружено). `go vet` не вывел диагностических сообщений.

Нагрузочный тест на Windows завершился за 2,69 с. По CPU-профилю суммарные сэмплы составили 3,45 с; `encoding/json.appendCompact` занял 12,17% собственных сэмплов, а `encoding/json.structEncoder.encode` — 49,57% накопленных. По memory-профилю (`alloc_space`) суммарно выделено 1013,74 МБ: `Filter` — 43,20%, `bytes.growSlice` — 38,57%. Это накопленный объём выделений за весь тест, а не пиковое потребление оперативной памяти. Результаты зависят от окружения и могут отличаться при повторном запуске.



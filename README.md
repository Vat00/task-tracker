# Task Tracker API

REST API модуля трекера задач для медицинской информационной системы (тестовое задание MEDODS).

**Стек:** Go, Gin, PostgreSQL 16, Swagger.

## Быстрый старт (Docker)

```bash
docker compose up --build
```

API: http://localhost:8080/api/v1  
Swagger UI: http://localhost:8080/swagger/index.html

## Локальный запуск без Docker

1. Поднимите PostgreSQL 16 и создайте БД `tasktracker`.
2. Установите переменные окружения (или используйте значения по умолчанию):

```bash
set DATABASE_URL=postgres://tracker:tracker@localhost:5432/tasktracker?sslmode=disable
set SERVER_ADDRESS=:8080
```

3. Запустите сервер:

```bash
go run ./cmd/server
```

## Swagger

Swagger UI доступен по адресу `/swagger/index.html`.

Для перегенерации документации после изменения аннотаций:

```bash
go install github.com/swaggo/swag/cmd/swag@latest
swag init -g cmd/server/main.go -o docs
```

## Аутентификация

Для простоты используется заголовок `X-User-Id` (UUID). Все задачи привязаны к пользователю.

Пример UUID для тестов: `550e8400-e29b-41d4-a716-446655440000`

## API

| Метод | Путь | Описание |
|-------|------|----------|
| POST | `/api/v1/tasks` | Создать задачу |
| GET | `/api/v1/tasks?start_date=&end_date=&status=` | Список экземпляров за период |
| GET | `/api/v1/tasks/:id` | Получить задачу |
| PUT | `/api/v1/tasks/:id` | Обновить задачу |
| DELETE | `/api/v1/tasks/:id` | Удалить задачу |
| PATCH | `/api/v1/tasks/:id/occurrences/:date` | Изменить статус экземпляра |
| DELETE | `/api/v1/tasks/:id/occurrences/:date` | Отменить экземпляр |
| POST | `/api/v1/tasks/:id/occurrences/:date/exception` | Исключение (перенос/отмена) |
| POST | `/api/v1/tasks/:id/tags` | Добавить тег |
| DELETE | `/api/v1/tasks/:id/tags/:tagId` | Удалить тег (не системный) |
| GET | `/api/v1/tags` | Список тегов |

### Статусы экземпляров

- `pending` — ожидает выполнения
- `completed` — выполнено
- `cancelled` — отменено

### Типы периодичности (`recurrence_type`)

- `none` — одиночная задача (обязателен `scheduled_date`)
- `daily` — каждый n-й день (`recurrence_interval`, по умолчанию 1)
- `monthly` — число месяца (`recurrence_month_day`, 1–31)
- `specific_dates` — конкретные даты (`recurrence_specific_dates`)
- `even_odd` — чётные/нечётные дни (`recurrence_even_odd`: `even` или `odd`)

### Примеры запросов

**Одиночная задача:**

```bash
curl -X POST http://localhost:8080/api/v1/tasks \
  -H "Content-Type: application/json" \
  -H "X-User-Id: 550e8400-e29b-41d4-a716-446655440000" \
  -d "{\"title\":\"Обход пациентов\",\"description\":\"Утренний обход\",\"recurrence_type\":\"none\",\"scheduled_date\":\"2026-06-25\"}"
```

**Ежедневная задача:**

```bash
curl -X POST http://localhost:8080/api/v1/tasks \
  -H "Content-Type: application/json" \
  -H "X-User-Id: 550e8400-e29b-41d4-a716-446655440000" \
  -d "{\"title\":\"Обзвон\",\"recurrence_type\":\"daily\",\"recurrence_interval\":1,\"recurrence_start_date\":\"2026-06-01\"}"
```

**Список за период:**

```bash
curl "http://localhost:8080/api/v1/tasks?start_date=2026-06-01&end_date=2026-06-30" \
  -H "X-User-Id: 550e8400-e29b-41d4-a716-446655440000"
```

**Отметить выполненным:**

```bash
curl -X PATCH http://localhost:8080/api/v1/tasks/{task_id}/occurrences/2026-06-25 \
  -H "Content-Type: application/json" \
  -d "{\"status\":\"completed\"}"
```

## Архитектура

```
cmd/server/          — точка входа
internal/
  config/            — конфигурация
  database/          — подключение, миграции, seed тегов
  handler/           — HTTP handlers
  model/             — доменные модели
  repository/        — работа с БД
  router/            — маршруты
  service/           — бизнес-логика, генерация повторений
docs/                — Swagger
```

### Повторяющиеся задачи

- **Правило** хранится в таблице `tasks` (тип, интервал, даты).
- **Экземпляры** для запрошенного периода генерируются на лету (виртуальные).
- При изменении статуса создаётся запись в `task_occurrences` (материализация).
- Это решает проблему «бесконечности» и независимого состояния каждого дня.

### Системные теги

При старте создаются: `отчетность`, `операции`, `звонок`. Их нельзя удалить или изменить. Связь системного тега с задачей тоже нельзя удалить.

## Допущения (не описаны явно в ТЗ)

1. **Пользователи** — нет полноценной авторизации; идентификация через заголовок `X-User-Id`.
2. **Одиночные задачи** — дата выполнения передаётся как `scheduled_date` при создании.
3. **Список задач** — возвращает экземпляры (occurrences) за период, а не сырые записи tasks.
4. **Виртуальные экземпляры** — имеют `is_virtual: true` и пустой `id` до первого изменения статуса.
5. **Исключения (бонус)** — перенос меняет `scheduled_date` экземпляра; отмена через статус `cancelled`.
6. **Ежемесячные задачи** — если в месяце нет указанного числа (например, 31 февраля), дата пропускается.

## LLM

История работы с LLM — в файле [HISTORY.md](./HISTORY.md).

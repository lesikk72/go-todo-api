# Go Todo API

Простой REST API для управления задачами (Todo) на Go с чистой архитектурой.

## 🏗 Архитектура (слои)

```
HTTP (Gin) → Handler → Service → Repository → PostgreSQL
```

- **Handler** — принимает HTTP-запросы, валидирует входные данные, формирует ответ
- **Service** — бизнес-логика (пока тонкий слой, но расширяется)
- **Repository** — работа с БД через чистый `database/sql`
- **Config** — загрузка конфигурации из переменных окружения

## 🚀 Запуск

### Локально (нужен PostgreSQL)
```bash
# 1. Установи зависимости
go mod download

# 2. Создай БД и примени миграцию
psql -d postgres -f migrations/001_init.sql

# 3. Запусти
export DATABASE_URL="postgres://user:pass@localhost:5432/todo?sslmode=disable"
go run ./cmd/api
```

### Через Docker
```bash
docker-compose up --build
```

## 📡 API Endpoints

| Method | Endpoint | Описание |
|--------|----------|----------|
| POST | /api/v1/todos | Создать задачу |
| GET | /api/v1/todos | Список задач |
| GET | /api/v1/todos/:id | Получить задачу |
| PUT | /api/v1/todos/:id | Обновить задачу |
| DELETE | /api/v1/todos/:id | Удалить задачу |

## 🧪 Тесты
```bash
go test -v ./...
```

## 💡 Что можно рассказать на собесе

1. **Graceful shutdown** — сервер корректно завершает работу по сигналу SIGINT/SIGTERM, успевая обработать текущие запросы (context.WithTimeout 5s)
2. **Middleware** — кастомный логгер с замером latency, встроенный recovery от паник
3. **Валидация** — через теги `binding` в структурах (gin + validator)
4. **SQL-инъекции** — используются prepared statements ($1, $2), нет конкатенации строк
5. **Чистая архитектура** — слои изолированы, можно легко заменить БД или фреймворк
6. **COALESCE в UPDATE** — позволяет делать PATCH-обновление (обновляются только переданные поля)

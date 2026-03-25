# Fullstack (пункты 1–3)

Внутри:

- `backend/` — REST API на Go для управления устройствами (PostgreSQL, миграции при старте, тесты).
- `frontend/` — SPA на TypeScript (React) для просмотра/поиска/фильтра/CRUD.
- `sql/` — решения задания 3 (SQL запросы + индексы/оптимизация).

## Быстрый старт

### Backend

Требования: Go 1.22+ и PostgreSQL 14+.

Переменные окружения:

- `DATABASE_URL` — строка подключения, например:
  - `postgres://postgres:postgres@localhost:5432/devices?sslmode=disable`
- `HTTP_ADDR` — адрес сервера (по умолчанию `:8080`)

Запуск:

```bash
cd backend
go run ./cmd/api
```

### Frontend

Требования: Node.js 20+.

Переменные окружения (файл `frontend/.env`):

- `VITE_API_BASE_URL=http://localhost:8080`

Запуск:

```bash
cd frontend
npm install
npm run dev
```


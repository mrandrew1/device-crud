# структура каталога

Кратко: **где что лежит** в этой папке (тестовое задание).

## Корень

| Путь | Назначение |
|------|------------|
| [Junior Full Stack - test tasks - wave 1.txt](Junior%20Full%20Stack%20-%20test%20tasks%20-%20wave%201.txt) | Полный текст заданий (backend, frontend, SQL, п.4, опционально комплексное) |
| [README.md](README.md) | Этот файл — обзор структуры |
| [fullstack/](fullstack/) | Реализация **пунктов 1–3,5**: Go API + PostgreSQL, React SPA, SQL-ответы, Docker |
| [task4/](task4/) | Материалы по **п.4** (разбор фрагментов Go и TypeScript) |
| [исходное/](исходное/) | Копии исходных файлов с заданием и фрагментами (как было до правок) |

## `fullstack/` — полноценный мини-проект

| Путь | Назначение |
|------|------------|
| [fullstack/README.md](fullstack/README.md) | Как запускать backend и frontend локально |
| [fullstack/docker-compose.yml](fullstack/docker-compose.yml) | Postgres + backend + frontend (сборка из Dockerfile’ов) |
| [fullstack/backend/](fullstack/backend/) | REST API на Go (`cmd/api`, `internal/httpapi`, `service`, `store`, миграции) |
| [fullstack/frontend/](fullstack/frontend/) | SPA на React + TypeScript + Vite |
| [fullstack/sql/](fullstack/sql/) | Задание 3: примеры запросов и заметки по индексам/оптимизации |

## `task4/` — отладка и разбор кода (п.4)

| Файл | Назначение |
|------|------------|
| `task4-fragment-go-wave-1.go` | Фрагмент на Go с комментариями «что не так» |
| `task4-fragment-go-wave-1-resolved.go` | Исправленный вариант того же сценария |
| `task4-fragment-ts-wave-1.ts` | Фрагмент на TypeScript с комментариями |
| `task4-fragment-ts-wave-1-resolved.ts` | Исправленный вариант |

## `исходное/` — архив копий

Те же артефакты **до** переноса/доработок: текст ТЗ и оригинальные фрагменты п.4.


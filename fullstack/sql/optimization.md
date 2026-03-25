# Индексы и оптимизация

## Рекомендуемые индексы

### Для `configs` (подсчёт configs по устройству)

```sql
CREATE INDEX IF NOT EXISTS configs_device_id_idx ON configs (device_id);
```

### Для `logs` (последние N по устройству)

```sql
CREATE INDEX IF NOT EXISTS logs_device_time_idx ON logs (device_id, created_at DESC);
```

## Идеи ускорения «тяжёлых» запросов (в общем виде)

- Сужать выборку до join/агрегаций: сначала отфильтровать по `device_id`, `created_at`, `is_active`, затем join.
- Избегать `SELECT *`: выбирать только нужные поля.
- Проверять план: `EXPLAIN (ANALYZE, BUFFERS)` и смотреть, где seq scan и где узкие места.
- LIKE/ILIKE по подстроке: при необходимости использовать `pg_trgm` + GIN индекс по `hostname`.

Пример для поиска по hostname:

```sql
CREATE EXTENSION IF NOT EXISTS pg_trgm;
CREATE INDEX IF NOT EXISTS devices_hostname_trgm_idx
  ON devices USING gin (hostname gin_trgm_ops);
```


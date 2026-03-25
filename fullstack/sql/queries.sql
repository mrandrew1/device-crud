-- 1) Список активных устройств с количеством связанных configs
-- (LEFT JOIN, чтобы устройства без configs тоже попали в результат)
SELECT
  d.id,
  d.hostname,
  COUNT(c.id) AS configs_count
FROM devices d
LEFT JOIN configs c ON c.device_id = d.id
WHERE d.is_active = true
GROUP BY d.id, d.hostname
ORDER BY d.hostname;

-- 2) Последние N записей из logs для конкретного устройства
-- Параметры: $1 = device_id, $2 = N
SELECT
  l.id,
  l.device_id,
  l.message,
  l.created_at
FROM logs l
WHERE l.device_id = $1
ORDER BY l.created_at DESC
LIMIT $2;


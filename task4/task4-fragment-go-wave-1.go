package main

import (
	"context"
	"database/sql"
	"fmt"
	_ "github.com/lib/pq"
	"net/http"
	"time"
)

// ВНИМАНИЕ: в этом фрагменте есть несколько ошибок и плохих практик.
// Кандидату нужно:
// 1) Найти и описать проблемы.
// 2) Предложить, как переписать код лучше.

// Глобальный *sql.DB: усложняет тестирование, скрывает зависимости; при конкурентном доступе к «инициализации»
// сам по себе безопасен, но паттерн init+global часто приводит к неявному состоянию и к игнорированию ошибок открытия.
var db *sql.DB

func initDB() {
	// sql.Open не устанавливает реальное соединение — ошибка здесь часто nil, а реальные проблемы всплывают позже.
	// Результат sql.Open нужно проверять; после Open обычно делают Ping с таймаутом.
	db, _ = sql.Open("postgres", "host=localhost user=app dbname=devices sslmode=disable")
	// Нет проверки доступности соединения и таймаута
}

// Device простая модель устройства
type Device struct {
	ID       int64
	Hostname string
	IP       string
}

// handler получает устройство по id и пишет в лог таблицу audit_log
func deviceHandler(w http.ResponseWriter, r *http.Request) {
	// Лучше r.Context(): при обрыве клиента запрос отменится; context.Background() с запросом не связан.
	ctx := context.Background()

	idStr := r.URL.Query().Get("id")
	if idStr == "" {
		http.Error(w, "missing id", http.StatusBadRequest)
		return
	}

	// Горутина «в фоне» без sync с ответом: ответ клиенту может уйти раньше; при утечке/панике внутри — неконтролируемо.
	// Нет отмены по ctx, нет recover, нет wait-group — типичная анти-паттерна для HTTP-хендлера без явной задачи.
	// time.Sleep в проде в горутине без смысла — блокирует воркер навсегда на 5 с × число запросов (утечка по смыслу нагрузки).
	go func() {
		time.Sleep(5 * time.Second)
		fmt.Println("long debug operation finished")
	}()

	// КРИТИЧНО: конкатенация idStr в SQL — SQL-инъекция; даже «числовой» id из query подставлять нельзя без параметров / валидации.
	query := "SELECT id, hostname, ip FROM devices WHERE id = " + idStr
	row := db.QueryRowContext(ctx, query)

	var d Device
	err := row.Scan(&d.ID, &d.Hostname, &d.IP)
	if err != nil {
		// Не различается sql.ErrNoRows (логично 404) от обрыва сети, таймаута, битой схемы (500) — все «db error».
		http.Error(w, "db error", http.StatusInternalServerError)
		return
	}

	// Ошибка ExecContext игнорируется: аудит мог не записаться, а клиент получит 200 — несогласованность и потеря наблюдаемости.
	db.ExecContext(ctx, "INSERT INTO audit_log(device_id, ts, action) VALUES ($1, now(), 'view')", d.ID)

	// Перед телом ответа стоит явно выставить Content-Type (например text/plain или application/json).
	w.WriteHeader(http.StatusOK)
	// w.Write может вернуть ошибку — её обычно логируют (ответ уже частично ушёл).
	w.Write([]byte(fmt.Sprintf("Device: %s (%s)", d.Hostname, d.IP)))
}

func main() {
	initDB()
	http.HandleFunc("/device", deviceHandler)
	// ListenAndServe возвращает ошибку всегда при остановке — её нужно обработать/залогировать; сейчас игнор.
	// Нет graceful shutdown (ListenAndServe + context), процесс нельзя корректно завершить под SIGTERM.
	http.ListenAndServe(":8080", nil)
}

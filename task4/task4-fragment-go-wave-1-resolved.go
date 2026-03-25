// Исправленный вариант task4-fragment-go-wave-1.go: та же идея (GET /device?id=…,
// выборка устройства и запись в audit_log), без исходных уязвимостей и анти-паттернов.
package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os/signal"
	"strconv"
	"syscall"
	"time"
)

const (
	dbMaxOpenConns        = 25
	dbMaxIdleConns        = 5
	dbConnMaxLifetime     = 5 * time.Minute
	dbPingTimeout         = 5 * time.Second
	httpHandlerTimeout    = 10 * time.Second
	httpReadHdrTimeout    = 5 * time.Second
	serverShutdownTimeout = 10 * time.Second
	defaultListenAddr     = ":8080"
	idParseBase           = 10
	idParseBitSize        = 64
)

type Device struct {
	ID       int64
	Hostname string
	IP       string
}

func openDB(ctx context.Context, dsn string) (*sql.DB, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("sql open: %w", err)
	}
	db.SetMaxOpenConns(dbMaxOpenConns)
	db.SetMaxIdleConns(dbMaxIdleConns)
	db.SetConnMaxLifetime(dbConnMaxLifetime)

	pingCtx, cancel := context.WithTimeout(ctx, dbPingTimeout)
	defer cancel()
	if err := db.PingContext(pingCtx); err != nil {
		closeErr := db.Close()
		return nil, errors.Join(
			fmt.Errorf("postgres ping: %w", err),
			closeErr,
		)
	}
	return db, nil
}

func deviceHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), httpHandlerTimeout)
		defer cancel()

		idStr := r.URL.Query().Get("id")
		if idStr == "" {
			http.Error(w, "missing id", http.StatusBadRequest)
			return
		}
		id, err := strconv.ParseInt(idStr, idParseBase, idParseBitSize)
		if err != nil || id <= 0 {
			http.Error(w, "invalid id", http.StatusBadRequest)
			return
		}

		const q = `SELECT id, hostname, ip FROM devices WHERE id = $1`
		row := db.QueryRowContext(ctx, q, id)

		var d Device
		if err := row.Scan(&d.ID, &d.Hostname, &d.IP); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				http.Error(w, "not found", http.StatusNotFound)
				return
			}
			log.Printf("device scan: %v", err)
			http.Error(w, "db error", http.StatusInternalServerError)
			return
		}

		_, err = db.ExecContext(ctx,
			`INSERT INTO audit_log(device_id, ts, action) VALUES ($1, now(), 'view')`,
			d.ID,
		)
		if err != nil {
			log.Printf("audit insert: %v", err)
			http.Error(w, "audit failed", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		if _, err := w.Write([]byte(fmt.Sprintf("Device: %s (%s)", d.Hostname, d.IP))); err != nil {
			log.Printf("write response: %v", err)
		}
	}
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	const dsn = "host=localhost user=app dbname=devices sslmode=disable"
	db, err := openDB(ctx, dsn)
	if err != nil {
		log.Fatalf("db: %v", err)
	}
	defer db.Close()

	mux := http.NewServeMux()
	mux.HandleFunc("/device", deviceHandler(db))

	srv := &http.Server{
		Addr:              defaultListenAddr,
		Handler:           mux,
		ReadHeaderTimeout: httpReadHdrTimeout,
	}

	go func() {
		log.Printf("listening on %s", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("listen: %v", err)
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), serverShutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("shutdown: %v", err)
	}
}

package store

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"fullstack/backend/internal/service"
)

type Store struct {
	db *pgxpool.Pool
}

func New(db *pgxpool.Pool) *Store {
	return &Store{db: db}
}

func (s *Store) CreateDevice(ctx context.Context, d service.StoreDeviceCreate) (service.StoreDevice, error) {
	const q = `
INSERT INTO devices (id, hostname, ip, location, is_active)
VALUES ($1, $2, $3::inet, $4, $5)
RETURNING id, hostname, ip::text, location, is_active, created_at;
`
	id := uuid.New()
	var out service.StoreDevice
	err := s.db.QueryRow(ctx, q, id, d.Hostname, d.IP, d.Location, d.IsActive).
		Scan(&out.ID, &out.Hostname, &out.IP, &out.Location, &out.IsActive, &out.CreatedAt)
	if err != nil {
		return service.StoreDevice{}, mapPgErr(err)
	}
	return out, nil
}

func (s *Store) GetDevice(ctx context.Context, id uuid.UUID) (service.StoreDevice, error) {
	const q = `
SELECT id, hostname, ip::text, location, is_active, created_at
FROM devices
WHERE id = $1 AND is_deleted = false;
`
	var out service.StoreDevice
	err := s.db.QueryRow(ctx, q, id).Scan(&out.ID, &out.Hostname, &out.IP, &out.Location, &out.IsActive, &out.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return service.StoreDevice{}, service.ErrStoreNotFound
	}
	if err != nil {
		return service.StoreDevice{}, mapPgErr(err)
	}
	return out, nil
}

func (s *Store) UpdateDevice(ctx context.Context, id uuid.UUID, upd service.StoreDeviceUpdate) (service.StoreDevice, error) {
	const q = `
UPDATE devices
SET hostname = $2,
    ip = $3::inet,
    location = $4,
    is_active = COALESCE($5, is_active),
    updated_at = now()
WHERE id = $1 AND is_deleted = false
RETURNING id, hostname, ip::text, location, is_active, created_at;
`
	var out service.StoreDevice
	err := s.db.QueryRow(ctx, q, id, upd.Hostname, upd.IP, upd.Location, upd.IsActive).
		Scan(&out.ID, &out.Hostname, &out.IP, &out.Location, &out.IsActive, &out.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return service.StoreDevice{}, service.ErrStoreNotFound
	}
	if err != nil {
		return service.StoreDevice{}, mapPgErr(err)
	}
	return out, nil
}

func (s *Store) SetDeviceIsActive(ctx context.Context, id uuid.UUID, isActive bool) (service.StoreDevice, error) {
	const q = `
UPDATE devices
SET is_active = $2,
    updated_at = now()
WHERE id = $1 AND is_deleted = false
RETURNING id, hostname, ip::text, location, is_active, created_at;
`
	var out service.StoreDevice
	err := s.db.QueryRow(ctx, q, id, isActive).
		Scan(&out.ID, &out.Hostname, &out.IP, &out.Location, &out.IsActive, &out.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return service.StoreDevice{}, service.ErrStoreNotFound
	}
	if err != nil {
		return service.StoreDevice{}, mapPgErr(err)
	}
	return out, nil
}

func (s *Store) SoftDeleteDevice(ctx context.Context, id uuid.UUID) error {
	const q = `
UPDATE devices
SET is_deleted = true,
    deleted_at = now(),
    updated_at = now()
WHERE id = $1 AND is_deleted = false;
`
	ct, err := s.db.Exec(ctx, q, id)
	if err != nil {
		return mapPgErr(err)
	}
	if ct.RowsAffected() == 0 {
		// Idempotent delete: if already deleted or not found, return not found for simplicity.
		return service.ErrStoreNotFound
	}
	return nil
}

func (s *Store) ListDevices(ctx context.Context, qy service.StoreDeviceListQuery) ([]service.StoreDevice, error) {
	var (
		sb    strings.Builder
		args  []any
		where []string
	)

	sb.WriteString(`
SELECT id, hostname, ip::text, location, is_active, created_at
FROM devices
`)

	where = append(where, "is_deleted = false")
	if qy.IsActive != nil {
		args = append(args, *qy.IsActive)
		where = append(where, fmt.Sprintf("is_active = $%d", len(args)))
	}
	if qy.Search != "" {
		args = append(args, "%"+qy.Search+"%")
		where = append(where, fmt.Sprintf("hostname ILIKE $%d", len(args)))
	}

	sb.WriteString("WHERE ")
	sb.WriteString(strings.Join(where, " AND "))
	sb.WriteString("\nORDER BY created_at DESC;")

	rows, err := s.db.Query(ctx, sb.String(), args...)
	if err != nil {
		return nil, mapPgErr(err)
	}
	defer rows.Close()

	var out []service.StoreDevice
	for rows.Next() {
		var d service.StoreDevice
		if err := rows.Scan(&d.ID, &d.Hostname, &d.IP, &d.Location, &d.IsActive, &d.CreatedAt); err != nil {
			return nil, mapPgErr(err)
		}
		out = append(out, d)
	}
	if err := rows.Err(); err != nil {
		return nil, mapPgErr(err)
	}
	return out, nil
}

func mapPgErr(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		// unique_violation
		if pgErr.Code == "23505" {
			return service.ErrStoreConflict
		}
		// invalid_text_representation etc.
		if pgErr.Code == "22P02" {
			return service.ErrStoreBadInput
		}
	}
	return err
}


package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
)

type memStore struct {
	created StoreDeviceCreate
}

func (m *memStore) CreateDevice(_ context.Context, d StoreDeviceCreate) (StoreDevice, error) {
	m.created = d
	return StoreDevice{
		ID:        uuid.MustParse("11111111-1111-1111-1111-111111111111"),
		Hostname:  d.Hostname,
		IP:        d.IP,
		Location:  d.Location,
		IsActive:  d.IsActive,
		CreatedAt: time.Unix(1700000000, 0).UTC(),
	}, nil
}
func (m *memStore) GetDevice(context.Context, uuid.UUID) (StoreDevice, error) { return StoreDevice{}, ErrStoreNotFound }
func (m *memStore) UpdateDevice(context.Context, uuid.UUID, StoreDeviceUpdate) (StoreDevice, error) {
	return StoreDevice{}, ErrStoreNotFound
}
func (m *memStore) SoftDeleteDevice(context.Context, uuid.UUID) error { return ErrStoreNotFound }
func (m *memStore) SetDeviceIsActive(context.Context, uuid.UUID, bool) (StoreDevice, error) {
	return StoreDevice{}, ErrStoreNotFound
}
func (m *memStore) ListDevices(context.Context, StoreDeviceListQuery) ([]StoreDevice, error) {
	return nil, nil
}

func TestCreateDevice_Validation(t *testing.T) {
	svc := New(&memStore{})

	t.Run("hostname required", func(t *testing.T) {
		_, err := svc.CreateDevice(context.Background(), CreateDeviceInput{
			Hostname: "",
			IP:       "192.168.0.1",
			Location: "dc1",
		})
		if err == nil || err.Error() == "" {
			t.Fatalf("expected error")
		}
		if !errors.Is(err, ErrValidation) {
			t.Fatalf("expected ErrValidation, got %v", err)
		}
	})

	t.Run("ip must be valid", func(t *testing.T) {
		_, err := svc.CreateDevice(context.Background(), CreateDeviceInput{
			Hostname: "sw-1",
			IP:       "nope",
		})
		if !errors.Is(err, ErrValidation) {
			t.Fatalf("expected ErrValidation, got %v", err)
		}
	})
}

func TestCreateDevice_DefaultIsActiveTrue(t *testing.T) {
	st := &memStore{}
	svc := New(st)

	_, err := svc.CreateDevice(context.Background(), CreateDeviceInput{
		Hostname: "sw-1",
		IP:       "10.0.0.1",
		Location: "rack-1",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if st.created.IsActive != true {
		t.Fatalf("expected default is_active=true")
	}
}

// Редактирование после чтения из PostgreSQL: inet::text может быть "10.0.0.1/32".
func TestUpdateDevice_AcceptsPostgresInetText(t *testing.T) {
	upd := memStoreUpdateOnly{}
	svc := New(&upd)

	id := uuid.MustParse("33333333-3333-3333-3333-333333333333")
	_, err := svc.UpdateDevice(context.Background(), id, UpdateDeviceInput{
		Hostname: "sw-1",
		IP:       "10.0.0.1/32",
		Location: "rack-1",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if upd.lastIP != "10.0.0.1" {
		t.Fatalf("expected normalized ip, got %q", upd.lastIP)
	}
}

type memStoreUpdateOnly struct {
	lastIP string
}

func (m *memStoreUpdateOnly) CreateDevice(context.Context, StoreDeviceCreate) (StoreDevice, error) {
	return StoreDevice{}, errors.New("nope")
}

func (m *memStoreUpdateOnly) GetDevice(context.Context, uuid.UUID) (StoreDevice, error) {
	return StoreDevice{}, ErrStoreNotFound
}

func (m *memStoreUpdateOnly) UpdateDevice(_ context.Context, _ uuid.UUID, upd StoreDeviceUpdate) (StoreDevice, error) {
	m.lastIP = upd.IP
	return StoreDevice{
		ID:        uuid.MustParse("33333333-3333-3333-3333-333333333333"),
		Hostname:  upd.Hostname,
		IP:        upd.IP,
		Location:  upd.Location,
		IsActive:  true,
		CreatedAt: time.Unix(1700000000, 0).UTC(),
	}, nil
}

func (m *memStoreUpdateOnly) SoftDeleteDevice(context.Context, uuid.UUID) error { return nil }

func (m *memStoreUpdateOnly) SetDeviceIsActive(context.Context, uuid.UUID, bool) (StoreDevice, error) {
	return StoreDevice{}, ErrStoreNotFound
}

func (m *memStoreUpdateOnly) ListDevices(context.Context, StoreDeviceListQuery) ([]StoreDevice, error) {
	return nil, nil
}


package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"fullstack/backend/internal/service"
)

type fakeStore struct{}

func (f *fakeStore) CreateDevice(_ context.Context, d service.StoreDeviceCreate) (service.StoreDevice, error) {
	return service.StoreDevice{
		ID:        uuid.MustParse("22222222-2222-2222-2222-222222222222"),
		Hostname:  d.Hostname,
		IP:        d.IP,
		Location:  d.Location,
		IsActive:  d.IsActive,
		CreatedAt: time.Unix(1700000000, 0).UTC(),
	}, nil
}
func (f *fakeStore) GetDevice(context.Context, uuid.UUID) (service.StoreDevice, error) {
	return service.StoreDevice{}, service.ErrStoreNotFound
}
func (f *fakeStore) UpdateDevice(context.Context, uuid.UUID, service.StoreDeviceUpdate) (service.StoreDevice, error) {
	return service.StoreDevice{}, service.ErrStoreNotFound
}
func (f *fakeStore) SoftDeleteDevice(context.Context, uuid.UUID) error { return service.ErrStoreNotFound }
func (f *fakeStore) SetDeviceIsActive(context.Context, uuid.UUID, bool) (service.StoreDevice, error) {
	return service.StoreDevice{
		ID:        uuid.MustParse("22222222-2222-2222-2222-222222222222"),
		Hostname:  "sw-1",
		IP:        "10.0.0.1",
		Location:  "",
		IsActive:  true,
		CreatedAt: time.Unix(1700000000, 0).UTC(),
	}, nil
}
func (f *fakeStore) ListDevices(context.Context, service.StoreDeviceListQuery) ([]service.StoreDevice, error) {
	return []service.StoreDevice{}, nil
}

func TestListDevices_InvalidIsActive(t *testing.T) {
	svc := service.New(&fakeStore{})
	r := chi.NewRouter()
	RegisterRoutes(r, svc)

	req := httptest.NewRequest(http.MethodGet, "/devices?is_active=wat", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestPatchDeviceStatus_OK(t *testing.T) {
	svc := service.New(&fakeStore{})
	r := chi.NewRouter()
	RegisterRoutes(r, svc)

	body := map[string]any{"is_active": false}
	b, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPatch, "/devices/22222222-2222-2222-2222-222222222222/status", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestCreateDevice_OK(t *testing.T) {
	svc := service.New(&fakeStore{})
	r := chi.NewRouter()
	RegisterRoutes(r, svc)

	body := map[string]any{
		"hostname":   "sw-1",
		"ip":         "10.0.0.1",
		"location":   "rack-1",
		"is_active":  true,
	}
	b, _ := json.Marshal(body)

	req := httptest.NewRequest(http.MethodPost, "/devices", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", rec.Code, rec.Body.String())
	}
	var got service.Device
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("invalid json response: %v", err)
	}
	if got.Hostname != "sw-1" || got.IP != "10.0.0.1" {
		t.Fatalf("unexpected device: %+v", got)
	}
}


package service

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"strings"
	"time"

	"github.com/google/uuid"
)

var (
	ErrValidation = errors.New("validation error")
	ErrNotFound   = errors.New("not found")
	ErrConflict   = errors.New("conflict")
)

type Device struct {
	ID        uuid.UUID `json:"id"`
	Hostname  string    `json:"hostname"`
	IP        string    `json:"ip"`
	Location  string    `json:"location"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
}

type CreateDeviceInput struct {
	Hostname string
	IP       string
	Location string
	IsActive *bool
}

type UpdateDeviceInput struct {
	Hostname string
	IP       string
	Location string
	IsActive *bool
}

type ListDevicesInput struct {
	IsActive *bool
	Search   string
}

type Store interface {
	CreateDevice(ctx context.Context, d StoreDeviceCreate) (StoreDevice, error)
	GetDevice(ctx context.Context, id uuid.UUID) (StoreDevice, error)
	UpdateDevice(ctx context.Context, id uuid.UUID, upd StoreDeviceUpdate) (StoreDevice, error)
	SetDeviceIsActive(ctx context.Context, id uuid.UUID, isActive bool) (StoreDevice, error)
	SoftDeleteDevice(ctx context.Context, id uuid.UUID) error
	ListDevices(ctx context.Context, q StoreDeviceListQuery) ([]StoreDevice, error)
}

type Service struct {
	st  Store
	log *log.Logger
}

func New(st Store) *Service {
	return &Service{st: st, log: log.Default()}
}

// normalizeDeviceIP приводит IP к каноническому виду для inet и JSON.
// PostgreSQL при ip::text часто отдаёт "a.b.c.d/32" или IPv6 с префиксом — net.ParseIP такое не принимает.
func normalizeDeviceIP(s string) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", fmt.Errorf("%w: ip is required", ErrValidation)
	}
	if ip := net.ParseIP(s); ip != nil {
		return ip.String(), nil
	}
	if ip, _, err := net.ParseCIDR(s); err == nil {
		return ip.String(), nil
	}
	return "", fmt.Errorf("%w: invalid ip", ErrValidation)
}

func (s *Service) CreateDevice(ctx context.Context, in CreateDeviceInput) (Device, error) {
	hostname := strings.TrimSpace(in.Hostname)
	if hostname == "" {
		return Device{}, fmt.Errorf("%w: hostname is required", ErrValidation)
	}
	ipStr, err := normalizeDeviceIP(in.IP)
	if err != nil {
		return Device{}, err
	}

	active := true
	if in.IsActive != nil {
		active = *in.IsActive
	}

	row, err := s.st.CreateDevice(ctx, StoreDeviceCreate{
		Hostname: hostname,
		IP:       ipStr,
		Location: strings.TrimSpace(in.Location),
		IsActive: active,
	})
	if err != nil {
		return Device{}, mapStoreErr(err)
	}
	s.log.Printf("create_device device_id=%s hostname=%s ip=%s is_active=%t", row.ID, row.Hostname, row.IP, row.IsActive)
	return mapDevice(row), nil
}

func (s *Service) GetDevice(ctx context.Context, id uuid.UUID) (Device, error) {
	row, err := s.st.GetDevice(ctx, id)
	if err != nil {
		return Device{}, mapStoreErr(err)
	}
	return mapDevice(row), nil
}

func (s *Service) UpdateDevice(ctx context.Context, id uuid.UUID, in UpdateDeviceInput) (Device, error) {
	hostname := strings.TrimSpace(in.Hostname)
	if hostname == "" {
		return Device{}, fmt.Errorf("%w: hostname is required", ErrValidation)
	}
	ipStr, err := normalizeDeviceIP(in.IP)
	if err != nil {
		return Device{}, err
	}

	upd := StoreDeviceUpdate{
		Hostname: hostname,
		IP:       ipStr,
		Location: strings.TrimSpace(in.Location),
	}
	if in.IsActive != nil {
		upd.IsActive = in.IsActive
	}

	row, err := s.st.UpdateDevice(ctx, id, upd)
	if err != nil {
		return Device{}, mapStoreErr(err)
	}
	s.log.Printf("update_device device_id=%s hostname=%s ip=%s is_active=%t", row.ID, row.Hostname, row.IP, row.IsActive)
	return mapDevice(row), nil
}

func (s *Service) SetDeviceIsActive(ctx context.Context, id uuid.UUID, isActive bool) (Device, error) {
	row, err := s.st.SetDeviceIsActive(ctx, id, isActive)
	if err != nil {
		return Device{}, mapStoreErr(err)
	}
	s.log.Printf("set_device_status device_id=%s is_active=%t", id, isActive)
	return mapDevice(row), nil
}

func (s *Service) DeleteDevice(ctx context.Context, id uuid.UUID) error {
	if err := s.st.SoftDeleteDevice(ctx, id); err != nil {
		return mapStoreErr(err)
	}
	s.log.Printf("delete_device device_id=%s", id)
	return nil
}

func (s *Service) ListDevices(ctx context.Context, in ListDevicesInput) ([]Device, error) {
	rows, err := s.st.ListDevices(ctx, StoreDeviceListQuery{
		IsActive: in.IsActive,
		Search:   strings.TrimSpace(in.Search),
	})
	if err != nil {
		return nil, mapStoreErr(err)
	}
	out := make([]Device, 0, len(rows))
	for _, r := range rows {
		out = append(out, mapDevice(r))
	}
	return out, nil
}

func mapDevice(d StoreDevice) Device {
	ip := d.IP
	if canon, err := normalizeDeviceIP(d.IP); err == nil {
		ip = canon
	}
	return Device{
		ID:        d.ID,
		Hostname:  d.Hostname,
		IP:        ip,
		Location:  d.Location,
		IsActive:  d.IsActive,
		CreatedAt: d.CreatedAt,
	}
}


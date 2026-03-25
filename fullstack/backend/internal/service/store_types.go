package service

import (
	"time"

	"github.com/google/uuid"
)

// StoreDevice* types are DTOs между service и store слоями.
type StoreDevice struct {
	ID        uuid.UUID
	Hostname  string
	IP        string
	Location  string
	IsActive  bool
	CreatedAt time.Time
}

type StoreDeviceCreate struct {
	Hostname string
	IP       string
	Location string
	IsActive bool
}

type StoreDeviceUpdate struct {
	Hostname string
	IP       string
	Location string
	IsActive *bool
}

type StoreDeviceListQuery struct {
	IsActive *bool
	Search   string
}


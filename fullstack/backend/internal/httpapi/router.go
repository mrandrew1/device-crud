package httpapi

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"fullstack/backend/internal/service"
)

func RegisterRoutes(r chi.Router, svc *service.Service) {
	r.Route("/devices", func(r chi.Router) {
		r.Post("/", createDevice(svc))
		r.Get("/", listDevices(svc))
		r.Route("/{id}", func(r chi.Router) {
			r.Patch("/status", patchDeviceStatus(svc))
			r.Get("/", getDevice(svc))
			r.Put("/", updateDevice(svc))
			r.Delete("/", deleteDevice(svc))
		})
	})

	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
}


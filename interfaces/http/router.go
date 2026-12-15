package http

import (
	"net/http"

	"taller-frenos-api/domain"
	"taller-frenos-api/interfaces/http/handlers"
	"taller-frenos-api/interfaces/http/middleware"
)

type Handlers struct {
	Repuestos *handlers.RepuestosHandler
	Ordenes   *handlers.OrdenesHandler
	Caja      *handlers.CajaHandler
}

func NewRouter(h Handlers, idempotencyRepo domain.IdempotencyRepository) http.Handler {
	mux := http.NewServeMux()

	// Health check (Liveness / Readiness)
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		handlers.WriteJSON(w, http.StatusOK, map[string]string{
			"status":  "ok",
			"service": "taller-frenos-api",
		})
	})

	// Repuestos
	mux.HandleFunc("GET /api/v1/repuestos", h.Repuestos.Listar)
	mux.HandleFunc("POST /api/v1/repuestos", h.Repuestos.Crear)
	mux.HandleFunc("PATCH /api/v1/repuestos/{id}/stock", h.Repuestos.AjustarStock)

	// Órdenes de trabajo
	mux.HandleFunc("GET /api/v1/ordenes", h.Ordenes.Listar)
	mux.HandleFunc("POST /api/v1/ordenes", h.Ordenes.Crear)
	mux.HandleFunc("GET /api/v1/ordenes/{id}", h.Ordenes.ObtenerPorID)
	mux.HandleFunc("POST /api/v1/ordenes/{id}/cerrar", h.Ordenes.Cerrar)
	mux.HandleFunc("POST /api/v1/ordenes/{id}/cancelar", h.Ordenes.Cancelar)

	// Caja y balance
	mux.HandleFunc("POST /api/v1/caja/egresos", h.Caja.RegistrarEgreso)
	mux.HandleFunc("GET /api/v1/caja/resumen", h.Caja.ObtenerResumenMensual)

	var handler http.Handler = mux
	handler = middleware.Idempotency(idempotencyRepo)(handler)
	handler = middleware.Logging(handler)
	handler = middleware.CORS(handler)

	return handler
}

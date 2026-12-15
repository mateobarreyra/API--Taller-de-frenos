package http

import (
	"net/http"

	"taller-frenos-api/application"
	"taller-frenos-api/domain"
	"taller-frenos-api/interfaces/http/handlers"
	"taller-frenos-api/interfaces/http/middleware"
)

type Handlers struct {
	Auth      *handlers.AuthHandler
	Repuestos *handlers.RepuestosHandler
	Ordenes   *handlers.OrdenesHandler
	Caja      *handlers.CajaHandler
	Export    *handlers.ExportHandler
}

func NewRouter(h Handlers, authUC *application.AuthUseCase, idempotencyRepo domain.IdempotencyRepository) http.Handler {
	mux := http.NewServeMux()

	authRequired := middleware.RequireAuth(authUC)
	adminOnly := middleware.RequireRole("admin")

	protect := func(fn http.HandlerFunc, extra ...func(http.Handler) http.Handler) http.Handler {
		var current http.Handler = fn
		for i := len(extra) - 1; i >= 0; i-- {
			current = extra[i](current)
		}
		return authRequired(current)
	}

	// --- Rutas Públicas y Observabilidad ---
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		handlers.WriteJSON(w, http.StatusOK, map[string]string{
			"status":  "ok",
			"service": "taller-frenos-api",
		})
	})
	mux.Handle("GET /metrics", middleware.MetricsHandler())
	mux.HandleFunc("POST /api/v1/auth/login", h.Auth.Login)
	mux.HandleFunc("POST /api/v1/auth/refresh", h.Auth.Refresh)

	// --- Rutas Autenticadas (admin y operador) ---
	mux.Handle("GET /api/v1/auth/me", protect(h.Auth.Perfil))
	mux.Handle("GET /api/v1/repuestos", protect(h.Repuestos.Listar))
	mux.Handle("GET /api/v1/ordenes", protect(h.Ordenes.Listar))
	mux.Handle("POST /api/v1/ordenes", protect(h.Ordenes.Crear))
	mux.Handle("GET /api/v1/ordenes/{id}", protect(h.Ordenes.ObtenerPorID))
	mux.Handle("POST /api/v1/ordenes/{id}/cerrar", protect(h.Ordenes.Cerrar))
	mux.Handle("GET /api/v1/ordenes/{id}/comprobante.pdf", protect(h.Export.DescargarComprobanteOrden))

	// --- Rutas Exclusivas de Administrador (admin) ---
	mux.Handle("POST /api/v1/auth/usuarios", protect(h.Auth.RegistrarUsuario, adminOnly))
	mux.Handle("POST /api/v1/repuestos", protect(h.Repuestos.Crear, adminOnly))
	mux.Handle("PATCH /api/v1/repuestos/{id}/stock", protect(h.Repuestos.AjustarStock, adminOnly))
	mux.Handle("POST /api/v1/ordenes/{id}/cancelar", protect(h.Ordenes.Cancelar, adminOnly))
	mux.Handle("POST /api/v1/caja/egresos", protect(h.Caja.RegistrarEgreso, adminOnly))
	mux.Handle("GET /api/v1/caja/resumen", protect(h.Caja.ObtenerResumenMensual, adminOnly))
	mux.Handle("GET /api/v1/caja/exportar.csv", protect(h.Export.ExportarCajaCSV, adminOnly))

	var handler http.Handler = mux
	handler = middleware.Idempotency(idempotencyRepo)(handler)
	handler = middleware.Metrics(handler)
	handler = middleware.Logging(handler)
	handler = middleware.CORS(handler)

	return handler
}

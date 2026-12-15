Taller de Frenos API (taller-frenos-api) — Capitulo 1

API REST en Go con Clean Architecture para la gestion operativa y financiera de un taller de frenos, disenada con aritmetica en pesos, control transaccional de stock (ACID), autenticacion JWT con roles (RBAC), exportacion PDF/CSV y metricas RED en Prometheus.

Arquitectura y estructura del proyecto

El proyecto aplica estrictamente la regla de dependencia hacia el nucleo (domain), aislando la logica financiera de los detalles de transporte HTTP y persistencia SQL:

├── cmd/api/                   # Punto de entrada, inyeccion de dependencias y graceful shutdown
├── domain/                    # Entidades puras, errores semanticos y puertos (interfaces)
├── application/               # Casos de uso, DTOs, aritmetica en centavos y tests unitarios
├── infrastructure/
│   ├── postgres/              # Adaptadores PostgreSQL, sqlc y SQLUnitOfWork (ACID)
│   └── export/                # Generacion de comprobantes PDF (fpdf) y reportes CSV
├── interfaces/http/
│   ├── handlers/              # Controladores RESTful y contratos JSON uniformes
│   └── middleware/            # JWT Auth, RBAC, Idempotency-Key, Prometheus RED, CORS y slog
├── db/schema/                 # Esquema relacional PostgreSQL y queries tipadas (sqlc)
├── docs/openapi.yaml          # Especificacion OpenAPI 3.0.3
├── monitoring/prometheus.yml  # Configuracion de scraping de metricas
└── tests/e2e.hurl             # Suite automatizada de pruebas End-to-End

Capacidades principales

Dominio y reglas financieras: Calculo exacto en centavos (int64), recargos (0%, 3%, 5%), discriminacion de IVA (21%) y libro de caja mensual discriminado.

Persistencia y concurrencia: Transacciones ACID mediante SQLUnitOfWork, consultas tipadas con sqlc en PostgreSQL y bloqueo de filas (FOR UPDATE) al ajustar existencias para evitar stock negativo o condiciones de carrera.

Seguridad e idempotencia: Autenticacion con Access + Refresh Token (JWT), control de acceso basado en roles (admin y operador), soporte de Idempotency-Key en operaciones POST para prevenir duplicados ante reintentos y CORS configurable.

Reportes y observabilidad: Descarga de comprobantes de orden en PDF (fpdf), exportacion mensual en CSV, endpoint /health, metricas RED en /metrics para Prometheus y logging estructurado con slog.

Endpoints principales (OpenAPI 3.0.3)

Sistema: GET /health, GET /metrics

Autenticacion: POST /api/v1/auth/login, POST /api/v1/auth/refresh, GET /api/v1/auth/me, POST /api/v1/auth/usuarios (solo admin)

Inventario: GET /api/v1/repuestos (?stock_bajo=true), POST /api/v1/repuestos (solo admin), PATCH /api/v1/repuestos/{id}/stock (solo admin)

Ordenes de trabajo: GET /api/v1/ordenes (?estado=abierta|completada|cancelada), POST /api/v1/ordenes, GET /api/v1/ordenes/{id}, POST /api/v1/ordenes/{id}/cerrar, POST /api/v1/ordenes/{id}/cancelar (solo admin), GET /api/v1/ordenes/{id}/comprobante.pdf

Caja y reportes: POST /api/v1/caja/egresos (solo admin), GET /api/v1/caja/resumen?mes=YYYY-MM (solo admin), GET /api/v1/caja/exportar.csv?mes=YYYY-MM (solo admin)

Ejecucion y pruebas

Servidor base: Expone el servicio en http://localhost:8080 (entorno local o Docker Compose).

Tests E2E: Suite automatizada en tests/e2e.hurl y pruebas unitarias en application/.

Contrato: Especificacion completa disponible en docs/openapi.yaml.

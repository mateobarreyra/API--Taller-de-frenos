# Taller de Frenos API (`taller-frenos-api`)

API REST en **Go** diseñada bajo **Clean / Onion Architecture** para la gestión operativa y financiera de un taller especializado en frenos. Resuelve el ciclo completo del negocio: inventario de repuestos con control concurrente de stock, órdenes de trabajo, liquidación con recargos e IVA (21%), libro de caja mensual, emisión de comprobantes en PDF/CSV, seguridad JWT con roles y observabilidad con Prometheus.

## Arquitectura y Decisiones Técnicas

El proyecto aplica estrictamente la regla de dependencia hacia el núcleo (`domain`), aislando la lógica financiera de los detalles de transporte HTTP y persistencia SQL:

```text
├── cmd/api/                   # Punto de entrada, inyección de dependencias y graceful shutdown
├── domain/                    # Entidades puras, errores semánticos y puertos (interfaces)
├── application/               # Casos de uso, DTOs, aritmética en centavos y tests unitarios
├── infrastructure/
│   ├── postgres/              # Adaptadores PostgreSQL, sqlc y SQLUnitOfWork (ACID)
│   └── export/                # Generación de comprobantes PDF (fpdf) y reportes CSV
├── interfaces/http/
│   ├── handlers/              # Controladores RESTful y contratos JSON uniformes
│   └── middleware/            # JWT Auth, RBAC, Idempotency-Key, Prometheus RED, CORS y slog
├── db/schema/                 # Esquema relacional PostgreSQL y queries tipadas (sqlc)
├── docs/openapi.yaml          # Especificación OpenAPI 3.0.3
├── monitoring/prometheus.yml  # Configuración de scraping de métricas
└── tests/e2e.hurl             # Suite automatizada de pruebas End-to-End
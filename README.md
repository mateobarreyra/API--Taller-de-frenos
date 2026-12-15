# Capitulo 1: Base de Datos, sqlc y Entorno de Desarrollo

En esta primera etapa se preparo la estructura base del proyecto taller-frenos-api, la base de datos en PostgreSQL, el esquema relacional inicial, las consultas SQL tipadas con sqlc y la automatizacion del entorno de desarrollo.

Estructura del proyecto y dependencias

Se organizo el repositorio separando responsabilidades desde el inicio:

cmd/api: punto de entrada de la aplicacion.

domain: entidades del negocio, errores de dominio e interfaces de persistencia.

application: casos de uso y contratos de entrada y salida (DTOs).

infrastructure/postgres: conexion a base de datos, queries SQL, codigo generado por sqlc y manejo de transacciones.

infrastructure/export: generacion de comprobantes PDF y reportes CSV.

interfaces/http: handlers REST y middlewares (autenticacion, roles, idempotencia y metricas).

db/schema y db/migrations: definicion del esquema SQL y migraciones versionadas.

docs y tests: documentacion OpenAPI y pruebas end-to-end con Hurl.

Se inicializo el modulo Go (taller-frenos-api) y se instalaron las dependencias principales: pgx/v5 para PostgreSQL, golang-jwt/jwt/v5 para tokens JWT, golang.org/x/crypto para hash de contraseñas con bcrypt, prometheus/client_golang para metricas y go-pdf/fpdf para generacion de PDF.

Variables de entorno y control de versiones

Para evitar subir credenciales al repositorio, se configuro .gitignore ignorando el archivo .env, la carpeta temporal tmp/ y el binario compilado. Como referencia publica se incluyo .env.example con las variables necesarias para levantar el servidor y conectarse a la base de datos.

Base de datos PostgreSQL y esquema inicial

Se creo la base de datos taller_frenos_db junto con un usuario dedicado (taller_user) con permisos sobre el esquema public. En db/schema/schema.sql se definieron 6 tablas con restricciones CHECK, claves foraneas e indices:

usuarios: credenciales de acceso y rol (admin u operador).

repuestos: catalogo de piezas del taller de frenos, stock actual, stock minimo y precios.

ordenes_trabajo: datos del vehiculo y cliente, estado de la orden (abierta, completada, cancelada), porcentaje de recargo (0, 3 o 5) y desglose de subtotales, neto e IVA.

orden_items: detalle de cada orden diferenciando mano de obra de repuestos consumidos.

movimientos_caja: registro de ingresos y egresos categorizados por rubro operativo.

idempotency_keys: almacenamiento de respuestas para evitar operaciones duplicadas ante reintentos HTTP.

Todos los importes monetarios se almacenan en centavos usando tipo BIGINT para operar con aritmetica entera exacta y evitar errores de redondeo de punto flotante.

Consultas SQL tipadas con sqlc

A partir de sqlc.yaml, se escribieron las consultas parametrizadas en infrastructure/postgres/queries/ (usuarios.sql, repuestos.sql, ordenes.sql, caja.sql e idempotency.sql) y se compilaron con sqlc generate hacia infrastructure/postgres/sqlc/. Esto genera structs e interfaces Go verificados en tiempo de compilacion y previene inyecciones SQL.

Automatizacion con Makefile y Air

Se configuro .air.toml para recompilar y reiniciar el servidor automaticamente al modificar archivos Go o SQL durante el desarrollo. En el Makefile se centralizaron los comandos principales del flujo de trabajo:

make db-schema: aplica db/schema/schema.sql en PostgreSQL.

make generate: ejecuta sqlc generate.

make migrate y make apply: generan y aplican migraciones versionadas con Atlas.

make build y make run: compilan el binario y levantan el servidor con Air.

make test y make test-e2e: ejecutan pruebas unitarias con detector de race conditions y pruebas E2E con Hurl.

Verificacion del capitulo

Para comprobar que el entorno quedo operativo desde la raiz del proyecto:

Crear las tablas: make db-schema

Verificar relaciones en PostgreSQL: psql -U taller_user -h localhost -d taller_frenos_db -c "\dt"

Generar el codigo Go desde SQL: make generate

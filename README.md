Capitulo 2: Dominio, Puertos y Unit of Work en PostgreSQL

En esta segunda etapa se implemento el nucleo del negocio en domain/ y los adaptadores de persistencia en infrastructure/postgres/, aplicando la regla de dependencia de Onion / Clean Architecture y el patron Unit of Work para asegurar transacciones atomicas (ACID) sin acoplar la logica de negocio a sqlc ni a database/sql.

Arquitectura y regla de dependencia

Se separo el centro de la aplicacion de los detalles de infraestructura mediante inversion de dependencias:

domain/: define las entidades puras, los errores del negocio y las interfaces de persistencia. No importa librerias externas ni paquetes de base de datos o HTTP; solo utiliza paquetes de la biblioteca estandar de Go (context, errors, time).

infrastructure/postgres/: depende de domain/ para implementar sus interfaces y adaptar las consultas generadas por sqlc.

Entidades y errores del dominio (domain/entities.go y domain/errors.go)

En domain/errors.go se definieron errores semanticos propios del taller de frenos (ErrNotFound, ErrConflict, ErrValidacion, ErrStockInsuficiente, ErrOrdenNoAbierta, ErrRecargoInvalido y ErrCredencialesInvalidas) para desacoplar las reglas del negocio de los errores tecnicos de SQL.

En domain/entities.go se modelaron las estructuras centrales del dominio con montos expresados en centavos (int64):

Usuario: datos de acceso y rol (admin u operador).

Repuesto: codigo, nombre, categoria, stock actual, stock minimo y precios de costo y venta en centavos.

OrdenTrabajo: datos del cliente y vehiculo, estado de la orden, porcentaje de recargo (0, 3 o 5) y desglose de subtotales, recargo, neto e IVA.

ItemOrden: renglones de una orden diferenciando mano de obra de repuestos.

MovimientoCaja y ResumenCaja: asientos de ingresos o egresos y balance del periodo.

IdempotencyRecord: registro de peticiones procesadas para evitar duplicados ante reintentos.

Puertos de persistencia y contrato Unit of Work (domain/repositories.go)

Se declararon las interfaces de salida que consumiran los casos de uso:

UsuarioRepository, RepuestoRepository, OrdenRepository, CajaRepository e IdempotencyRepository.

RepositoryProvider: agrupa el acceso a todos los repositorios vinculados a una misma unidad transaccional.

UnitOfWork: define el contrato Execute(ctx, fn) para ejecutar multiples operaciones de escritura dentro de una transaccion atomica sin exponer sql.Tx al resto de la aplicacion.

Pool de conexiones PostgreSQL (infrastructure/postgres/db.go)

Se implemento ConnectDB utilizando database/sql junto con el driver pgx/v5/stdlib. Se configuro el pool de conexiones (maximo 25 conexiones abiertas, 5 inactivas y tiempo de vida de 5 minutos) y se valido la disponibilidad inicial de PostgreSQL mediante PingContext con un timeout de 5 segundos.

Adaptadores de repositorio y mapeo de errores (infrastructure/postgres/repositories.go)

Se implementaron los cinco repositorios concretos (usuarioRepo, repuestoRepo, ordenRepo, cajaRepo e idempotencyRepo) delegando las consultas al codigo tipado de sqlc:

Conversion entre tipos SQL anulables (sql.NullInt32, sql.NullTime) y punteros o tipos limpios de Go en domain/.

Bloqueo pesimista de filas mediante GetByIDForUpdate (SELECT ... FOR UPDATE) para evitar condiciones de carrera al descontar stock.

Traduccion centralizada de errores de base de datos con mapDBError, convirtiendo sql.ErrNoRows en domain.ErrNotFound y el codigo PostgreSQL 23505 (violacion de unicidad) en domain.ErrConflict.

Implementacion del patron Unit of Work (infrastructure/postgres/uow.go)

Se implemento SQLUnitOfWork sobre *sql.DB con dos modos de uso:

Store(): devuelve los repositorios respaldados por el pool general para operaciones simples fuera de transaccion explicita.

Execute(ctx, fn): inicia una transaccion SQL con BeginTx, construye un sqlStore respaldado por sql.Tx, ejecuta Rollback() automatico si ocurre cualquier error y confirma los cambios con Commit() cuando todas las operaciones finalizan correctamente.

Verificacion del capitulo

Para comprobar la compilacion, el aislamiento del dominio y la integridad de dependencias desde la raiz del proyecto:

Sincronizar dependencias: go mod tidy

Compilar y verificar los paquetes: go build ./domain/... ./infrastructure/postgres/... && go vet ./domain/... ./infrastructure/postgres/...

Comprobar que domain solo importa paquetes estandar: go list -f '{{.Imports}}' ./domain
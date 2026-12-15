package domain

import "context"

type UsuarioRepository interface {
	Create(ctx context.Context, username, passwordHash, rol string) (Usuario, error)
	GetByUsername(ctx context.Context, username string) (Usuario, error)
}

type RepuestoRepository interface {
	Create(ctx context.Context, r Repuesto) (Repuesto, error)
	List(ctx context.Context, soloStockBajo bool) ([]Repuesto, error)
	GetByID(ctx context.Context, id int32) (Repuesto, error)
	GetByIDForUpdate(ctx context.Context, id int32) (Repuesto, error)
	AjustarStock(ctx context.Context, id int32, delta int32) (Repuesto, error)
}

type OrdenRepository interface {
	Create(ctx context.Context, orden OrdenTrabajo, items []ItemOrden) (OrdenTrabajo, []ItemOrden, error)
	GetByID(ctx context.Context, id int32) (OrdenTrabajo, error)
	List(ctx context.Context, estado string) ([]OrdenTrabajo, error)
	ListItemsByOrdenID(ctx context.Context, ordenID int32) ([]ItemOrden, error)
	Completar(ctx context.Context, orden OrdenTrabajo) (OrdenTrabajo, error)
	Cancelar(ctx context.Context, id int32) (OrdenTrabajo, error)
}

type CajaRepository interface {
	RegistrarMovimiento(ctx context.Context, mov MovimientoCaja) (MovimientoCaja, error)
	ListByRango(ctx context.Context, inicio, fin string) ([]MovimientoCaja, error)
	ObtenerResumenByRango(ctx context.Context, inicio, fin string) (ResumenCaja, error)
}

type IdempotencyRepository interface {
	Get(ctx context.Context, key string) (IdempotencyRecord, error)
	Save(ctx context.Context, record IdempotencyRecord) error
}

// RepositoryProvider agrupa los repositorios vinculados a una misma transacción SQL.
type RepositoryProvider interface {
	Usuarios() UsuarioRepository
	Repuestos() RepuestoRepository
	Ordenes() OrdenRepository
	Caja() CajaRepository
	Idempotency() IdempotencyRepository
}

// UnitOfWork abstrae la ejecución atómica (ACID) de múltiples operaciones en base de datos.
type UnitOfWork interface {
	Execute(ctx context.Context, fn func(store RepositoryProvider) error) error
}

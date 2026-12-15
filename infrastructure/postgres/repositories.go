package postgres

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgconn"

	"taller-frenos-api/domain"
	"taller-frenos-api/infrastructure/postgres/sqlc"
)

func mapDBError(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, sql.ErrNoRows) {
		return domain.ErrNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return domain.ErrConflict
	}
	return err
}

// --- Usuarios ---

type usuarioRepo struct{ q *sqlc.Queries }

func (r *usuarioRepo) Create(ctx context.Context, username, passwordHash, rol string) (domain.Usuario, error) {
	row, err := r.q.CreateUsuario(ctx, sqlc.CreateUsuarioParams{
		Username:     username,
		PasswordHash: passwordHash,
		Rol:          rol,
	})
	if err != nil {
		return domain.Usuario{}, mapDBError(err)
	}
	return domain.Usuario{
		ID:           row.ID,
		Username:     row.Username,
		PasswordHash: row.PasswordHash,
		Rol:          row.Rol,
		CreadoEn:     row.CreadoEn,
	}, nil
}

func (r *usuarioRepo) GetByUsername(ctx context.Context, username string) (domain.Usuario, error) {
	row, err := r.q.GetUsuarioByUsername(ctx, username)
	if err != nil {
		return domain.Usuario{}, mapDBError(err)
	}
	return domain.Usuario{
		ID:           row.ID,
		Username:     row.Username,
		PasswordHash: row.PasswordHash,
		Rol:          row.Rol,
		CreadoEn:     row.CreadoEn,
	}, nil
}

// --- Repuestos ---

type repuestoRepo struct{ q *sqlc.Queries }

func mapRepuesto(row sqlc.Repuesto) domain.Repuesto {
	return domain.Repuesto{
		ID:                  row.ID,
		Codigo:              row.Codigo,
		Nombre:              row.Nombre,
		Categoria:           row.Categoria,
		StockActual:         row.StockActual,
		StockMinimo:         row.StockMinimo,
		PrecioCostoCentavos: row.PrecioCostoCentavos,
		PrecioVentaCentavos: row.PrecioVentaCentavos,
	}
}

func (r *repuestoRepo) Create(ctx context.Context, rep domain.Repuesto) (domain.Repuesto, error) {
	row, err := r.q.CreateRepuesto(ctx, sqlc.CreateRepuestoParams{
		Codigo:              rep.Codigo,
		Nombre:              rep.Nombre,
		Categoria:           rep.Categoria,
		StockActual:         rep.StockActual,
		StockMinimo:         rep.StockMinimo,
		PrecioCostoCentavos: rep.PrecioCostoCentavos,
		PrecioVentaCentavos: rep.PrecioVentaCentavos,
	})
	if err != nil {
		return domain.Repuesto{}, mapDBError(err)
	}
	return mapRepuesto(row), nil
}

func (r *repuestoRepo) List(ctx context.Context, soloStockBajo bool) ([]domain.Repuesto, error) {
	var (
		rows []sqlc.Repuesto
		err  error
	)
	if soloStockBajo {
		rows, err = r.q.ListRepuestosStockBajo(ctx)
	} else {
		rows, err = r.q.ListRepuestos(ctx)
	}
	if err != nil {
		return nil, mapDBError(err)
	}
	res := make([]domain.Repuesto, 0, len(rows))
	for _, row := range rows {
		res = append(res, mapRepuesto(row))
	}
	return res, nil
}

func (r *repuestoRepo) GetByID(ctx context.Context, id int32) (domain.Repuesto, error) {
	row, err := r.q.GetRepuestoByID(ctx, id)
	if err != nil {
		return domain.Repuesto{}, mapDBError(err)
	}
	return mapRepuesto(row), nil
}

func (r *repuestoRepo) GetByIDForUpdate(ctx context.Context, id int32) (domain.Repuesto, error) {
	row, err := r.q.GetRepuestoByIDForUpdate(ctx, id)
	if err != nil {
		return domain.Repuesto{}, mapDBError(err)
	}
	return mapRepuesto(row), nil
}

func (r *repuestoRepo) AjustarStock(ctx context.Context, id int32, delta int32) (domain.Repuesto, error) {
	row, err := r.q.AjustarStockRepuesto(ctx, sqlc.AjustarStockRepuestoParams{
		Delta: delta,
		ID:    id,
	})
	if err != nil {
		return domain.Repuesto{}, mapDBError(err)
	}
	return mapRepuesto(row), nil
}

// --- Órdenes de Trabajo ---

type ordenRepo struct{ q *sqlc.Queries }

func mapOrden(row sqlc.OrdenesTrabajo) domain.OrdenTrabajo {
	var cerrada *time.Time
	if row.CerradaEn.Valid {
		t := row.CerradaEn.Time
		cerrada = &t
	}
	return domain.OrdenTrabajo{
		ID:                        row.ID,
		Patente:                   row.Patente,
		Vehiculo:                  row.Vehiculo,
		ClienteNombre:             row.ClienteNombre,
		ClienteTelefono:           row.ClienteTelefono,
		Estado:                    row.Estado,
		PorcentajeRecargo:         row.PorcentajeRecargo,
		SubtotalManoObraCentavos:  row.SubtotalManoObraCentavos,
		SubtotalRepuestosCentavos: row.SubtotalRepuestosCentavos,
		MontoRecargoCentavos:      row.MontoRecargoCentavos,
		NetoSinIVACentavos:        row.NetoSinIvaCentavos,
		MontoIVACentavos:          row.MontoIvaCentavos,
		TotalFinalCentavos:        row.TotalFinalCentavos,
		CreadaEn:                  row.CreadaEn,
		CerradaEn:                 cerrada,
	}
}

func mapItem(row sqlc.OrdenItem) domain.ItemOrden {
	var repID *int32
	if row.RepuestoID.Valid {
		v := row.RepuestoID.Int32
		repID = &v
	}
	return domain.ItemOrden{
		ID:                     row.ID,
		OrdenID:                row.OrdenID,
		Tipo:                   row.Tipo,
		RepuestoID:             repID,
		Descripcion:            row.Descripcion,
		Cantidad:               row.Cantidad,
		PrecioUnitarioCentavos: row.PrecioUnitarioCentavos,
	}
}

func (r *ordenRepo) Create(ctx context.Context, orden domain.OrdenTrabajo, items []domain.ItemOrden) (domain.OrdenTrabajo, []domain.ItemOrden, error) {
	row, err := r.q.CreateOrdenTrabajo(ctx, sqlc.CreateOrdenTrabajoParams{
		Patente:         orden.Patente,
		Vehiculo:        orden.Vehiculo,
		ClienteNombre:   orden.ClienteNombre,
		ClienteTelefono: orden.ClienteTelefono,
	})
	if err != nil {
		return domain.OrdenTrabajo{}, nil, mapDBError(err)
	}

	creados := make([]domain.ItemOrden, 0, len(items))
	for _, it := range items {
		var repID sql.NullInt32
		if it.RepuestoID != nil {
			repID = sql.NullInt32{Int32: *it.RepuestoID, Valid: true}
		}
		itemRow, err := r.q.CreateOrdenItem(ctx, sqlc.CreateOrdenItemParams{
			OrdenID:                row.ID,
			Tipo:                   it.Tipo,
			RepuestoID:             repID,
			Descripcion:            it.Descripcion,
			Cantidad:               it.Cantidad,
			PrecioUnitarioCentavos: it.PrecioUnitarioCentavos,
		})
		if err != nil {
			return domain.OrdenTrabajo{}, nil, mapDBError(err)
		}
		creados = append(creados, mapItem(itemRow))
	}

	return mapOrden(row), creados, nil
}

func (r *ordenRepo) GetByID(ctx context.Context, id int32) (domain.OrdenTrabajo, error) {
	row, err := r.q.GetOrdenByID(ctx, id)
	if err != nil {
		return domain.OrdenTrabajo{}, mapDBError(err)
	}
	return mapOrden(row), nil
}

func (r *ordenRepo) List(ctx context.Context, estado string) ([]domain.OrdenTrabajo, error) {
	var (
		rows []sqlc.OrdenesTrabajo
		err  error
	)
	if estado != "" {
		rows, err = r.q.ListOrdenesByEstado(ctx, estado)
	} else {
		rows, err = r.q.ListOrdenes(ctx)
	}
	if err != nil {
		return nil, mapDBError(err)
	}
	res := make([]domain.OrdenTrabajo, 0, len(rows))
	for _, row := range rows {
		res = append(res, mapOrden(row))
	}
	return res, nil
}

func (r *ordenRepo) ListItemsByOrdenID(ctx context.Context, ordenID int32) ([]domain.ItemOrden, error) {
	rows, err := r.q.ListItemsByOrdenID(ctx, ordenID)
	if err != nil {
		return nil, mapDBError(err)
	}
	res := make([]domain.ItemOrden, 0, len(rows))
	for _, row := range rows {
		res = append(res, mapItem(row))
	}
	return res, nil
}

func (r *ordenRepo) Completar(ctx context.Context, o domain.OrdenTrabajo) (domain.OrdenTrabajo, error) {
	var cerrada sql.NullTime
	if o.CerradaEn != nil {
		cerrada = sql.NullTime{Time: *o.CerradaEn, Valid: true}
	}
	row, err := r.q.CompletarOrdenTrabajo(ctx, sqlc.CompletarOrdenTrabajoParams{
		ID:                        o.ID,
		PorcentajeRecargo:         o.PorcentajeRecargo,
		SubtotalManoObraCentavos:  o.SubtotalManoObraCentavos,
		SubtotalRepuestosCentavos: o.SubtotalRepuestosCentavos,
		MontoRecargoCentavos:      o.MontoRecargoCentavos,
		NetoSinIvaCentavos:        o.NetoSinIVACentavos,
		MontoIvaCentavos:          o.MontoIVACentavos,
		TotalFinalCentavos:        o.TotalFinalCentavos,
		CerradaEn:                 cerrada,
	})
	if err != nil {
		return domain.OrdenTrabajo{}, mapDBError(err)
	}
	return mapOrden(row), nil
}

func (r *ordenRepo) Cancelar(ctx context.Context, id int32) (domain.OrdenTrabajo, error) {
	row, err := r.q.CancelarOrdenTrabajo(ctx, id)
	if err != nil {
		return domain.OrdenTrabajo{}, mapDBError(err)
	}
	return mapOrden(row), nil
}

// --- Caja ---

type cajaRepo struct{ q *sqlc.Queries }

func mapMovimiento(row sqlc.MovimientosCaja) domain.MovimientoCaja {
	var ordenID *int32
	if row.OrdenID.Valid {
		v := row.OrdenID.Int32
		ordenID = &v
	}
	return domain.MovimientoCaja{
		ID:                     row.ID,
		Tipo:                   row.Tipo,
		Categoria:              row.Categoria,
		OrdenID:                ordenID,
		MontoManoObraCentavos:  row.MontoManoObraCentavos,
		MontoRepuestosCentavos: row.MontoRepuestosCentavos,
		MontoTotalCentavos:     row.MontoTotalCentavos,
		Descripcion:            row.Descripcion,
		Fecha:                  row.Fecha,
	}
}

func (r *cajaRepo) RegistrarMovimiento(ctx context.Context, mov domain.MovimientoCaja) (domain.MovimientoCaja, error) {
	var ordenID sql.NullInt32
	if mov.OrdenID != nil {
		ordenID = sql.NullInt32{Int32: *mov.OrdenID, Valid: true}
	}
	fecha := mov.Fecha
	if fecha.IsZero() {
		fecha = time.Now().UTC()
	}
	row, err := r.q.CreateMovimientoCaja(ctx, sqlc.CreateMovimientoCajaParams{
		Tipo:                   mov.Tipo,
		Categoria:              mov.Categoria,
		OrdenID:                ordenID,
		MontoManoObraCentavos:  mov.MontoManoObraCentavos,
		MontoRepuestosCentavos: mov.MontoRepuestosCentavos,
		MontoTotalCentavos:     mov.MontoTotalCentavos,
		Descripcion:            mov.Descripcion,
		Fecha:                  fecha,
	})
	if err != nil {
		return domain.MovimientoCaja{}, mapDBError(err)
	}
	return mapMovimiento(row), nil
}

func (r *cajaRepo) ListByRango(ctx context.Context, inicio, fin string) ([]domain.MovimientoCaja, error) {
	tInicio, err := time.Parse(time.RFC3339, inicio)
	if err != nil {
		return nil, fmt.Errorf("%w: fecha inicio inválida", domain.ErrValidacion)
	}
	tFin, err := time.Parse(time.RFC3339, fin)
	if err != nil {
		return nil, fmt.Errorf("%w: fecha fin inválida", domain.ErrValidacion)
	}
	rows, err := r.q.ListMovimientosCajaByRango(ctx, sqlc.ListMovimientosCajaByRangoParams{
		FechaInicio: tInicio,
		FechaFin:    tFin,
	})
	if err != nil {
		return nil, mapDBError(err)
	}
	res := make([]domain.MovimientoCaja, 0, len(rows))
	for _, row := range rows {
		res = append(res, mapMovimiento(row))
	}
	return res, nil
}

func (r *cajaRepo) ObtenerResumenByRango(ctx context.Context, inicio, fin string) (domain.ResumenCaja, error) {
	tInicio, err := time.Parse(time.RFC3339, inicio)
	if err != nil {
		return domain.ResumenCaja{}, fmt.Errorf("%w: fecha inicio inválida", domain.ErrValidacion)
	}
	tFin, err := time.Parse(time.RFC3339, fin)
	if err != nil {
		return domain.ResumenCaja{}, fmt.Errorf("%w: fecha fin inválida", domain.ErrValidacion)
	}
	row, err := r.q.GetResumenCajaByRango(ctx, sqlc.GetResumenCajaByRangoParams{
		FechaInicio: tInicio,
		FechaFin:    tFin,
	})
	if err != nil {
		return domain.ResumenCaja{}, mapDBError(err)
	}
	return domain.ResumenCaja{
		TotalManoObraCentavos:  row.TotalManoObraCentavos,
		TotalRepuestosCentavos: row.TotalRepuestosCentavos,
		TotalIngresosCentavos:  row.TotalIngresosCentavos,
		TotalEgresosCentavos:   row.TotalEgresosCentavos,
		BalanceNetoCentavos:    row.TotalIngresosCentavos - row.TotalEgresosCentavos,
	}, nil
}

// --- Idempotency ---

type idempotencyRepo struct{ q *sqlc.Queries }

func (r *idempotencyRepo) Get(ctx context.Context, key string) (domain.IdempotencyRecord, error) {
	row, err := r.q.GetIdempotencyKey(ctx, key)
	if err != nil {
		return domain.IdempotencyRecord{}, mapDBError(err)
	}
	return domain.IdempotencyRecord{
		Key:          row.Key,
		Endpoint:     row.Endpoint,
		StatusCode:   int(row.StatusCode),
		ResponseBody: row.ResponseBody,
		CreadaEn:     row.CreadaEn,
	}, nil
}

func (r *idempotencyRepo) Save(ctx context.Context, record domain.IdempotencyRecord) error {
	return mapDBError(r.q.SaveIdempotencyKey(ctx, sqlc.SaveIdempotencyKeyParams{
		Key:          record.Key,
		Endpoint:     record.Endpoint,
		StatusCode:   int32(record.StatusCode),
		ResponseBody: json.RawMessage(record.ResponseBody),
	}))
}

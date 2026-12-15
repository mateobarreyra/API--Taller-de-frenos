package application

import (
	"context"
	"errors"
	"testing"
	"time"

	"taller-frenos-api/domain"
)

// --- Dobles de prueba en memoria para el dominio ---

type mockStore struct {
	repuestos map[int32]domain.Repuesto
	ordenes   map[int32]domain.OrdenTrabajo
	items     map[int32][]domain.ItemOrden
	caja      []domain.MovimientoCaja
}

func newMockStore() *mockStore {
	return &mockStore{
		repuestos: make(map[int32]domain.Repuesto),
		ordenes:   make(map[int32]domain.OrdenTrabajo),
		items:     make(map[int32][]domain.ItemOrden),
	}
}

func (m *mockStore) clone() *mockStore {
	cp := newMockStore()
	for k, v := range m.repuestos {
		cp.repuestos[k] = v
	}
	for k, v := range m.ordenes {
		cp.ordenes[k] = v
	}
	for k, v := range m.items {
		itemsCopy := make([]domain.ItemOrden, len(v))
		copy(itemsCopy, v)
		cp.items[k] = itemsCopy
	}
	cp.caja = append(cp.caja, m.caja...)
	return cp
}

func (m *mockStore) Usuarios() domain.UsuarioRepository        { return nil }
func (m *mockStore) Repuestos() domain.RepuestoRepository      { return &mockRepuestoRepo{store: m} }
func (m *mockStore) Ordenes() domain.OrdenRepository           { return &mockOrdenRepo{store: m} }
func (m *mockStore) Caja() domain.CajaRepository               { return &mockCajaRepo{store: m} }
func (m *mockStore) Idempotency() domain.IdempotencyRepository { return nil }

// Implementación de RepuestoRepository
type mockRepuestoRepo struct {
	store *mockStore
}

func (r *mockRepuestoRepo) Create(_ context.Context, rep domain.Repuesto) (domain.Repuesto, error) {
	r.store.repuestos[rep.ID] = rep
	return rep, nil
}

func (r *mockRepuestoRepo) List(_ context.Context, _ bool) ([]domain.Repuesto, error) {
	return nil, nil
}

func (r *mockRepuestoRepo) GetByID(_ context.Context, id int32) (domain.Repuesto, error) {
	rep, ok := r.store.repuestos[id]
	if !ok {
		return domain.Repuesto{}, domain.ErrNotFound
	}
	return rep, nil
}

func (r *mockRepuestoRepo) GetByIDForUpdate(ctx context.Context, id int32) (domain.Repuesto, error) {
	return r.GetByID(ctx, id)
}

func (r *mockRepuestoRepo) AjustarStock(_ context.Context, id int32, delta int32) (domain.Repuesto, error) {
	rep, ok := r.store.repuestos[id]
	if !ok {
		return domain.Repuesto{}, domain.ErrNotFound
	}
	rep.StockActual += delta
	r.store.repuestos[id] = rep
	return rep, nil
}

// Implementación de OrdenRepository
type mockOrdenRepo struct {
	store *mockStore
}

func (r *mockOrdenRepo) Create(_ context.Context, o domain.OrdenTrabajo, items []domain.ItemOrden) (domain.OrdenTrabajo, []domain.ItemOrden, error) {
	o.ID = int32(len(r.store.ordenes) + 1)
	o.Estado = "abierta"
	o.CreadaEn = time.Now().UTC()
	r.store.ordenes[o.ID] = o
	r.store.items[o.ID] = items
	return o, items, nil
}

func (r *mockOrdenRepo) GetByID(_ context.Context, id int32) (domain.OrdenTrabajo, error) {
	o, ok := r.store.ordenes[id]
	if !ok {
		return domain.OrdenTrabajo{}, domain.ErrNotFound
	}
	return o, nil
}

func (r *mockOrdenRepo) List(_ context.Context, _ string) ([]domain.OrdenTrabajo, error) {
	return nil, nil
}

func (r *mockOrdenRepo) ListItemsByOrdenID(_ context.Context, ordenID int32) ([]domain.ItemOrden, error) {
	return r.store.items[ordenID], nil
}

func (r *mockOrdenRepo) Completar(_ context.Context, o domain.OrdenTrabajo) (domain.OrdenTrabajo, error) {
	r.store.ordenes[o.ID] = o
	return o, nil
}

func (r *mockOrdenRepo) Cancelar(_ context.Context, id int32) (domain.OrdenTrabajo, error) {
	o := r.store.ordenes[id]
	o.Estado = "cancelada"
	r.store.ordenes[id] = o
	return o, nil
}

// Implementación de CajaRepository
type mockCajaRepo struct {
	store *mockStore
}

func (r *mockCajaRepo) RegistrarMovimiento(_ context.Context, mov domain.MovimientoCaja) (domain.MovimientoCaja, error) {
	mov.ID = int32(len(r.store.caja) + 1)
	r.store.caja = append(r.store.caja, mov)
	return mov, nil
}

func (r *mockCajaRepo) ListByRango(_ context.Context, _, _ string) ([]domain.MovimientoCaja, error) {
	return r.store.caja, nil
}

func (r *mockCajaRepo) ObtenerResumenByRango(_ context.Context, _, _ string) (domain.ResumenCaja, error) {
	return domain.ResumenCaja{}, nil
}

// Implementación de UnitOfWork con simulación real de Commit / Rollback
type mockUnitOfWork struct {
	store *mockStore
}

func (u *mockUnitOfWork) Execute(_ context.Context, fn func(store domain.RepositoryProvider) error) error {
	snapshot := u.store.clone()
	if err := fn(snapshot); err != nil {
		// Rollback: descartamos snapshot sin alterar u.store
		return err
	}
	// Commit: aplicamos cambios
	*u.store = *snapshot
	return nil
}

// --- Tests ---

func TestCerrarOrden_CalculoFinancieroYAtomicidad(t *testing.T) {
	casos := []struct {
		nombre             string
		recargo            int32
		stockInicial       int32
		cantidadPedida     int32
		estadoInicial      string
		errEsperado        error
		wantRecargo        int64
		wantTotal          int64
		wantNeto           int64
		wantIVA            int64
		wantStockFinal     int32
		wantMovimientosLen int
	}{
		{
			nombre:             "Cierre exitoso sin recargo (0%)",
			recargo:            0,
			stockInicial:       10,
			cantidadPedida:     2,
			estadoInicial:      "abierta",
			errEsperado:        nil,
			wantRecargo:        0,
			wantTotal:          9200000, // $35.000 mano obra + 2 * $28.500 repuestos = $92.000
			wantNeto:           7603306, // 9200000 / 1.21 redondeado al centavo
			wantIVA:            1596694, // 9200000 - 7603306
			wantStockFinal:     8,
			wantMovimientosLen: 1,
		},
		{
			nombre:             "Cierre exitoso con recargo 3%",
			recargo:            3,
			stockInicial:       10,
			cantidadPedida:     2,
			estadoInicial:      "abierta",
			errEsperado:        nil,
			wantRecargo:        276000,
			wantTotal:          9476000,
			wantNeto:           7831405,
			wantIVA:            1644595,
			wantStockFinal:     8,
			wantMovimientosLen: 1,
		},
		{
			nombre:             "Cierre exitoso con recargo 5%",
			recargo:            5,
			stockInicial:       5,
			cantidadPedida:     2,
			estadoInicial:      "abierta",
			errEsperado:        nil,
			wantRecargo:        460000,
			wantTotal:          9660000,
			wantNeto:           7983471,
			wantIVA:            1676529,
			wantStockFinal:     3,
			wantMovimientosLen: 1,
		},
		{
			nombre:             "Falla por stock insuficiente y hace rollback completo",
			recargo:            3,
			stockInicial:       1,
			cantidadPedida:     2,
			estadoInicial:      "abierta",
			errEsperado:        domain.ErrStockInsuficiente,
			wantStockFinal:     1,
			wantMovimientosLen: 0,
		},
		{
			nombre:             "Falla por recargo no permitido (10%)",
			recargo:            10,
			stockInicial:       10,
			cantidadPedida:     2,
			estadoInicial:      "abierta",
			errEsperado:        domain.ErrRecargoInvalido,
			wantStockFinal:     10,
			wantMovimientosLen: 0,
		},
		{
			nombre:             "Falla si la orden ya estaba completada",
			recargo:            0,
			stockInicial:       10,
			cantidadPedida:     2,
			estadoInicial:      "completada",
			errEsperado:        domain.ErrOrdenNoAbierta,
			wantStockFinal:     10,
			wantMovimientosLen: 0,
		},
	}

	for _, tc := range casos {
		t.Run(tc.nombre, func(t *testing.T) {
			store := newMockStore()
			repID := int32(1)
			store.repuestos[repID] = domain.Repuesto{
				ID:                  repID,
				Codigo:              "PAST-001",
				Nombre:              "Juego Pastillas Delanteras",
				Categoria:           "pastillas",
				StockActual:         tc.stockInicial,
				StockMinimo:         2,
				PrecioVentaCentavos: 2850000,
			}
			store.ordenes[1] = domain.OrdenTrabajo{
				ID:            1,
				Patente:       "AD123BC",
				Vehiculo:      "VW Gol",
				ClienteNombre: "Juan Perez",
				Estado:        tc.estadoInicial,
			}
			store.items[1] = []domain.ItemOrden{
				{
					ID:                     1,
					OrdenID:                1,
					Tipo:                   "mano_obra",
					Descripcion:            "Cambio pastillas",
					Cantidad:               1,
					PrecioUnitarioCentavos: 3500000,
				},
				{
					ID:                     2,
					OrdenID:                1,
					Tipo:                   "repuesto",
					RepuestoID:             &repID,
					Descripcion:            "Juego Pastillas Delanteras",
					Cantidad:               tc.cantidadPedida,
					PrecioUnitarioCentavos: 2850000,
				},
			}

			uow := &mockUnitOfWork{store: store}
			uc := NewOrdenesUseCase(store.Ordenes(), uow)

			resp, err := uc.Cerrar(context.Background(), 1, CerrarOrdenRequest{
				PorcentajeRecargo: tc.recargo,
			})

			if tc.errEsperado != nil {
				if !errors.Is(err, tc.errEsperado) {
					t.Fatalf("se esperaba error %v, se obtuvo %v", tc.errEsperado, err)
				}
			} else {
				if err != nil {
					t.Fatalf("no se esperaba error, se obtuvo: %v", err)
				}
				if resp.MontoRecargoCentavos != tc.wantRecargo {
					t.Errorf("recargo = %d, esperado %d", resp.MontoRecargoCentavos, tc.wantRecargo)
				}
				if resp.TotalFinalCentavos != tc.wantTotal {
					t.Errorf("total = %d, esperado %d", resp.TotalFinalCentavos, tc.wantTotal)
				}
				if resp.NetoSinIVACentavos != tc.wantNeto {
					t.Errorf("neto = %d, esperado %d", resp.NetoSinIVACentavos, tc.wantNeto)
				}
				if resp.MontoIVACentavos != tc.wantIVA {
					t.Errorf("iva = %d, esperado %d", resp.MontoIVACentavos, tc.wantIVA)
				}
				if resp.NetoSinIVACentavos+resp.MontoIVACentavos != resp.TotalFinalCentavos {
					t.Errorf("neto (%d) + iva (%d) != total (%d)",
						resp.NetoSinIVACentavos, resp.MontoIVACentavos, resp.TotalFinalCentavos)
				}
			}

			if store.repuestos[repID].StockActual != tc.wantStockFinal {
				t.Errorf("stock final = %d, esperado %d", store.repuestos[repID].StockActual, tc.wantStockFinal)
			}
			if len(store.caja) != tc.wantMovimientosLen {
				t.Errorf("movimientos en caja = %d, esperado %d", len(store.caja), tc.wantMovimientosLen)
			}
		})
	}
}

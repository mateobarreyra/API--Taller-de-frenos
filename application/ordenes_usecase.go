package application

import (
	"context"
	"fmt"
	"strings"
	"time"

	"taller-frenos-api/domain"
)

type OrdenesUseCase struct {
	repo domain.OrdenRepository
	uow  domain.UnitOfWork
}

func NewOrdenesUseCase(repo domain.OrdenRepository, uow domain.UnitOfWork) *OrdenesUseCase {
	return &OrdenesUseCase{repo: repo, uow: uow}
}

func (uc *OrdenesUseCase) Crear(ctx context.Context, req CrearOrdenRequest) (OrdenResponse, error) {
	patente := strings.ToUpper(strings.TrimSpace(req.Patente))
	vehiculo := strings.TrimSpace(req.Vehiculo)
	cliente := strings.TrimSpace(req.ClienteNombre)
	telefono := strings.TrimSpace(req.ClienteTelefono)

	if patente == "" || vehiculo == "" || cliente == "" {
		return OrdenResponse{}, fmt.Errorf("%w: patente, vehículo y cliente_nombre son obligatorios", domain.ErrValidacion)
	}
	if len(req.Items) == 0 {
		return OrdenResponse{}, fmt.Errorf("%w: la orden debe incluir al menos un ítem", domain.ErrValidacion)
	}

	var ordenCreada domain.OrdenTrabajo
	var itemsCreados []domain.ItemOrden

	err := uc.uow.Execute(ctx, func(store domain.RepositoryProvider) error {
		itemsDominio := make([]domain.ItemOrden, 0, len(req.Items))
		cantidadPorRepuesto := make(map[int32]int32)
		cacheRepuestos := make(map[int32]domain.Repuesto)

		for _, it := range req.Items {
			tipo := strings.ToLower(strings.TrimSpace(it.Tipo))
			if it.Cantidad <= 0 {
				return fmt.Errorf("%w: la cantidad de cada ítem debe ser mayor a 0", domain.ErrValidacion)
			}

			switch tipo {
			case "mano_obra":
				if it.RepuestoID != nil {
					return fmt.Errorf("%w: un ítem de mano_obra no debe incluir repuesto_id", domain.ErrValidacion)
				}
				desc := strings.TrimSpace(it.Descripcion)
				if desc == "" || it.PrecioUnitarioCentavos < 0 {
					return fmt.Errorf("%w: mano_obra requiere descripción y precio_unitario_centavos >= 0", domain.ErrValidacion)
				}
				itemsDominio = append(itemsDominio, domain.ItemOrden{
					Tipo:                   "mano_obra",
					Descripcion:            desc,
					Cantidad:               it.Cantidad,
					PrecioUnitarioCentavos: it.PrecioUnitarioCentavos,
				})

			case "repuesto":
				if it.RepuestoID == nil {
					return fmt.Errorf("%w: un ítem de tipo repuesto requiere repuesto_id", domain.ErrValidacion)
				}
				repID := *it.RepuestoID
				rep, ok := cacheRepuestos[repID]
				if !ok {
					var err error
					rep, err = store.Repuestos().GetByID(ctx, repID)
					if err != nil {
						return err
					}
					cacheRepuestos[repID] = rep
				}

				cantidadPorRepuesto[repID] += it.Cantidad
				if rep.StockActual < cantidadPorRepuesto[repID] {
					return fmt.Errorf("%w: %s (disponible: %d, solicitado: %d)",
						domain.ErrStockInsuficiente, rep.Nombre, rep.StockActual, cantidadPorRepuesto[repID])
				}

				desc := strings.TrimSpace(it.Descripcion)
				if desc == "" {
					desc = rep.Nombre
				}
				precio := it.PrecioUnitarioCentavos
				if precio <= 0 {
					precio = rep.PrecioVentaCentavos
				}

				itemsDominio = append(itemsDominio, domain.ItemOrden{
					Tipo:                   "repuesto",
					RepuestoID:             it.RepuestoID,
					Descripcion:            desc,
					Cantidad:               it.Cantidad,
					PrecioUnitarioCentavos: precio,
				})

			default:
				return fmt.Errorf("%w: tipo de ítem inválido (%s), use mano_obra o repuesto", domain.ErrValidacion, it.Tipo)
			}
		}

		var err error
		ordenCreada, itemsCreados, err = store.Ordenes().Create(ctx, domain.OrdenTrabajo{
			Patente:         patente,
			Vehiculo:        vehiculo,
			ClienteNombre:   cliente,
			ClienteTelefono: telefono,
		}, itemsDominio)
		return err
	})

	if err != nil {
		return OrdenResponse{}, err
	}
	return MapOrdenToDTO(ordenCreada, itemsCreados), nil
}

func (uc *OrdenesUseCase) Listar(ctx context.Context, estado string) ([]OrdenResponse, error) {
	estado = strings.ToLower(strings.TrimSpace(estado))
	if estado != "" && estado != "abierta" && estado != "completada" && estado != "cancelada" {
		return nil, fmt.Errorf("%w: estado inválido (use abierta, completada o cancelada)", domain.ErrValidacion)
	}

	ordenes, err := uc.repo.List(ctx, estado)
	if err != nil {
		return nil, err
	}
	res := make([]OrdenResponse, 0, len(ordenes))
	for _, o := range ordenes {
		res = append(res, MapOrdenToDTO(o, nil))
	}
	return res, nil
}

func (uc *OrdenesUseCase) ObtenerDetalleEntidades(ctx context.Context, id int32) (domain.OrdenTrabajo, []domain.ItemOrden, error) {
	orden, err := uc.repo.GetByID(ctx, id)
	if err != nil {
		return domain.OrdenTrabajo{}, nil, err
	}
	items, err := uc.repo.ListItemsByOrdenID(ctx, id)
	if err != nil {
		return domain.OrdenTrabajo{}, nil, err
	}
	return orden, items, nil
}

func (uc *OrdenesUseCase) ObtenerPorID(ctx context.Context, id int32) (OrdenResponse, error) {
	orden, items, err := uc.ObtenerDetalleEntidades(ctx, id)
	if err != nil {
		return OrdenResponse{}, err
	}
	return MapOrdenToDTO(orden, items), nil
}

func (uc *OrdenesUseCase) Cerrar(ctx context.Context, ordenID int32, req CerrarOrdenRequest) (OrdenResponse, error) {
	if req.PorcentajeRecargo != 0 && req.PorcentajeRecargo != 3 && req.PorcentajeRecargo != 5 {
		return OrdenResponse{}, domain.ErrRecargoInvalido
	}

	var ordenCerrada domain.OrdenTrabajo
	var items []domain.ItemOrden

	err := uc.uow.Execute(ctx, func(store domain.RepositoryProvider) error {
		orden, err := store.Ordenes().GetByID(ctx, ordenID)
		if err != nil {
			return err
		}
		if orden.Estado != "abierta" {
			return domain.ErrOrdenNoAbierta
		}

		items, err = store.Ordenes().ListItemsByOrdenID(ctx, ordenID)
		if err != nil {
			return err
		}

		var subManoObra, subRepuestos int64
		for _, item := range items {
			subtotalItem := int64(item.Cantidad) * item.PrecioUnitarioCentavos
			if item.Tipo == "mano_obra" {
				subManoObra += subtotalItem
				continue
			}

			rep, err := store.Repuestos().GetByIDForUpdate(ctx, *item.RepuestoID)
			if err != nil {
				return err
			}
			if rep.StockActual < item.Cantidad {
				return fmt.Errorf("%w: %s (disponible: %d, requerido: %d)",
					domain.ErrStockInsuficiente, rep.Nombre, rep.StockActual, item.Cantidad)
			}
			if _, err := store.Repuestos().AjustarStock(ctx, rep.ID, -item.Cantidad); err != nil {
				return err
			}
			subRepuestos += subtotalItem
		}

		// Aritmética entera exacta en centavos (sin float64):
		// Recargo (0%, 3% o 5%) + desglose de IVA 21% (Neto = Total / 1.21)
		subtotalGeneral := subManoObra + subRepuestos
		montoRecargo := (subtotalGeneral*int64(req.PorcentajeRecargo) + 50) / 100
		totalFinal := subtotalGeneral + montoRecargo
		netoSinIVA := (totalFinal*100 + 60) / 121
		montoIVA := totalFinal - netoSinIVA

		ahora := time.Now().UTC()
		orden.Estado = "completada"
		orden.PorcentajeRecargo = req.PorcentajeRecargo
		orden.SubtotalManoObraCentavos = subManoObra
		orden.SubtotalRepuestosCentavos = subRepuestos
		orden.MontoRecargoCentavos = montoRecargo
		orden.NetoSinIVACentavos = netoSinIVA
		orden.MontoIVACentavos = montoIVA
		orden.TotalFinalCentavos = totalFinal
		orden.CerradaEn = &ahora

		ordenCerrada, err = store.Ordenes().Completar(ctx, orden)
		if err != nil {
			return err
		}

		_, err = store.Caja().RegistrarMovimiento(ctx, domain.MovimientoCaja{
			Tipo:                   "ingreso",
			Categoria:              "orden_trabajo",
			OrdenID:                &ordenCerrada.ID,
			MontoManoObraCentavos:  subManoObra,
			MontoRepuestosCentavos: subRepuestos,
			MontoTotalCentavos:     totalFinal,
			Descripcion:            fmt.Sprintf("Orden #%d - %s (%s)", ordenCerrada.ID, ordenCerrada.Vehiculo, ordenCerrada.Patente),
			Fecha:                  ahora,
		})
		return err
	})

	if err != nil {
		return OrdenResponse{}, err
	}
	return MapOrdenToDTO(ordenCerrada, items), nil
}

func (uc *OrdenesUseCase) Cancelar(ctx context.Context, ordenID int32) (OrdenResponse, error) {
	orden, err := uc.repo.GetByID(ctx, ordenID)
	if err != nil {
		return OrdenResponse{}, err
	}
	if orden.Estado != "abierta" {
		return OrdenResponse{}, domain.ErrOrdenNoAbierta
	}
	cancelada, err := uc.repo.Cancelar(ctx, ordenID)
	if err != nil {
		return OrdenResponse{}, err
	}
	return MapOrdenToDTO(cancelada, nil), nil
}

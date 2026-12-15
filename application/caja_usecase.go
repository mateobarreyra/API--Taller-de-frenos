package application

import (
	"context"
	"fmt"
	"strings"
	"time"

	"taller-frenos-api/domain"
)

var categoriasEgresoValidas = map[string]bool{
	"repuestos":      true,
	"insumos":        true,
	"administracion": true,
	"gastos_diarios": true,
	"sueldos":        true,
	"cheques":        true,
}

type CajaUseCase struct {
	repo domain.CajaRepository
}

func NewCajaUseCase(repo domain.CajaRepository) *CajaUseCase {
	return &CajaUseCase{repo: repo}
}

func (uc *CajaUseCase) RegistrarEgreso(ctx context.Context, req RegistrarEgresoRequest) (MovimientoCajaResponse, error) {
	categoria := strings.ToLower(strings.TrimSpace(req.Categoria))
	descripcion := strings.TrimSpace(req.Descripcion)

	if !categoriasEgresoValidas[categoria] {
		return MovimientoCajaResponse{}, fmt.Errorf("%w: categoría de egreso inválida", domain.ErrValidacion)
	}
	if req.MontoTotalCentavos <= 0 {
		return MovimientoCajaResponse{}, fmt.Errorf("%w: el monto del egreso debe ser mayor a 0", domain.ErrValidacion)
	}
	if descripcion == "" {
		return MovimientoCajaResponse{}, fmt.Errorf("%w: la descripción es obligatoria", domain.ErrValidacion)
	}

	fecha := time.Now().UTC()
	if strings.TrimSpace(req.Fecha) != "" {
		parsed, err := time.Parse("2006-01-02", strings.TrimSpace(req.Fecha))
		if err != nil {
			parsedRFC, errRFC := time.Parse(time.RFC3339, strings.TrimSpace(req.Fecha))
			if errRFC != nil {
				return MovimientoCajaResponse{}, fmt.Errorf("%w: formato de fecha inválido (use YYYY-MM-DD)", domain.ErrValidacion)
			}
			fecha = parsedRFC.UTC()
		} else {
			fecha = parsed.UTC()
		}
	}

	mov, err := uc.repo.RegistrarMovimiento(ctx, domain.MovimientoCaja{
		Tipo:               "egreso",
		Categoria:          categoria,
		MontoTotalCentavos: req.MontoTotalCentavos,
		Descripcion:        descripcion,
		Fecha:              fecha,
	})
	if err != nil {
		return MovimientoCajaResponse{}, err
	}
	return MapMovimientoToDTO(mov), nil
}

func (uc *CajaUseCase) ObtenerResumenMensual(ctx context.Context, mesParam string) (ResumenCajaResponse, error) {
	mesParam = strings.TrimSpace(mesParam)
	if mesParam == "" {
		mesParam = time.Now().UTC().Format("2006-01")
	}

	inicioMes, err := time.Parse("2006-01", mesParam)
	if err != nil {
		return ResumenCajaResponse{}, fmt.Errorf("%w: parámetro 'mes' inválido (use formato YYYY-MM)", domain.ErrValidacion)
	}
	inicioMes = inicioMes.UTC()
	finMes := inicioMes.AddDate(0, 1, 0)

	inicioStr := inicioMes.Format(time.RFC3339)
	finStr := finMes.Format(time.RFC3339)

	resumen, err := uc.repo.ObtenerResumenByRango(ctx, inicioStr, finStr)
	if err != nil {
		return ResumenCajaResponse{}, err
	}

	movimientos, err := uc.repo.ListByRango(ctx, inicioStr, finStr)
	if err != nil {
		return ResumenCajaResponse{}, err
	}

	movsDTO := make([]MovimientoCajaResponse, 0, len(movimientos))
	for _, m := range movimientos {
		movsDTO = append(movsDTO, MapMovimientoToDTO(m))
	}

	return ResumenCajaResponse{
		Periodo:                mesParam,
		TotalManoObraCentavos:  resumen.TotalManoObraCentavos,
		TotalRepuestosCentavos: resumen.TotalRepuestosCentavos,
		TotalIngresosCentavos:  resumen.TotalIngresosCentavos,
		TotalEgresosCentavos:   resumen.TotalEgresosCentavos,
		BalanceNetoCentavos:    resumen.BalanceNetoCentavos,
		Movimientos:            movsDTO,
	}, nil
}

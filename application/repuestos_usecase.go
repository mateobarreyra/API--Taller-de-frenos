package application

import (
	"context"
	"fmt"
	"strings"

	"taller-frenos-api/domain"
)

var categoriasRepuestoValidas = map[string]bool{
	"pastillas":  true,
	"discos":     true,
	"campanas":   true,
	"hidraulica": true,
	"liquidos":   true,
	"otros":      true,
}

type RepuestosUseCase struct {
	repo domain.RepuestoRepository
	uow  domain.UnitOfWork
}

func NewRepuestosUseCase(repo domain.RepuestoRepository, uow domain.UnitOfWork) *RepuestosUseCase {
	return &RepuestosUseCase{repo: repo, uow: uow}
}

func (uc *RepuestosUseCase) Crear(ctx context.Context, req CrearRepuestoRequest) (RepuestoResponse, error) {
	codigo := strings.ToUpper(strings.TrimSpace(req.Codigo))
	nombre := strings.TrimSpace(req.Nombre)
	categoria := strings.ToLower(strings.TrimSpace(req.Categoria))

	if codigo == "" || nombre == "" {
		return RepuestoResponse{}, fmt.Errorf("%w: código y nombre son obligatorios", domain.ErrValidacion)
	}
	if !categoriasRepuestoValidas[categoria] {
		return RepuestoResponse{}, fmt.Errorf("%w: categoría de repuesto inválida", domain.ErrValidacion)
	}
	if req.StockActual < 0 || req.StockMinimo < 0 || req.PrecioCostoCentavos < 0 || req.PrecioVentaCentavos < 0 {
		return RepuestoResponse{}, fmt.Errorf("%w: stock y precios no pueden ser negativos", domain.ErrValidacion)
	}

	creado, err := uc.repo.Create(ctx, domain.Repuesto{
		Codigo:              codigo,
		Nombre:              nombre,
		Categoria:           categoria,
		StockActual:         req.StockActual,
		StockMinimo:         req.StockMinimo,
		PrecioCostoCentavos: req.PrecioCostoCentavos,
		PrecioVentaCentavos: req.PrecioVentaCentavos,
	})
	if err != nil {
		return RepuestoResponse{}, err
	}
	return MapRepuestoToDTO(creado), nil
}

func (uc *RepuestosUseCase) Listar(ctx context.Context, soloStockBajo bool) ([]RepuestoResponse, error) {
	lista, err := uc.repo.List(ctx, soloStockBajo)
	if err != nil {
		return nil, err
	}
	res := make([]RepuestoResponse, 0, len(lista))
	for _, r := range lista {
		res = append(res, MapRepuestoToDTO(r))
	}
	return res, nil
}

func (uc *RepuestosUseCase) AjustarStock(ctx context.Context, id int32, req AjustarStockRequest) (RepuestoResponse, error) {
	if req.Delta == 0 {
		return RepuestoResponse{}, fmt.Errorf("%w: el ajuste de stock (delta) no puede ser 0", domain.ErrValidacion)
	}

	var actualizado domain.Repuesto
	err := uc.uow.Execute(ctx, func(store domain.RepositoryProvider) error {
		rep, err := store.Repuestos().GetByIDForUpdate(ctx, id)
		if err != nil {
			return err
		}
		if rep.StockActual+req.Delta < 0 {
			return fmt.Errorf("%w: stock resultante negativo para %s", domain.ErrStockInsuficiente, rep.Nombre)
		}
		actualizado, err = store.Repuestos().AjustarStock(ctx, id, req.Delta)
		return err
	})
	if err != nil {
		return RepuestoResponse{}, err
	}
	return MapRepuestoToDTO(actualizado), nil
}

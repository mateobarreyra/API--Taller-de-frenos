package domain

import "errors"

var (
	ErrNotFound              = errors.New("recurso no encontrado")
	ErrConflict              = errors.New("el recurso ya existe o entra en conflicto")
	ErrValidacion            = errors.New("datos de entrada inválidos")
	ErrStockInsuficiente     = errors.New("stock insuficiente para completar la orden")
	ErrOrdenNoAbierta        = errors.New("la orden ya fue completada o cancelada")
	ErrRecargoInvalido       = errors.New("porcentaje de recargo permitido: 0, 3 o 5")
	ErrCredencialesInvalidas = errors.New("usuario o contraseña incorrectos")
	ErrNoAutorizado          = errors.New("token inválido, ausente o expirado")
	ErrProhibido             = errors.New("no tenés permisos suficientes para realizar esta acción")
)

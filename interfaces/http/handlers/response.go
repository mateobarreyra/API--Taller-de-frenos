package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"

	"taller-frenos-api/domain"
)

type apiResponse struct {
	Data  any    `json:"data,omitempty"`
	Error string `json:"error,omitempty"`
}

func WriteJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if status == http.StatusNoContent || data == nil {
		return
	}
	_ = json.NewEncoder(w).Encode(apiResponse{Data: data})
}

func WriteError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	msg := "error interno del servidor"

	switch {
	case errors.Is(err, domain.ErrValidacion), errors.Is(err, domain.ErrRecargoInvalido):
		status = http.StatusBadRequest
		msg = err.Error()
	case errors.Is(err, domain.ErrCredencialesInvalidas), errors.Is(err, domain.ErrNoAutorizado):
		status = http.StatusUnauthorized
		msg = err.Error()
	case errors.Is(err, domain.ErrProhibido):
		status = http.StatusForbidden
		msg = err.Error()
	case errors.Is(err, domain.ErrNotFound):
		status = http.StatusNotFound
		msg = err.Error()
	case errors.Is(err, domain.ErrConflict),
		errors.Is(err, domain.ErrStockInsuficiente),
		errors.Is(err, domain.ErrOrdenNoAbierta):
		status = http.StatusConflict
		msg = err.Error()
	default:
		slog.Error("error no controlado en handler HTTP", "error", err)
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(apiResponse{Error: msg})
}

func DecodeJSON(r *http.Request, dst any) error {
	if r.Body == nil {
		return fmt.Errorf("%w: cuerpo de petición vacío", domain.ErrValidacion)
	}
	defer r.Body.Close()

	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	if err := dec.Decode(dst); err != nil {
		if errors.Is(err, io.EOF) {
			return fmt.Errorf("%w: cuerpo JSON requerido", domain.ErrValidacion)
		}
		return fmt.Errorf("%w: JSON inválido (%v)", domain.ErrValidacion, err)
	}
	return nil
}

func ParseIDParam(r *http.Request, param string) (int32, error) {
	raw := r.PathValue(param)
	id, err := strconv.ParseInt(raw, 10, 32)
	if err != nil || id <= 0 {
		return 0, fmt.Errorf("%w: parámetro '%s' inválido", domain.ErrValidacion, param)
	}
	return int32(id), nil
}

package handlers

import (
	"net/http"

	"taller-frenos-api/application"
)

type RepuestosHandler struct {
	uc *application.RepuestosUseCase
}

func NewRepuestosHandler(uc *application.RepuestosUseCase) *RepuestosHandler {
	return &RepuestosHandler{uc: uc}
}

func (h *RepuestosHandler) Crear(w http.ResponseWriter, r *http.Request) {
	var req application.CrearRepuestoRequest
	if err := DecodeJSON(r, &req); err != nil {
		WriteError(w, err)
		return
	}

	creado, err := h.uc.Crear(r.Context(), req)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusCreated, creado)
}

func (h *RepuestosHandler) Listar(w http.ResponseWriter, r *http.Request) {
	soloStockBajo := r.URL.Query().Get("stock_bajo") == "true"

	lista, err := h.uc.Listar(r.Context(), soloStockBajo)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, lista)
}

func (h *RepuestosHandler) AjustarStock(w http.ResponseWriter, r *http.Request) {
	id, err := ParseIDParam(r, "id")
	if err != nil {
		WriteError(w, err)
		return
	}

	var req application.AjustarStockRequest
	if err := DecodeJSON(r, &req); err != nil {
		WriteError(w, err)
		return
	}

	actualizado, err := h.uc.AjustarStock(r.Context(), id, req)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, actualizado)
}

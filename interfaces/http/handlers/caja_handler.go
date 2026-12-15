package handlers

import (
	"net/http"

	"taller-frenos-api/application"
)

type CajaHandler struct {
	uc *application.CajaUseCase
}

func NewCajaHandler(uc *application.CajaUseCase) *CajaHandler {
	return &CajaHandler{uc: uc}
}

func (h *CajaHandler) RegistrarEgreso(w http.ResponseWriter, r *http.Request) {
	var req application.RegistrarEgresoRequest
	if err := DecodeJSON(r, &req); err != nil {
		WriteError(w, err)
		return
	}

	mov, err := h.uc.RegistrarEgreso(r.Context(), req)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusCreated, mov)
}

func (h *CajaHandler) ObtenerResumenMensual(w http.ResponseWriter, r *http.Request) {
	mes := r.URL.Query().Get("mes")

	resumen, err := h.uc.ObtenerResumenMensual(r.Context(), mes)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, resumen)
}

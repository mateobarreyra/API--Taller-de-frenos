package handlers

import (
	"net/http"

	"taller-frenos-api/application"
)

type OrdenesHandler struct {
	uc *application.OrdenesUseCase
}

func NewOrdenesHandler(uc *application.OrdenesUseCase) *OrdenesHandler {
	return &OrdenesHandler{uc: uc}
}

func (h *OrdenesHandler) Crear(w http.ResponseWriter, r *http.Request) {
	var req application.CrearOrdenRequest
	if err := DecodeJSON(r, &req); err != nil {
		WriteError(w, err)
		return
	}

	creada, err := h.uc.Crear(r.Context(), req)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusCreated, creada)
}

func (h *OrdenesHandler) Listar(w http.ResponseWriter, r *http.Request) {
	estado := r.URL.Query().Get("estado")

	ordenes, err := h.uc.Listar(r.Context(), estado)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, ordenes)
}

func (h *OrdenesHandler) ObtenerPorID(w http.ResponseWriter, r *http.Request) {
	id, err := ParseIDParam(r, "id")
	if err != nil {
		WriteError(w, err)
		return
	}

	orden, err := h.uc.ObtenerPorID(r.Context(), id)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, orden)
}

func (h *OrdenesHandler) Cerrar(w http.ResponseWriter, r *http.Request) {
	id, err := ParseIDParam(r, "id")
	if err != nil {
		WriteError(w, err)
		return
	}

	var req application.CerrarOrdenRequest
	if err := DecodeJSON(r, &req); err != nil {
		WriteError(w, err)
		return
	}

	cerrada, err := h.uc.Cerrar(r.Context(), id, req)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, cerrada)
}

func (h *OrdenesHandler) Cancelar(w http.ResponseWriter, r *http.Request) {
	id, err := ParseIDParam(r, "id")
	if err != nil {
		WriteError(w, err)
		return
	}

	cancelada, err := h.uc.Cancelar(r.Context(), id)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, cancelada)
}

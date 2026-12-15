package handlers

import (
	"fmt"
	"net/http"

	"taller-frenos-api/application"
	"taller-frenos-api/infrastructure/export"
)

type ExportHandler struct {
	ordenesUC *application.OrdenesUseCase
	cajaUC    *application.CajaUseCase
}

func NewExportHandler(ordenesUC *application.OrdenesUseCase, cajaUC *application.CajaUseCase) *ExportHandler {
	return &ExportHandler{
		ordenesUC: ordenesUC,
		cajaUC:    cajaUC,
	}
}

func (h *ExportHandler) DescargarComprobanteOrden(w http.ResponseWriter, r *http.Request) {
	id, err := ParseIDParam(r, "id")
	if err != nil {
		WriteError(w, err)
		return
	}

	orden, items, err := h.ordenesUC.ObtenerDetalleEntidades(r.Context(), id)
	if err != nil {
		WriteError(w, err)
		return
	}

	pdfBytes, err := export.GenerarComprobanteOrdenPDF(orden, items)
	if err != nil {
		WriteError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="comprobante-orden-%d.pdf"`, orden.ID))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(pdfBytes)
}

func (h *ExportHandler) ExportarCajaCSV(w http.ResponseWriter, r *http.Request) {
	mes := r.URL.Query().Get("mes")

	resumen, err := h.cajaUC.ObtenerResumenMensual(r.Context(), mes)
	if err != nil {
		WriteError(w, err)
		return
	}

	csvBytes, err := export.GenerarReporteCajaCSV(resumen)
	if err != nil {
		WriteError(w, err)
		return
	}

	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="caja-%s.csv"`, resumen.Periodo))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(csvBytes)
}

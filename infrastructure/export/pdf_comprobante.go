package export

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/go-pdf/fpdf"

	"taller-frenos-api/domain"
)

func formatPesosARS(centavos int64) string {
	neg := centavos < 0
	if neg {
		centavos = -centavos
	}
	entero := centavos / 100
	dec := centavos % 100

	s := fmt.Sprintf("%d", entero)
	var partes []string
	for len(s) > 3 {
		partes = append([]string{s[len(s)-3:]}, partes...)
		s = s[:len(s)-3]
	}
	partes = append([]string{s}, partes...)

	res := fmt.Sprintf("$ %s,%02d", strings.Join(partes, "."), dec)
	if neg {
		return "-" + res
	}
	return res
}

func GenerarComprobanteOrdenPDF(orden domain.OrdenTrabajo, items []domain.ItemOrden) ([]byte, error) {
	pdf := fpdf.New("P", "mm", "A4", "")
	pdf.SetMargins(15, 15, 15)
	pdf.AddPage()

	tr := pdf.UnicodeTranslatorFromDescriptor("")

	// Encabezado del taller
	pdf.SetFont("Arial", "B", 16)
	pdf.CellFormat(120, 8, tr("TALLER DE FRENOS - COMPROBANTE DE SERVICIO"), "", 0, "L", false, 0, "")
	pdf.SetFont("Arial", "B", 13)
	pdf.CellFormat(60, 8, tr(fmt.Sprintf("ORDEN #%d", orden.ID)), "", 1, "R", false, 0, "")

	fechaMostrar := orden.CreadaEn
	etiquetaFecha := "Fecha de ingreso"
	if orden.CerradaEn != nil {
		fechaMostrar = *orden.CerradaEn
		etiquetaFecha = "Fecha de cierre"
	}

	pdf.SetFont("Arial", "", 10)
	pdf.SetTextColor(90, 90, 90)
	pdf.CellFormat(120, 6, tr(fmt.Sprintf("Estado: %s", strings.ToUpper(orden.Estado))), "", 0, "L", false, 0, "")
	pdf.CellFormat(60, 6, tr(fmt.Sprintf("%s: %s", etiquetaFecha, fechaMostrar.Format("02/01/2006 15:04"))), "", 1, "R", false, 0, "")
	pdf.SetTextColor(0, 0, 0)
	pdf.Ln(4)

	// Bloque de datos del cliente y vehículo
	pdf.SetFillColor(242, 244, 247)
	pdf.SetFont("Arial", "B", 10)
	pdf.CellFormat(180, 7, tr(" DATOS DEL CLIENTE Y VEHÍCULO"), "1", 1, "L", true, 0, "")

	pdf.SetFont("Arial", "", 10)
	pdf.CellFormat(90, 7, tr(fmt.Sprintf(" Cliente: %s", orden.ClienteNombre)), "1", 0, "L", false, 0, "")
	pdf.CellFormat(90, 7, tr(fmt.Sprintf(" Teléfono: %s", orden.ClienteTelefono)), "1", 1, "L", false, 0, "")
	pdf.CellFormat(90, 7, tr(fmt.Sprintf(" Vehículo: %s", orden.Vehiculo)), "1", 0, "L", false, 0, "")
	pdf.CellFormat(90, 7, tr(fmt.Sprintf(" Patente: %s", orden.Patente)), "1", 1, "L", false, 0, "")
	pdf.Ln(6)

	// Tabla de ítems
	pdf.SetFillColor(45, 55, 72)
	pdf.SetTextColor(255, 255, 255)
	pdf.SetFont("Arial", "B", 9)
	pdf.CellFormat(28, 8, tr("Tipo"), "1", 0, "C", true, 0, "")
	pdf.CellFormat(84, 8, tr("Descripción"), "1", 0, "L", true, 0, "")
	pdf.CellFormat(16, 8, tr("Cant."), "1", 0, "C", true, 0, "")
	pdf.CellFormat(26, 8, tr("Unitario"), "1", 0, "R", true, 0, "")
	pdf.CellFormat(26, 8, tr("Subtotal"), "1", 1, "R", true, 0, "")

	pdf.SetTextColor(0, 0, 0)
	pdf.SetFont("Arial", "", 9)

	var calcManoObra, calcRepuestos int64
	for _, it := range items {
		tipoEtiqueta := "Repuesto"
		if it.Tipo == "mano_obra" {
			tipoEtiqueta = "Mano Obra"
		}
		sub := int64(it.Cantidad) * it.PrecioUnitarioCentavos
		if it.Tipo == "mano_obra" {
			calcManoObra += sub
		} else {
			calcRepuestos += sub
		}

		pdf.CellFormat(28, 7, tr(tipoEtiqueta), "1", 0, "C", false, 0, "")
		pdf.CellFormat(84, 7, tr(" "+it.Descripcion), "1", 0, "L", false, 0, "")
		pdf.CellFormat(16, 7, fmt.Sprintf("%d", it.Cantidad), "1", 0, "C", false, 0, "")
		pdf.CellFormat(26, 7, formatPesosARS(it.PrecioUnitarioCentavos), "1", 0, "R", false, 0, "")
		pdf.CellFormat(26, 7, formatPesosARS(sub), "1", 1, "R", false, 0, "")
	}

	pdf.Ln(6)

	// Si la orden aún está abierta, mostramos los subtotales acumulados hasta el momento
	subManoObra := orden.SubtotalManoObraCentavos
	subRepuestos := orden.SubtotalRepuestosCentavos
	totalMostrar := orden.TotalFinalCentavos
	if orden.Estado == "abierta" {
		subManoObra = calcManoObra
		subRepuestos = calcRepuestos
		totalMostrar = subManoObra + subRepuestos
	}

	agregarFilaTotal := func(etiqueta string, valor int64, negrita bool) {
		if negrita {
			pdf.SetFont("Arial", "B", 10)
			pdf.SetFillColor(242, 244, 247)
		} else {
			pdf.SetFont("Arial", "", 9)
		}
		pdf.CellFormat(110, 7, "", "", 0, "L", false, 0, "")
		pdf.CellFormat(42, 7, tr(" "+etiqueta), "1", 0, "L", negrita, 0, "")
		pdf.CellFormat(28, 7, formatPesosARS(valor), "1", 1, "R", negrita, 0, "")
	}

	agregarFilaTotal("Subtotal Mano de Obra", subManoObra, false)
	agregarFilaTotal("Subtotal Repuestos", subRepuestos, false)

	if orden.PorcentajeRecargo > 0 {
		agregarFilaTotal(fmt.Sprintf("Recargo (%d%%)", orden.PorcentajeRecargo), orden.MontoRecargoCentavos, false)
	}
	if orden.Estado == "completada" {
		agregarFilaTotal("Neto Gravado", orden.NetoSinIVACentavos, false)
		agregarFilaTotal("IVA (21%)", orden.MontoIVACentavos, false)
	}
	agregarFilaTotal("TOTAL FINAL", totalMostrar, true)

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, fmt.Errorf("error generando PDF de orden #%d: %w", orden.ID, err)
	}
	return buf.Bytes(), nil
}

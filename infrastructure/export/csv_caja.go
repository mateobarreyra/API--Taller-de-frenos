package export

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"strconv"

	"taller-frenos-api/application"
)

func formatDecimalCSV(centavos int64) string {
	neg := centavos < 0
	if neg {
		centavos = -centavos
	}
	res := fmt.Sprintf("%d.%02d", centavos/100, centavos%100)
	if neg {
		return "-" + res
	}
	return res
}

func GenerarReporteCajaCSV(resumen application.ResumenCajaResponse) ([]byte, error) {
	var buf bytes.Buffer
	// BOM UTF-8 para correcta visualización de acentos en Excel/Calc
	buf.Write([]byte{0xEF, 0xBB, 0xBF})

	w := csv.NewWriter(&buf)

	headers := []string{
		"ID",
		"Fecha",
		"Tipo",
		"Categoria",
		"Orden_ID",
		"Descripcion",
		"Mano_Obra_ARS",
		"Repuestos_ARS",
		"Total_ARS",
	}
	if err := w.Write(headers); err != nil {
		return nil, fmt.Errorf("error escribiendo encabezados CSV: %w", err)
	}

	for _, m := range resumen.Movimientos {
		ordenIDStr := ""
		if m.OrdenID != nil {
			ordenIDStr = strconv.Itoa(int(*m.OrdenID))
		}

		row := []string{
			strconv.Itoa(int(m.ID)),
			m.Fecha.Format("2006-01-02 15:04"),
			m.Tipo,
			m.Categoria,
			ordenIDStr,
			m.Descripcion,
			formatDecimalCSV(m.MontoManoObraCentavos),
			formatDecimalCSV(m.MontoRepuestosCentavos),
			formatDecimalCSV(m.MontoTotalCentavos),
		}
		if err := w.Write(row); err != nil {
			return nil, fmt.Errorf("error escribiendo fila CSV: %w", err)
		}
	}

	// Fila separadora y resumen consolidado del período
	_ = w.Write([]string{})
	_ = w.Write([]string{"RESUMEN PERIODO", resumen.Periodo})
	_ = w.Write([]string{"Total Mano de Obra (ARS)", formatDecimalCSV(resumen.TotalManoObraCentavos)})
	_ = w.Write([]string{"Total Repuestos (ARS)", formatDecimalCSV(resumen.TotalRepuestosCentavos)})
	_ = w.Write([]string{"Total Ingresos (ARS)", formatDecimalCSV(resumen.TotalIngresosCentavos)})
	_ = w.Write([]string{"Total Egresos (ARS)", formatDecimalCSV(resumen.TotalEgresosCentavos)})
	_ = w.Write([]string{"Balance Neto (ARS)", formatDecimalCSV(resumen.BalanceNetoCentavos)})

	w.Flush()
	if err := w.Error(); err != nil {
		return nil, fmt.Errorf("error finalizando archivo CSV: %w", err)
	}

	return buf.Bytes(), nil
}

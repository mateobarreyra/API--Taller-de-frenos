package application

import (
	"time"

	"taller-frenos-api/domain"
)

// --- DTOs de Repuestos ---

type CrearRepuestoRequest struct {
	Codigo              string `json:"codigo"`
	Nombre              string `json:"nombre"`
	Categoria           string `json:"categoria"`
	StockActual         int32  `json:"stock_actual"`
	StockMinimo         int32  `json:"stock_minimo"`
	PrecioCostoCentavos int64  `json:"precio_costo_centavos"`
	PrecioVentaCentavos int64  `json:"precio_venta_centavos"`
}

type AjustarStockRequest struct {
	Delta int32 `json:"delta"`
}

type RepuestoResponse struct {
	ID                  int32  `json:"id"`
	Codigo              string `json:"codigo"`
	Nombre              string `json:"nombre"`
	Categoria           string `json:"categoria"`
	StockActual         int32  `json:"stock_actual"`
	StockMinimo         int32  `json:"stock_minimo"`
	StockBajo           bool   `json:"stock_bajo"`
	PrecioCostoCentavos int64  `json:"precio_costo_centavos"`
	PrecioVentaCentavos int64  `json:"precio_venta_centavos"`
}

func MapRepuestoToDTO(r domain.Repuesto) RepuestoResponse {
	return RepuestoResponse{
		ID:                  r.ID,
		Codigo:              r.Codigo,
		Nombre:              r.Nombre,
		Categoria:           r.Categoria,
		StockActual:         r.StockActual,
		StockMinimo:         r.StockMinimo,
		StockBajo:           r.StockActual <= r.StockMinimo,
		PrecioCostoCentavos: r.PrecioCostoCentavos,
		PrecioVentaCentavos: r.PrecioVentaCentavos,
	}
}

// --- DTOs de Órdenes de Trabajo ---

type CrearItemOrdenRequest struct {
	Tipo                   string `json:"tipo"` // "mano_obra" | "repuesto"
	RepuestoID             *int32 `json:"repuesto_id,omitempty"`
	Descripcion            string `json:"descripcion"`
	Cantidad               int32  `json:"cantidad"`
	PrecioUnitarioCentavos int64  `json:"precio_unitario_centavos"`
}

type CrearOrdenRequest struct {
	Patente         string                  `json:"patente"`
	Vehiculo        string                  `json:"vehiculo"`
	ClienteNombre   string                  `json:"cliente_nombre"`
	ClienteTelefono string                  `json:"cliente_telefono"`
	Items           []CrearItemOrdenRequest `json:"items"`
}

type CerrarOrdenRequest struct {
	PorcentajeRecargo int32 `json:"porcentaje_recargo"` // 0, 3 o 5
}

type ItemOrdenResponse struct {
	ID                     int32  `json:"id"`
	Tipo                   string `json:"tipo"`
	RepuestoID             *int32 `json:"repuesto_id,omitempty"`
	Descripcion            string `json:"descripcion"`
	Cantidad               int32  `json:"cantidad"`
	PrecioUnitarioCentavos int64  `json:"precio_unitario_centavos"`
	SubtotalCentavos       int64  `json:"subtotal_centavos"`
}

type OrdenResponse struct {
	ID                        int32               `json:"id"`
	Patente                   string              `json:"patente"`
	Vehiculo                  string              `json:"vehiculo"`
	ClienteNombre             string              `json:"cliente_nombre"`
	ClienteTelefono           string              `json:"cliente_telefono"`
	Estado                    string              `json:"estado"`
	PorcentajeRecargo         int32               `json:"porcentaje_recargo"`
	SubtotalManoObraCentavos  int64               `json:"subtotal_mano_obra_centavos"`
	SubtotalRepuestosCentavos int64               `json:"subtotal_repuestos_centavos"`
	MontoRecargoCentavos      int64               `json:"monto_recargo_centavos"`
	NetoSinIVACentavos        int64               `json:"neto_sin_iva_centavos"`
	MontoIVACentavos          int64               `json:"monto_iva_centavos"`
	TotalFinalCentavos        int64               `json:"total_final_centavos"`
	CreadaEn                  time.Time           `json:"creada_en"`
	CerradaEn                 *time.Time          `json:"cerrada_en,omitempty"`
	Items                     []ItemOrdenResponse `json:"items,omitempty"`
}

func MapOrdenToDTO(o domain.OrdenTrabajo, items []domain.ItemOrden) OrdenResponse {
	itemsDTO := make([]ItemOrdenResponse, 0, len(items))
	for _, it := range items {
		itemsDTO = append(itemsDTO, ItemOrdenResponse{
			ID:                     it.ID,
			Tipo:                   it.Tipo,
			RepuestoID:             it.RepuestoID,
			Descripcion:            it.Descripcion,
			Cantidad:               it.Cantidad,
			PrecioUnitarioCentavos: it.PrecioUnitarioCentavos,
			SubtotalCentavos:       int64(it.Cantidad) * it.PrecioUnitarioCentavos,
		})
	}
	return OrdenResponse{
		ID:                        o.ID,
		Patente:                   o.Patente,
		Vehiculo:                  o.Vehiculo,
		ClienteNombre:             o.ClienteNombre,
		ClienteTelefono:           o.ClienteTelefono,
		Estado:                    o.Estado,
		PorcentajeRecargo:         o.PorcentajeRecargo,
		SubtotalManoObraCentavos:  o.SubtotalManoObraCentavos,
		SubtotalRepuestosCentavos: o.SubtotalRepuestosCentavos,
		MontoRecargoCentavos:      o.MontoRecargoCentavos,
		NetoSinIVACentavos:        o.NetoSinIVACentavos,
		MontoIVACentavos:          o.MontoIVACentavos,
		TotalFinalCentavos:        o.TotalFinalCentavos,
		CreadaEn:                  o.CreadaEn,
		CerradaEn:                 o.CerradaEn,
		Items:                     itemsDTO,
	}
}

// --- DTOs de Caja ---

type RegistrarEgresoRequest struct {
	Categoria          string `json:"categoria"`
	MontoTotalCentavos int64  `json:"monto_total_centavos"`
	Descripcion        string `json:"descripcion"`
	Fecha              string `json:"fecha,omitempty"` // Opcional: "YYYY-MM-DD" o RFC3339
}

type MovimientoCajaResponse struct {
	ID                     int32     `json:"id"`
	Tipo                   string    `json:"tipo"`
	Categoria              string    `json:"categoria"`
	OrdenID                *int32    `json:"orden_id,omitempty"`
	MontoManoObraCentavos  int64     `json:"monto_mano_obra_centavos"`
	MontoRepuestosCentavos int64     `json:"monto_repuestos_centavos"`
	MontoTotalCentavos     int64     `json:"monto_total_centavos"`
	Descripcion            string    `json:"descripcion"`
	Fecha                  time.Time `json:"fecha"`
}

type ResumenCajaResponse struct {
	Periodo                string                   `json:"periodo"`
	TotalManoObraCentavos  int64                    `json:"total_mano_obra_centavos"`
	TotalRepuestosCentavos int64                    `json:"total_repuestos_centavos"`
	TotalIngresosCentavos  int64                    `json:"total_ingresos_centavos"`
	TotalEgresosCentavos   int64                    `json:"total_egresos_centavos"`
	BalanceNetoCentavos    int64                    `json:"balance_neto_centavos"`
	Movimientos            []MovimientoCajaResponse `json:"movimientos"`
}

func MapMovimientoToDTO(m domain.MovimientoCaja) MovimientoCajaResponse {
	return MovimientoCajaResponse{
		ID:                     m.ID,
		Tipo:                   m.Tipo,
		Categoria:              m.Categoria,
		OrdenID:                m.OrdenID,
		MontoManoObraCentavos:  m.MontoManoObraCentavos,
		MontoRepuestosCentavos: m.MontoRepuestosCentavos,
		MontoTotalCentavos:     m.MontoTotalCentavos,
		Descripcion:            m.Descripcion,
		Fecha:                  m.Fecha,
	}
}

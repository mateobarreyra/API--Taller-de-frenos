package domain

import "time"

type Usuario struct {
	ID           int32
	Username     string
	PasswordHash string
	Rol          string
	CreadoEn     time.Time
}

type Repuesto struct {
	ID                  int32
	Codigo              string
	Nombre              string
	Categoria           string
	StockActual         int32
	StockMinimo         int32
	PrecioCostoCentavos int64
	PrecioVentaCentavos int64
}

type OrdenTrabajo struct {
	ID                        int32
	Patente                   string
	Vehiculo                  string
	ClienteNombre             string
	ClienteTelefono           string
	Estado                    string
	PorcentajeRecargo         int32
	SubtotalManoObraCentavos  int64
	SubtotalRepuestosCentavos int64
	MontoRecargoCentavos      int64
	NetoSinIVACentavos        int64
	MontoIVACentavos          int64
	TotalFinalCentavos        int64
	CreadaEn                  time.Time
	CerradaEn                 *time.Time
}

type ItemOrden struct {
	ID                     int32
	OrdenID                int32
	Tipo                   string // "mano_obra" | "repuesto"
	RepuestoID             *int32
	Descripcion            string
	Cantidad               int32
	PrecioUnitarioCentavos int64
}

type MovimientoCaja struct {
	ID                     int32
	Tipo                   string // "ingreso" | "egreso"
	Categoria              string
	OrdenID                *int32
	MontoManoObraCentavos  int64
	MontoRepuestosCentavos int64
	MontoTotalCentavos     int64
	Descripcion            string
	Fecha                  time.Time
}

type ResumenCaja struct {
	TotalManoObraCentavos  int64
	TotalRepuestosCentavos int64
	TotalIngresosCentavos  int64
	TotalEgresosCentavos   int64
	BalanceNetoCentavos    int64
}

type IdempotencyRecord struct {
	Key          string
	Endpoint     string
	StatusCode   int
	ResponseBody []byte
	CreadaEn     time.Time
}

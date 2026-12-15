Capitulo 6: Exportacion de Comprobantes PDF y Reportes Mensuales CSV

En esta sexta etapa se incorporo la generacion de documentos descargables en el paquete infrastructure/export/ junto con sus endpoints HTTP correspondientes, permitiendo emitir comprobantes de servicio en formato PDF para los clientes del taller y exportar la planilla contable mensual en formato CSV.

Generacion de comprobantes PDF por orden (infrastructure/export/pdf_comprobante.go)

Se implemento GenerarComprobanteOrdenPDF utilizando la libreria github.com/go-pdf/fpdf sobre hoja A4:

Formateo monetario local: la funcion auxiliar formatPesosARS convierte los montos almacenados en centavos (int64) a representacion en pesos argentinos con separador de miles y dos decimales ($ XX.XXX,XX).

Encabezado y datos del vehiculo: muestra el numero de orden, estado actual, fecha de ingreso o cierre y un bloque con nombre y telefono del cliente, modelo del vehiculo y patente.

Detalle de items: renderiza una tabla discriminando renglones de mano de obra y repuestos con descripcion, cantidad, precio unitario y subtotal.

Desglose financiero: si la orden esta abierta calcula los subtotales acumulados hasta el momento; si esta completada detalla subtotal de mano de obra, subtotal de repuestos, porcentaje y monto de recargo aplicado (0%, 3% o 5%), importe neto gravado, IVA (21%) y total final.

Exportacion mensual de caja en CSV (infrastructure/export/csv_caja.go)

Se implemento GenerarReporteCajaCSV utilizando el paquete estandar encoding/csv:

Compatibilidad con planillas de calculo: escribe la marca BOM UTF-8 al inicio del archivo para asegurar la correcta visualizacion de acentos y caracteres especiales en Excel y LibreOffice Calc.

Detalle de movimientos: exporta cada asiento del periodo con columnas ID, Fecha, Tipo, Categoria, Orden_ID, Descripcion, Mano_Obra_ARS, Repuestos_ARS y Total_ARS formateadas con dos decimales mediante formatDecimalCSV.

Resumen consolidado: agrega al pie del archivo los totales mensuales de mano de obra, repuestos, ingresos, egresos y balance neto del periodo consultado.

Handler de exportacion y cabeceras HTTP (interfaces/http/handlers/export_handler.go)

Se creo ExportHandler conectando OrdenesUseCase y CajaUseCase con los generadores de infrastructure/export/:

DescargarComprobanteOrden: obtiene la orden y sus items asociados, genera el PDF en memoria y responde con Content-Type application/pdf y cabecera Content-Disposition attachment para descargar comprobante-orden-{id}.pdf.

ExportarCajaCSV: consulta el resumen mensual (parametro opcional ?mes=YYYY-MM), genera el CSV y responde con Content-Type text/csv; charset=utf-8 y descarga directa como caja-{periodo}.csv.

Integracion en el enrutador y punto de entrada (router.go y cmd/api/main.go)

En interfaces/http/router.go se registraron los nuevos endpoints respetando la matriz de permisos por rol:

GET /api/v1/ordenes/{id}/comprobante.pdf: accesible para usuarios autenticados con rol admin u operador.

GET /api/v1/caja/exportar.csv: restringido exclusivamente al rol admin mediante RequireRole("admin").

En cmd/api/main.go se instancio ExportHandler inyectando los casos de uso de ordenes y caja dentro de la configuracion del servidor.

Verificacion del capitulo

Para sincronizar dependencias, compilar y probar la descarga real de ambos archivos desde la terminal:

Sincronizar dependencias y compilar: go mod tidy && make build && go vet ./...

Crear y cerrar una orden de trabajo con recargo mediante POST a /api/v1/ordenes y /api/v1/ordenes/1/cerrar usando un token de administrador.

Descargar el comprobante PDF desde GET /api/v1/ordenes/1/comprobante.pdf y comprobar su estructura con el comando file.

Descargar el reporte mensual desde GET /api/v1/caja/exportar.csv y verificar las filas de movimientos y totales consolidados.
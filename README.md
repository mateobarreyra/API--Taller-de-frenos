Capitulo 3: Casos de Uso, DTOs y Logica Financiera del Taller

En esta tercera etapa se implemento la capa de logica de aplicacion en application/, respetando la regla de dependencia de Clean Architecture: este paquete depende unicamente de las interfaces y entidades definidas en domain/ y de la biblioteca estandar de Go, sin importar detalles de HTTP ni de base de datos.

Desacoplamiento mediante DTOs (application/dto.go)

Se definieron estructuras de transferencia de datos (Data Transfer Objects) para separar el contrato externo de la API de las entidades internas del dominio:

Repuestos: CrearRepuestoRequest, AjustarStockRequest y RepuestoResponse (incluye el indicador calculado stock_bajo cuando el stock actual es menor o igual al minimo).

Ordenes de trabajo: CrearOrdenRequest, CrearItemOrdenRequest, CerrarOrdenRequest, OrdenResponse e ItemOrdenResponse (calcula subtotal_centavos por renglon).

Caja: RegistrarEgresoRequest, MovimientoCajaResponse y ResumenCajaResponse.

Mappers explicitos (MapRepuestoToDTO, MapOrdenToDTO y MapMovimientoToDTO) para transformar entidades del dominio hacia los contratos de respuesta.

Gestion de inventario de repuestos (application/repuestos_usecase.go)

Se implemento RepuestosUseCase para administrar el catalogo y las existencias del taller:

Crear: normaliza codigo en mayusculas y categoria en minusculas, valida categorias permitidas (pastillas, discos, campanas, hidraulica, liquidos, otros) y rechaza stocks o precios negativos.

Listar: devuelve el inventario completo o filtrado por articulos con stock bajo.

AjustarStock: ejecuta una transaccion mediante UnitOfWork bloqueando la fila del repuesto con GetByIDForUpdate (SELECT ... FOR UPDATE) para impedir que un descuento deje el stock en valores negativos.

Ordenes de trabajo y cierre financiero transaccional (application/ordenes_usecase.go)

Se implemento OrdenesUseCase para gestionar el ciclo de vida completo de una orden de reparacion:

Crear: valida datos del vehiculo y cliente, acumula cantidades por repuesto para verificar disponibilidad real en inventario y completa automaticamente la descripcion y el precio de venta vigente desde el catalogo cuando no se especifican en la peticion.

Listar, ObtenerPorID y Cancelar: consulta ordenes por estado (abierta, completada, cancelada), recupera sus items asociados y permite cancelar ordenes que aun permanecen abiertas.

Cerrar: coordina de forma atomica (ACID) mediante UnitOfWork cuatro operaciones criticas dentro de una misma transaccion:

Bloquea cada repuesto involucrado con GetByIDForUpdate, verifica stock suficiente y descuenta las unidades consumidas.

Calcula subtotales discriminando mano de obra de repuestos.

Aplica aritmetica entera exacta en centavos (sin float64) para calcular el recargo segun condicion de cobro (0%, 3% o 5%), el total final, el importe neto gravado (Total / 1.21) y el IVA (21%).

Marca la orden como completada y registra automaticamente el asiento de ingreso en movimientos_caja discriminando mano de obra y repuestos.

Libro de caja y balance mensual (application/caja_usecase.go)

Se implemento CajaUseCase para el control financiero operativo:

RegistrarEgreso: valida categorias operativas (repuestos, insumos, administracion, gastos_diarios, sueldos, cheques), exige montos positivos y admite fechas en formato YYYY-MM-DD o RFC3339.

ObtenerResumenMensual: calcula el rango temporal del periodo solicitado (formato YYYY-MM, tomando el mes actual por defecto) y devuelve los totales de mano de obra, repuestos, ingresos, egresos, balance neto y el listado de movimientos del mes.

Verificacion del capitulo

Para comprobar la compilacion y el aislamiento de dependencias de la capa application desde la raiz del proyecto:

Compilar todos los paquetes: go build ./...

Analizar posibles errores estaticos: go vet ./...

Verificar que application no importe paquetes de infraestructura ni HTTP: go list -f '{{.Imports}}' ./application
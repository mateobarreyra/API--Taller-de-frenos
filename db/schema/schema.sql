CREATE TABLE usuarios (
    id SERIAL PRIMARY KEY,
    username VARCHAR(50) UNIQUE NOT NULL,
    password_hash TEXT NOT NULL,
    rol VARCHAR(20) NOT NULL CHECK (rol IN ('admin', 'operador')),
    creado_en TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE repuestos (
    id SERIAL PRIMARY KEY,
    codigo VARCHAR(40) UNIQUE NOT NULL,
    nombre VARCHAR(120) NOT NULL,
    categoria VARCHAR(40) NOT NULL CHECK (categoria IN (
        'pastillas', 'discos', 'campanas', 'hidraulica', 'liquidos', 'otros'
    )),
    stock_actual INT NOT NULL DEFAULT 0 CHECK (stock_actual >= 0),
    stock_minimo INT NOT NULL DEFAULT 2 CHECK (stock_minimo >= 0),
    precio_costo_centavos BIGINT NOT NULL DEFAULT 0 CHECK (precio_costo_centavos >= 0),
    precio_venta_centavos BIGINT NOT NULL DEFAULT 0 CHECK (precio_venta_centavos >= 0)
);

CREATE TABLE ordenes_trabajo (
    id SERIAL PRIMARY KEY,
    patente VARCHAR(15) NOT NULL,
    vehiculo VARCHAR(100) NOT NULL,
    cliente_nombre VARCHAR(100) NOT NULL,
    cliente_telefono VARCHAR(30) NOT NULL DEFAULT '',
    estado VARCHAR(20) NOT NULL DEFAULT 'abierta' CHECK (estado IN ('abierta', 'completada', 'cancelada')),
    porcentaje_recargo INT NOT NULL DEFAULT 0 CHECK (porcentaje_recargo IN (0, 3, 5)),
    subtotal_mano_obra_centavos BIGINT NOT NULL DEFAULT 0,
    subtotal_repuestos_centavos BIGINT NOT NULL DEFAULT 0,
    monto_recargo_centavos BIGINT NOT NULL DEFAULT 0,
    neto_sin_iva_centavos BIGINT NOT NULL DEFAULT 0,
    monto_iva_centavos BIGINT NOT NULL DEFAULT 0,
    total_final_centavos BIGINT NOT NULL DEFAULT 0,
    creada_en TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    cerrada_en TIMESTAMPTZ
);

CREATE TABLE orden_items (
    id SERIAL PRIMARY KEY,
    orden_id INT NOT NULL REFERENCES ordenes_trabajo(id) ON DELETE CASCADE,
    tipo VARCHAR(20) NOT NULL CHECK (tipo IN ('mano_obra', 'repuesto')),
    repuesto_id INT REFERENCES repuestos(id) ON DELETE RESTRICT,
    descripcion VARCHAR(150) NOT NULL,
    cantidad INT NOT NULL CHECK (cantidad > 0),
    precio_unitario_centavos BIGINT NOT NULL CHECK (precio_unitario_centavos >= 0),
    CONSTRAINT chk_item_repuesto_id CHECK (
        (tipo = 'repuesto' AND repuesto_id IS NOT NULL) OR
        (tipo = 'mano_obra' AND repuesto_id IS NULL)
    )
);

CREATE TABLE movimientos_caja (
    id SERIAL PRIMARY KEY,
    tipo VARCHAR(15) NOT NULL CHECK (tipo IN ('ingreso', 'egreso')),
    categoria VARCHAR(40) NOT NULL CHECK (categoria IN (
        'orden_trabajo', 'venta_mostrador',
        'repuestos', 'insumos', 'administracion', 'gastos_diarios', 'sueldos', 'cheques'
    )),
    orden_id INT REFERENCES ordenes_trabajo(id) ON DELETE SET NULL,
    monto_mano_obra_centavos BIGINT NOT NULL DEFAULT 0,
    monto_repuestos_centavos BIGINT NOT NULL DEFAULT 0,
    monto_total_centavos BIGINT NOT NULL CHECK (monto_total_centavos >= 0),
    descripcion VARCHAR(200) NOT NULL,
    fecha TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE idempotency_keys (
    key VARCHAR(100) PRIMARY KEY,
    endpoint VARCHAR(150) NOT NULL,
    status_code INT NOT NULL,
    response_body JSONB NOT NULL,
    creada_en TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_ordenes_estado ON ordenes_trabajo(estado);
CREATE INDEX idx_caja_fecha_tipo ON movimientos_caja(fecha, tipo);

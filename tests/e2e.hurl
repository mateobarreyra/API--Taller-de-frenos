# 1. Healthcheck público
GET http://localhost:8080/health
HTTP 200
[Asserts]
jsonpath "$.data.status" == "ok"

# 2. Acceso denegado sin token (401)
GET http://localhost:8080/api/v1/caja/resumen
HTTP 401

# 3. Autenticación como administrador
POST http://localhost:8080/api/v1/auth/login
Content-Type: application/json
{
  "username": "admin",
  "password": "{{admin_pass}}"
}
HTTP 200
[Captures]
admin_token: jsonpath "$.data.access_token"
refresh_token: jsonpath "$.data.refresh_token"
[Asserts]
jsonpath "$.data.token_type" == "Bearer"

# 4. Alta idempotente de un repuesto en inventario
POST http://localhost:8080/api/v1/repuestos
Authorization: Bearer {{admin_token}}
Content-Type: application/json
Idempotency-Key: idem-{{run_id}}
{
  "codigo": "DISC-{{run_id}}",
  "nombre": "Disco Ventilado Delantero",
  "categoria": "discos",
  "stock_actual": 8,
  "stock_minimo": 2,
  "precio_costo_centavos": 2500000,
  "precio_venta_centavos": 4000000
}
HTTP 201
[Captures]
repuesto_id: jsonpath "$.data.id"
[Asserts]
jsonpath "$.data.stock_actual" == 8

# 5. Creación de una orden de trabajo (mano de obra + 2 discos)
POST http://localhost:8080/api/v1/ordenes
Authorization: Bearer {{admin_token}}
Content-Type: application/json
{
  "patente": "AF456GH",
  "vehiculo": "Ford Focus 2.0",
  "cliente_nombre": "Martin Rodriguez",
  "cliente_telefono": "2494112233",
  "items": [
    {
      "tipo": "mano_obra",
      "descripcion": "Cambio de discos delanteros",
      "cantidad": 1,
      "precio_unitario_centavos": 3000000
    },
    {
      "tipo": "repuesto",
      "repuesto_id": {{repuesto_id}},
      "cantidad": 2
    }
  ]
}
HTTP 201
[Captures]
orden_id: jsonpath "$.data.id"
[Asserts]
jsonpath "$.data.estado" == "abierta"

# 6. Cierre de orden con recargo del 5% (3000000 + 8000000 = 11000000 + 5% = 11550000)
POST http://localhost:8080/api/v1/ordenes/{{orden_id}}/cerrar
Authorization: Bearer {{admin_token}}
Content-Type: application/json
{
  "porcentaje_recargo": 5
}
HTTP 200
[Asserts]
jsonpath "$.data.estado" == "completada"
jsonpath "$.data.monto_recargo_centavos" == 550000
jsonpath "$.data.total_final_centavos" == 11550000

# 7. Descarga de comprobante PDF
GET http://localhost:8080/api/v1/ordenes/{{orden_id}}/comprobante.pdf
Authorization: Bearer {{admin_token}}
HTTP 200
[Asserts]
header "Content-Type" == "application/pdf"

# 8. Consulta de resumen mensual de caja
GET http://localhost:8080/api/v1/caja/resumen
Authorization: Bearer {{admin_token}}
HTTP 200
[Asserts]
jsonpath "$.data.balance_neto_centavos" >= 11550000

# 9. Exportación CSV de caja
GET http://localhost:8080/api/v1/caja/exportar.csv
Authorization: Bearer {{admin_token}}
HTTP 200
[Asserts]
header "Content-Type" contains "text/csv"

# 10. Scraping de métricas Prometheus RED
GET http://localhost:8080/metrics
HTTP 200
[Asserts]
body contains "http_requests_total"
body contains "http_request_duration_seconds"
Capitulo 4: Capa HTTP REST, Idempotencia, CORS y Graceful Shutdown

En esta cuarta etapa se construyo la capa de presentacion HTTP en interfaces/http/ y el punto de entrada del servidor en cmd/api/main.go. Los handlers actuan unicamente como adaptadores de frontera entre HTTP y los casos de uso de application/, delegando toda la logica de negocio y trabajando exclusivamente con DTOs.

Respuestas uniformes y traduccion de errores (interfaces/http/handlers/response.go)

Se estandarizo la comunicacion JSON y el manejo de errores en toda la API:

WriteJSON: serializa todas las respuestas exitosas bajo el formato uniforme {"data": ...} con cabecera Content-Type application/json.

WriteError: traduce los errores semanticos del dominio a codigos de estado HTTP sin exponer detalles internos de PostgreSQL (400 Bad Request para validaciones y recargos invalidos, 401 Unauthorized para credenciales, 404 Not Found para recursos inexistentes, 409 Conflict para conflictos de unicidad, stock insuficiente u ordenes ya cerradas, y 500 Internal Server Error para fallos no controlados).

DecodeJSON y ParseIDParam: decodifican el cuerpo JSON rechazando campos desconocidos (DisallowUnknownFields) y validan identificadores numericos positivos en las rutas.

Handlers RESTful por recurso (interfaces/http/handlers/)

Se implementaron tres manejadores desacoplados que traducen peticiones HTTP a DTOs de entrada y salida:

repuestos_handler.go: gestiona GET /api/v1/repuestos (con filtro opcional ?stock_bajo=true), POST /api/v1/repuestos y PATCH /api/v1/repuestos/{id}/stock.

ordenes_handler.go: gestiona GET /api/v1/ordenes (con filtro opcional ?estado=abierta|completada|cancelada), POST /api/v1/ordenes, GET /api/v1/ordenes/{id}, POST /api/v1/ordenes/{id}/cerrar y POST /api/v1/ordenes/{id}/cancelar.

caja_handler.go: gestiona POST /api/v1/caja/egresos y GET /api/v1/caja/resumen (con parametro opcional ?mes=YYYY-MM).

Middlewares transversales (interfaces/http/middleware/)

Se incorporaron middlewares encadenados sobre el enrutador principal:

CORS (cors_logging.go): configura cabeceras Access-Control-Allow-Origin, metodos permitidos, cabeceras personalizadas (Authorization, Idempotency-Key) y responde 204 No Content ante peticiones preflight OPTIONS.

Logging estructurado (cors_logging.go): utiliza log/slog y un statusRecorder para registrar en formato JSON el metodo, ruta, codigo de estado HTTP, duracion en milisegundos e IP remota de cada peticion.

Idempotencia (idempotency.go): intercepta peticiones POST que incluyan la cabecera Idempotency-Key. Consulta la tabla idempotency_keys en PostgreSQL y, si la clave ya fue utilizada en el mismo endpoint, devuelve inmediatamente el codigo y cuerpo almacenados agregando la cabecera X-Idempotent-Replay: true sin duplicar registros en la base de datos.

Enrutador y punto de entrada con apagado ordenado (interfaces/http/router.go y cmd/api/main.go)

En router.go se configuraron las rutas utilizando http.NewServeMux con patrones explicitos de metodo y ruta, incluyendo el endpoint GET /health para verificacion de disponibilidad.

En cmd/api/main.go se realizo la inyeccion de dependencias conectando el pool de PostgreSQL y SQLUnitOfWork con los casos de uso y handlers. Se configuro el servidor HTTP con timeouts explicitos de lectura, escritura e inactividad, y se implemento graceful shutdown mediante signal.NotifyContext para interceptar señales SIGINT y SIGTERM, dejando de aceptar conexiones nuevas y finalizando las peticiones en curso antes de cerrar la aplicacion.

Verificacion del capitulo

Para compilar, levantar el servidor y comprobar el funcionamiento de los endpoints y la idempotencia:

Compilar y verificar analisis estatico: make build && go vet ./...

Iniciar el servidor cargando variables de entorno: set -a && source .env && set +a && ./tmp/taller-frenos-api

Verificar disponibilidad: curl -i http://localhost:8080/health

Probar alta idempotente enviando dos peticiones POST consecutivas a /api/v1/repuestos con la misma cabecera Idempotency-Key y verificar la cabecera X-Idempotent-Replay: true en la segunda respuesta.
Capitulo 5: Autenticacion JWT (HS256), Refresh Token, bcrypt y Control de Acceso por Roles (RBAC)

En esta quinta etapa se incorporo la capa de autenticacion y autorizacion sin estado (stateless) en la API, protegiendo las operaciones del taller mediante tokens JWT firmados con algoritmo HS256, encriptacion de contraseñas con bcrypt y control de permisos basado en roles (admin y operador).

Errores semanticos de autenticacion y autorizacion (domain/errors.go y response.go)

Se ampliaron los errores del dominio para distinguir entre falta de credenciales validas y falta de privilegios:

ErrNoAutorizado: mapeado en la capa HTTP al codigo 401 Unauthorized cuando el token esta ausente, mal formado, expirado o tiene firma invalida.

ErrProhibido: mapeado al codigo 403 Forbidden cuando un usuario autenticado intenta ejecutar una accion reservada para otro rol.

Caso de uso de autenticacion y gestion de tokens (application/auth_usecase.go)

Se implemento AuthUseCase junto con los contratos DTO (LoginRequest, RefreshTokenRequest, RegistrarUsuarioRequest, UsuarioResponse, TokenPairResponse y TokenClaims):

Seguridad de contraseñas: uso de bcrypt (bcrypt.GenerateFromPassword y bcrypt.CompareHashAndPassword) para almacenar y verificar hashes seguros sin guardar claves en texto plano.

Doble token JWT (HS256): al autenticarse en Login o renovar sesion en Refresh, se genera un Access Token con vigencia de 15 minutos para operar contra la API y un Refresh Token con vigencia de 7 dias para obtener un nuevo par de credenciales.

Inicializacion automatica de administrador: mediante EnsureAdminInicial, al arrancar el servidor en cmd/api/main.go se verifica la existencia del usuario administrador configurado en las variables de entorno (ADMIN_USER y ADMIN_PASS) y se crea automaticamente si aun no existe en PostgreSQL.

Propagacion limpia de claims: las funciones WithUserClaims y GetUserClaims residen en application/ para transportar la identidad del usuario en context.Context sin generar ciclos de importacion entre middlewares y handlers.

Middlewares de seguridad (interfaces/http/middleware/auth.go)

Se crearon dos middlewares componibles para proteger rutas especificas:

RequireAuth: lee la cabecera Authorization con esquema Bearer, valida la firma y expiracion del Access Token mediante AuthUseCase e inyecta los TokenClaims en el contexto de la peticion.

RequireRole: verifica los claims inyectados en el contexto y comprueba si el rol del usuario pertenece a la lista de roles permitidos para el endpoint.

Endpoints de autenticacion y matriz de permisos (auth_handler.go y router.go)

En interfaces/http/handlers/auth_handler.go se implementaron los manejadores para Login, Refresh, Perfil y RegistrarUsuario. En interfaces/http/router.go se reorganizaron las rutas en tres niveles de acceso:

Rutas publicas: GET /health, POST /api/v1/auth/login y POST /api/v1/auth/refresh.

Rutas autenticadas (roles admin y operador): GET /api/v1/auth/me, consulta de inventario (GET /api/v1/repuestos) y gestion operativa de ordenes de trabajo (GET /api/v1/ordenes, POST /api/v1/ordenes, GET /api/v1/ordenes/{id} y POST /api/v1/ordenes/{id}/cerrar).

Rutas exclusivas de administrador (rol admin): alta de usuarios (POST /api/v1/auth/usuarios), creacion y ajuste de stock de repuestos (POST /api/v1/repuestos y PATCH /api/v1/repuestos/{id}/stock), cancelacion de ordenes (POST /api/v1/ordenes/{id}/cancelar) y gestion de caja (POST /api/v1/caja/egresos y GET /api/v1/caja/resumen).

Verificacion del capitulo

Para compilar y comprobar las reglas de autenticacion y roles desde la terminal:

Compilar y ejecutar analisis estatico: make build && go vet ./...

Verificar rechazo sin token (401 Unauthorized): realizar una peticion GET a /api/v1/caja/resumen sin cabecera Authorization.

Obtener credenciales de administrador: enviar POST a /api/v1/auth/login con las credenciales configuradas en .env para recibir access_token y refresh_token.

Validar aislamiento por rol (403 Forbidden): crear un usuario con rol operador mediante POST /api/v1/auth/usuarios usando el token de administrador, iniciar sesion con ese operador y verificar que recibe 403 Forbidden al consultar /api/v1/caja/resumen.
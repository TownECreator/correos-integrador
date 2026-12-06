# App Go de correos internos

Estructura compatible con los diagramas y la matriz de POO:

```text
cmd/
  client/main.go     Programa de consola
  server/main.go     Servidor HTTP
internal/
  cliente/           MailClient, ConsoleUI, LocalMailbox
  modelos/           Message, LoginRequest, LogEntry
  servidor/          MailServer, HTTPHandlers, AccountManager,
                     SessionManager, AuthClient, Storage, ActivityLog
```

Dependencias: Go 1.22 o superior y `golang.org/x/term` para ocultar la
contraseña en la terminal.

```bash
go mod tidy
go run ./cmd/server  # antes debes configurar MAIL_ENCRYPTION_KEY (README principal)
go run ./cmd/client
go test ./...
```

Ejecuta el cliente desde la **Terminal de GoLand** para que la contraseña no
aparezca al escribirla. Primero verás un menú con **Iniciar sesión**, **Cómo
obtener una cuenta**, **Ayuda** y **Salir**. No se permite el autorregistro.
El primer administrador se crea desde FastAPI con el comando
`python create_user.py admin1 --admin`. En el menú del administrador, la opción 7 permite registrar
y consultar usuarios. Los empleados solo ven las opciones 1 a 6 después de
iniciar sesión. Todas las contraseñas nuevas requieren 12 a 128 caracteres.
Al registrar empleados, se comprueba primero que el nombre esté disponible
y se pueden repetir las contraseñas si no coinciden. Al enviar correos,
se verifica el destinatario antes de solicitar asunto y mensaje. Escribe
`cancelar` para volver al menú desde cualquiera de estos dos procesos.
El administrador también puede consultar el registro de actividad. Los
mensajes están cifrados mediante AES-256-GCM y la clave se aporta mediante
`MAIL_ENCRYPTION_KEY`. Conserva esta clave fuera del repositorio.

En su repositorio `correos-integrador`, coloca **esta carpeta `app-go`**
en la raíz junto a `docs` y `network`, respetando los documentos ya subidos.
Instrucciones completas en `../README.md`.

# Cliente web — Grupo 8

Esta versión conserva el servidor Go, FastAPI, almacenamiento, configuración y recuperación de pánicos. El cliente web se sirve desde el mismo puerto Go, sin GCC, MSYS2, Node.js ni dependencias nuevas. Los archivos HTML, CSS y JavaScript están incorporados al ejecutable mediante `go:embed`.

## Uso local (Windows)

Descomprime esta versión en una carpeta nueva. Abre PowerShell en la raíz y ejecuta:

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File .\configurar.ps1
powershell -NoProfile -ExecutionPolicy Bypass -File .\iniciar_servidor.ps1
```

Crea tu administrador durante la primera configuración. Abre en el navegador `http://127.0.0.1:8080/web/` (ajusta el puerto si lo cambiaste). El navegador es la única interfaz de usuario de esta copia.

Si ya estás usando la versión anterior, detén sus servicios antes de iniciar esta copia para evitar puertos ocupados. No se incluyen secretos, datos ni ejecutables. No reemplaces tu carpeta de trabajo anterior.

## Uso en dos equipos

Desde el equipo servidor ejecuta `powershell -NoProfile -ExecutionPolicy Bypass -File .\iniciar_servidor.ps1 -RedLocal`. En el segundo equipo abre `http://IP_DEL_SERVIDOR:8080/web/`, utilizando su IP real y puerto configurado. Se requiere conectividad entre equipos y una regla de firewall de entrada limitada a la red de laboratorio. Para uso con credenciales reales, configura HTTPS con un certificado confiable y apropiado para el nombre/IP del servidor (`MAIL_TLS_CERT`, `MAIL_TLS_KEY`); con HTTP utiliza exclusivamente cuentas ficticias en una red de laboratorio aislada. FastAPI sigue en localhost del servidor.

## Funcionalidades

Inicio y cierre de sesión; redactar; consultar recibidos y enviados; leer y eliminar con confirmación; registrar y listar empleados y consultar auditoría (solo administrador). El navegador usa los endpoints existentes de la API, no accede directamente al almacenamiento. El JWT permanece en memoria de la página, no en almacenamiento persistente ni cookies. Recargar o cerrar la pestaña descarta el token local; para revocarlo en el servidor utiliza Cerrar sesión. Si falla la comunicación al cerrar sesión, la página descarta la sesión local y muestra una advertencia. El servidor mantiene sus propios controles de autorización y caducidad. El contenido de los mensajes se representa como texto, no HTML.

## Cambios y validación

- `app-go/internal/webui/web.go`: entrega los recursos web y delega la API al manejador original.
- `app-go/internal/webui/assets/`: HTML, CSS y JavaScript del cliente.
- `app-go/cmd/server/main.go`: integra el manejador y anuncia la URL.
- `app-go/internal/webui/web_test.go`: comprueba archivos, cabeceras y delegación a la API.

Desde `app-go`, ejecuta `go build ./...` y `go test -count=1 -v ./...`. También puedes verificar solo servidor y web con `go test -count=1 -v ./internal/servidor ./internal/webui`. La interfaz web es una ampliación asistida por ChatGPT; falta validar su funcionamiento en Windows, navegador y dos equipos, actualizar UML/README académico y repetir las pruebas que correspondan. El navegador consume la API Go; esta copia no incluye un cliente Go independiente. Confirmar con el docente que esta arquitectura satisface RF-SW-01 y adaptar las pruebas y diagramas anteriores.

## Identidad visual Nexo 8

Rediseño de `index.html` y `app.css`: navegación horizontal, paleta violeta, fucsia y lavanda, acceso con identidad del Grupo 8 y adaptación a pantallas pequeñas. No modifica la API, el JavaScript ni la configuración. Para actualizar una instalación existente, basta reemplazar estos dos archivos y reiniciar el servidor Go. Se comprobaron la compilación del servidor y las pruebas automatizadas de servidor y web; falta verificar visualmente en navegador.

# App Go — Nexo 8

```text
cmd/server/main.go     Servidor HTTP
internal/webui/        Manejador web y recursos HTML, CSS y JavaScript embebidos
internal/modelos/      Estructuras de datos
internal/servidor/     API, sesiones, mensajería, persistencia, auditoría y recuperación
```

Go 1.22 o superior. Se utiliza la biblioteca estándar; no se necesitan módulos externos de Go. Para configurar y arrancar FastAPI y Go, sigue [el README principal](../README.md). El cliente se abre en el navegador en `http://localhost:8080/web/`.

Para comprobar el código desde esta carpeta:

```powershell
go build ./...
go test -count=1 -v ./...
```

La interfaz web consume la API mediante HTTP y JSON. El servidor mantiene sus controles de autorización y almacenamiento cifrado. Para uso remoto con datos reales, configura HTTPS. No se incluyen claves ni datos privados.

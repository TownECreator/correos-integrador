# Recuperación de pánicos — Nexo 8, Grupo 8

Se incorporó un mecanismo de recuperación de fallos inesperados mediante `defer` y `recover()` sin cambiar las rutas de la API, las pantallas web ni la lógica de mensajería.

## Implementación

- `app-go/internal/servidor/recovery.go`: `RecoverHTTP()` protege la atención de solicitudes en las goroutines administradas por `net/http`. Si ocurre un pánico antes de enviar una respuesta, devuelve HTTP 500 con un mensaje JSON genérico y registra el incidente sin imprimir el valor del pánico, credenciales, tokens o cuerpo de la solicitud. Si la respuesta ya comenzó, aborta esa solicitud: no intenta enviar un segundo estado HTTP.
- `app-go/internal/servidor/http.go`: aplica `RecoverHTTP()` al enrutador de la API; un pánico recuperado antes de iniciar la respuesta se registra como error HTTP 500 en la auditoría existente.
- `app-go/cmd/server/main.go`: aplica `RecoverHTTP()` al enrutador que integra la API y los archivos web. La goroutine de cierre controlado usa `RunSafely()`; ante un fallo de cierre intenta cerrar las conexiones.
- `app-go/internal/servidor/recovery_test.go`: pruebas automatizadas de recuperación, respuesta parcial, auditoría y goroutine.

`recover()` solo puede recuperar un pánico de su propia goroutine. No sustituye las comprobaciones de errores, no reanuda la tarea fallida ni garantiza revertir operaciones que ya se hayan ejecutado. No se añaden rutas públicas para provocar pánicos; los fallos se simulan exclusivamente en pruebas.

## Cómo verificar en PowerShell

Desde la raíz del proyecto:

```powershell
cd app-go
go test -count=1 -v ./internal/servidor -run 'TestRecover|TestRunSafely'
```

Resultados esperados: cuatro pruebas PASS y un resultado final `ok`. Los mensajes `[ERROR] Pánico recuperado` son intencionales durante estas pruebas. No se necesitan claves ni iniciar FastAPI para ejecutarlas (se usa un servicio de autenticación simulado).

Para regresión general:

```powershell
go test -count=1 -v ./...
go build ./...
```

Ejecutar las pruebas en la computadora de entrega y guardar una captura real. Son pruebas complementarias, no reemplazan los casos CP-01 a CP-28.

# Inicio rápido — Correos internos Grupo 8

## Instalación

Requisitos del servidor: Windows PowerShell 5.1 o superior, Go 1.22 o superior,
Python 3.10 o superior y acceso a Internet en la primera instalación de dependencias.
El cliente remoto solo requiere Go y PowerShell. Copia los cuatro archivos `.ps1`
y `.env.example` en la raíz del proyecto (junto a `app-go` y `auth-service`).
No reemplaces las carpetas del aplicativo. El `.gitignore` de la raíz debe incluir
`.env`, `.env.*`, `!.env.example`, `**/data/`, `**/.venv/` y `.idea/`.
No subas bases, tokens, claves o archivos de pruebas con datos privados.

## Servidor: primera ejecución

Si ya ejecutabas el servidor manualmente, detén Go y FastAPI con Ctrl+C.
Si tienes mensajes cifrados de Fase 4, ejecuta el siguiente comando **en la misma
terminal de Go en la que estaba configurada la clave AES**; el proceso hijo
hereda la variable. No cierres esa terminal antes de guardar la configuración.
Desde la raíz del proyecto:

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File .\configurar.ps1
```

El script prepara el entorno virtual si no existe, crea `.env` privado una sola vez
(reutiliza la clave AES de la terminal cuando está disponible), conserva la base
SQLite existente y pide crear un usuario admin si todavía no hay archivo de base de datos.
Si la clave JWT previa no está disponible, genera una distinta; los tokens viejos
ya no sirven al reiniciar FastAPI. No cambia las contraseñas de los usuarios.
Si el entorno virtual existe pero faltan dependencias, usa el mismo comando con
`-InstalarDependencias`. Guarda un respaldo de `.env` en un lugar privado y
protegido: contiene secretos en texto y no debe compartirse con clientes ni GitHub.
El script no sobrescribe `.env` existente ni el antiguo `data/messages.json`.

Si la base ya existe pero no tiene un administrador, desde `auth-service` ejecuta
` .\.venv\Scripts\python.exe create_user.py admin1 --admin ` (si el nombre ya existe,
elige otro). En el cliente, el administrador puede registrar empleados ficticios.

## Inicio habitual

Desde la raíz, en una terminal:

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File .\iniciar_servidor.ps1
```

El script abre FastAPI en otra ventana, comprueba `/health` y arranca Go en la
terminal actual. Mantén los procesos abiertos. Desde otra terminal en la raíz:

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File .\iniciar_cliente.ps1
```

Para detener el servidor, usa Ctrl+C; el script intenta cerrar también FastAPI.
Si la ventana de FastAPI sigue abierta, detenla manualmente con Ctrl+C.
`-ExecutionPolicy Bypass` se limita a ese proceso de PowerShell; no cambia la política
permanente del equipo. Revisa los scripts antes de ejecutarlos.

## Dos computadoras en la misma red privada de laboratorio

En el equipo servidor, inicia con:

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File .\iniciar_servidor.ps1 -RedLocal
```

Consulta su IPv4 de la red local con `ipconfig`. En el equipo cliente, cambia la IP
del ejemplo por la del servidor:

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File .\iniciar_cliente.ps1 -Servidor http://192.168.1.50:8080
```

El cliente remoto no necesita `.env` ni las claves del servidor, Python o FastAPI.
Permite TCP 8080 en el firewall del servidor solo para la red privada autorizada
si es necesario. No desactives el firewall. FastAPI sigue escuchando solo en
127.0.0.1. HTTP no cifra el tráfico: usa exclusivamente cuentas y mensajes ficticios
para esta prueba local. Para uso real, configura HTTPS y certificados confiables.

Estos scripts son auxiliares de inicio; no sustituyen las pruebas CP-01 a CP-28
ni el README final. No contienen credenciales ni modifican el código Go o Python.

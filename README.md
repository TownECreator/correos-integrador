# Sistema distribuido de gestión de correos internos — Grupo 8

Universidad Internacional del Ecuador (UIDE) · Proyecto Integrador · Fase 4 de POO

Integrantes: Odalis Anangonó, Paula Cevallos y Keyla Imba.

Esta copia del aplicativo se comparte para la integración y las pruebas del equipo. El repositorio oficial es [correos-integrador](https://github.com/TownECreator/correos-integrador). La documentación académica y los resultados definitivos de Fase 4 se incorporarán allí después de la validación.

## Descripción

El sistema permite iniciar y cerrar sesión, enviar mensajes internos, consultar las bandejas de entrada y enviados, leer mensajes y eliminarlos de la bandeja propia. Los administradores pueden registrar empleados, consultar usuarios y revisar el registro de actividad.

El cliente de consola Go se comunica mediante HTTP y JSON con el servidor Go. Este consulta a FastAPI para autenticar y validar sesiones. FastAPI almacena usuarios en SQLite con contraseñas protegidas mediante Argon2id; el servidor Go conserva los mensajes en JSON cifrado con AES-256-GCM y registra la actividad. Go no almacena contraseñas de usuarios.

## 1. Requisitos

- Windows con PowerShell 5.1 o superior.
- Go 1.22 o superior (versión comprobada en el equipo de desarrollo: 1.27.1).
- Python 3.10 o superior (versión comprobada: 3.12.2), para el equipo servidor.
- Internet para descargar las dependencias la primera vez.
- Una terminal interactiva, por ejemplo la pestaña Terminal de GoLand o PowerShell.

El equipo que solo ejecuta el cliente necesita Go y PowerShell, no Python ni las claves del servidor.

## 2. Configuración inicial (solo la primera vez)

Descomprime el ZIP en una carpeta propia. Abre PowerShell en la raíz del proyecto, donde se encuentran `configurar.ps1`, `app-go` y `auth-service`.

Si falta el archivo `go.sum` o Go informa que faltan dependencias, ejecuta desde esa raíz:

```powershell
cd app-go
go mod tidy
cd ..
```

Después ejecuta:

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File .\configurar.ps1
```

El script crea el entorno virtual de Python e instala sus dependencias si es necesario, genera las claves privadas cuando no existen y prepara `.env`. Si la base de usuarios todavía no existe, solicitará un nombre para el primer administrador y una contraseña con su confirmación.

- Nombre de usuario: de 1 a 32 caracteres (letras, números, puntos, guiones y guiones bajos). Se convierte a minúsculas.
- Contraseña: de 12 a 128 caracteres. No se muestra al escribirla.

No es obligatorio utilizar `admin1`. Cada instalación puede elegir su propio administrador. Conserva el archivo `.env` y sus claves para los siguientes arranques; no lo compartas ni lo subas a GitHub. Si ya existe una base de usuarios, el script la conserva.

## 3. Ejecutar el aplicativo

**Terminal 1: servidor**, desde la raíz del proyecto:

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File .\iniciar_servidor.ps1
```

Se abrirá una ventana adicional para FastAPI (puerto 8000); después de comprobar su estado, arrancará el servidor Go (puerto 8080) en la terminal actual. Mantén ambos servicios abiertos.

**Terminal 2: cliente**, desde la misma raíz:

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File .\iniciar_cliente.ps1
```

Selecciona `1. Iniciar sesión` y usa la cuenta de administrador que creaste. Después, en `7. Administrar usuarios`, registra empleados ficticios. Por ejemplo:

| Usuario de ejemplo | Rol | Creación |
| --- | --- | --- |
| `admin_prueba` | Administrador | Durante la configuración inicial |
| `usuario1` | Empleado | Desde el menú del administrador |
| `usuario2` | Empleado | Desde el menú del administrador |

Los nombres son ejemplos, no cuentas preinstaladas. Cada persona elige sus contraseñas privadas de prueba. No se incluyen usuarios ni mensajes de otras instalaciones.

Para finalizar, cierra sesión y sal del cliente. Detén el servidor con `Ctrl+C`. Si FastAPI continúa abierto, detenlo también con `Ctrl+C` en su ventana. No es necesario ejecutar `configurar.ps1` cada vez.

## 4. Ejecución en dos computadoras

Conecta ambos equipos a una red privada de laboratorio. En el equipo servidor, inicia:

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File .\iniciar_servidor.ps1 -RedLocal
```

Consulta la IPv4 real del servidor con `ipconfig`. En el equipo cliente, desde su copia del proyecto, ejecuta (sustituye la IP de ejemplo):

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File .\iniciar_cliente.ps1 -Servidor http://192.168.1.50:8080
```

El servidor debe permitir TCP 8080 desde la red privada autorizada; no desactives el firewall. FastAPI sigue escuchando en localhost. Usa exclusivamente usuarios y mensajes ficticios cuando pruebes por HTTP; para tráfico real, emplea HTTPS con certificados confiables. No copies `.env` del servidor al cliente.

## 5. Configuración

Los scripts cargan las variables de entorno desde `.env` privado. `.env.example` contiene los valores de referencia, sin secretos. Las direcciones del servidor y de FastAPI son configurables y no se requieren cambios en el código Go.

| Variable | Valor de referencia | Función |
| --- | --- | --- |
| `MAIL_SERVER_URL` | `http://127.0.0.1:8080` | URL que utiliza el cliente |
| `MAIL_ADDR` | `127.0.0.1:8080` | Dirección de escucha del servidor Go; `-RedLocal` habilita escucha en la LAN |
| `MAIL_AUTH_URL` | `http://127.0.0.1:8000` | URL de FastAPI |
| `MAIL_DATA_PATH` | `data/messages_fase4.json` | Archivo de mensajes, relativo a `app-go` |
| `MAIL_LOG_PATH` | `data/activity_fase4.jsonl` | Registro de actividad, relativo a `app-go` |
| `AUTH_DB_PATH` | `data/users.sqlite` | Base de usuarios, relativa a `auth-service` |
| `MAIL_ENCRYPTION_KEY` | Generada localmente | Clave AES de 64 caracteres hexadecimales |
| `JWT_SECRET` | Generada localmente | Clave para firmar tokens JWT |
| `MAIL_TLS_CERT`, `MAIL_TLS_KEY` | Vacíos | Certificado y clave TLS opcionales; se configuran juntos |

No se deben regenerar las claves en cada inicio. Sin la clave AES original no se podrán descifrar los mensajes guardados con ella. Guarda un respaldo privado de la configuración.

## 6. Organización del aplicativo

```text
app-go/
  cmd/client/           Punto de entrada del cliente
  cmd/server/           Punto de entrada del servidor
  internal/cliente/     Consola y comunicación HTTP
  internal/servidor/    Sesiones, operaciones, almacenamiento y auditoría
  internal/modelos/     Estructuras compartidas
  go.mod                Módulo y dependencias de Go
auth-service/
  app/                  Servicio FastAPI y base de datos
  tests/                Pruebas de autenticación
  create_user.py        Creación local de cuentas
  requirements.txt      Dependencias de ejecución
  requirements-test.txt Dependencias de prueba
herramientas/           Herramientas de validación
configurar.ps1          Configuración inicial
iniciar_servidor.ps1    Inicio de FastAPI y servidor Go
iniciar_cliente.ps1     Inicio del cliente
configuracion_comun.ps1 Funciones auxiliares
.env.example            Ejemplo de configuración
INICIO_RAPIDO.md        Guía complementaria
```

Las carpetas `data/` y `.venv/` y el archivo `.env` se generan localmente cuando corresponda; no se distribuyen con el código.

## 7. Pruebas

Desde la raíz, para verificar Go:

```powershell
cd app-go
go build ./...
go test -count=1 -v ./...
cd ..
```

Para comprobar FastAPI después de configurar el entorno:

```powershell
cd auth-service
.\.venv\Scripts\python.exe -m pip install -r requirements-test.txt
.\.venv\Scripts\python.exe -m unittest discover -s tests -v
cd ..
```

Las pruebas automatizadas complementan los casos CP-01 a CP-28 del plan de Fase 3; no los sustituyen. Cada integrante debe ejecutar los casos asignados y conservar sus resultados reales, sin incluir contraseñas, claves ni tokens en las capturas.

## 8. Seguridad y colaboración

No compartas `.env`, claves privadas, bases de datos, mensajes, registros privados, `.venv` ni archivos temporales del IDE. Conserva `.env.example`, `.gitignore`, código y pruebas. El ZIP es una copia de trabajo, no reemplaza el repositorio oficial ni su historial. Integra los cambios mediante commits propios y coordinados con el equipo.

## Créditos

Tecnologías y dependencias principales: Go y su biblioteca estándar, `golang.org/x/term`, `golang.org/x/sys`, Python, FastAPI, Uvicorn, SQLite, argon2-cffi y PyJWT; HTTPX para las pruebas de FastAPI. Se utilizó ChatGPT como apoyo en la implementación, revisión de código, pruebas y preparación de scripts e instrucciones. Las integrantes deben revisar y validar sus aportes y completar los créditos y contribuciones reales en el README oficial. El repositorio original utiliza licencia MIT.

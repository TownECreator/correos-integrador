# Sistema Distribuido de Gestión de Correos Internos (Nexo 8)
**Proyecto Integrador - Tercer Nivel**  
*Ingeniería en Sistemas de Información - Universidad Internacional del Ecuador (UIDE)*  
**Grupo 8**

## Descripción del Proyecto
Plataforma de correo interno para dos sedes (A y B) interconectadas, sin depender de SMTP externo. El servidor está desarrollado en **Go**, se integra con un servicio de autenticación en **FastAPI** y se usa desde un **cliente web** (navegador) sobre una red segmentada con VLANs y enrutamiento **OSPF**.

## Arquitectura y Tecnologías
- **Servidor y cliente web (Go):** el servidor HTTP atiende la API (HTTP con datos en formato JSON) y sirve la interfaz web Nexo 8 (HTML, CSS y JavaScript) en `/web/`. Los mensajes se guardan cifrados con AES-256-GCM. El cliente web sustituye al cliente de consola de las Fases 1 a 3.
- **Autenticación (FastAPI, Python):** emite y valida los tokens de sesión (JWT, máximo 30 minutos); las contraseñas se almacenan con Argon2id y solo en este servicio. La aplicación Go no almacena contraseñas.
- **Red:** OpenWrt (Raspberry Pi), OSPF, VLANs, EtherChannel, RSTP y VLSM.

## Configuración y Puertos (RNF-04)
- **Servidor Go:** Sede A, puerto `8080` (API y cliente web en `/web/`).
- **Servicio de autenticación (FastAPI):** Sede A, puerto `8000`, solo accesible desde el servidor Go (`127.0.0.1`).
- **Cliente web:** cualquier equipo de la Sede B con un navegador; abre `http://<IP del servidor>:8080/web/`.
- Las variables de entorno se describen en `.env.example` (el archivo `.env` real lo genera `configurar.ps1` y no se sube al repositorio).

## Requisitos y librerías
- **Sistema:** Windows PowerShell 5.1 o superior, Go 1.22 o superior y Python 3.10 o superior.
- **Go:** solo biblioteca estándar; no hay módulos externos.
- **Python (`auth-service/requirements.txt`):** `fastapi`, `uvicorn`, `httpx`, `argon2-cffi`, `PyJWT`. Para las pruebas: `auth-service/requirements-test.txt`.

## Cómo ejecutar
Desde la raíz del repositorio, en el equipo servidor:

1. **Configurar (una sola vez):**
   ```powershell
   powershell -NoProfile -ExecutionPolicy Bypass -File .\configurar.ps1
   ```
   Pide el nombre y la contraseña (12 a 128 caracteres) del administrador, crea el entorno virtual de Python, instala las dependencias y genera el `.env` con las claves.
2. **Iniciar el servidor (un solo equipo):**
   ```powershell
   powershell -NoProfile -ExecutionPolicy Bypass -File .\iniciar_servidor.ps1
   ```
   Abre `http://localhost:8080/web/` en Chrome, Edge o Firefox.
3. **Ejecución en dos equipos (Sede A y Sede B):** inicia el servidor con `-RedLocal` y permite el puerto 8080 en el firewall de Windows del equipo servidor:
   ```powershell
   powershell -NoProfile -ExecutionPolicy Bypass -File .\iniciar_servidor.ps1 -RedLocal
   ```
   Desde el equipo de la Sede B abre `http://<IP del servidor>:8080/web/`.
4. **Crear otro administrador:** `.\crear_administrador.ps1`. Los empleados se registran desde la sección *Usuarios* de la interfaz web.
5. **Pruebas automáticas de Go:** desde `app-go`, `go build ./...` y `go test -count=1 -v ./...`.

Más detalle en [INICIO_RAPIDO.md](./INICIO_RAPIDO.md).

## Estructura del Repositorio
- `/docs`: documentación (PDFs de las Fases 1 a 4) y archivos editables de los diagramas UML.
- `/app-go`: código del servidor y del cliente web en Go (`cmd/server`, `internal/servidor`, `internal/modelos`, `internal/webui`).
- `/auth-service`: servicio de autenticación FastAPI (registro por administrador, inicio de sesión y validación de tokens).
- `/herramientas`: scripts de apoyo para las pruebas.
- `/live diagram`: prototipo de red de la Fase 2 (Packet Tracer).
- Scripts de la raíz: `configurar.ps1`, `iniciar_servidor.ps1`, `crear_administrador.ps1`, `configuracion_comun.ps1`.

## Entregables por Fase

### Fase 2: Análisis y Requisitos
- **Documento:** [Ver fase 2](https://github.com/TownECreator/correos-integrador/blob/main/docs/Proyecto%20integrador%20fase%202.pdf)
- **Contenido:** actores, alcance, requisitos funcionales (`RF-SW-01` a `RF-INT-01`), requisitos no funcionales (`RNF-01` a `RNF-07`), diagrama de casos de uso y fichas.

### Fase 3: Diseño de la Solución
- **Documento:** [Ver fase 3](https://github.com/TownECreator/correos-integrador/blob/main/docs/_Fase3_POO_Grupo8.pdf)
- **Contenido:** arquitectura cliente-servidor, diagramas UML, paquetes, matriz de trazabilidad (`RNF-01` a `RNF-08`), plan de pruebas (`CP-01` a `CP-28`) y prototipo de consola.

### Fase 4: Implementación y pruebas
- **Documento:** [Ver fase 4](https://github.com/TownECreator/correos-integrador/blob/main/docs/Fase4_POO_Grupo8.pdf)
- **Contenido:** respuesta a las observaciones de las Fases 1 a 3, cambios respecto al diseño (cliente de consola sustituido por la interfaz web Nexo 8), organización de paquetes, diagrama de clases y de secuencia actualizados, ejecución en dos equipos (`CP-19`), resultados de las pruebas `CP-01` a `CP-28` y bitácora de un punto crítico (commit `e6171fa`).

## Integrantes del Equipo y Roles
- **Paula Doménica Cevallos Vacacela** – Especialista en Infraestructura, Redes y Seguridad 
- **Odalis Jamel Anangonó Sevillano** – Coordinación Técnica y Socio-Tecnológica
- **Keyla Antonella Imba Untuña** – Analista Estadístico y Desarrolladora Lead Go / POO 

## Vídeo explicativo acerca de roles
- [Ver video explicativo en YouTube](https://youtu.be/6H8S9G2ZL00?si=Lrfr2mipz3l5Dy1w)

## Licencia
Proyecto distribuido bajo la Licencia **MIT**. Ver [LICENSE](./LICENSE).

## Declaración de Integridad Académica y Uso de IA
Declaramos que el presente trabajo ha sido elaborado íntegramente por las tres integrantes del equipo, quienes asumieron la responsabilidad de su desarrollo y validación final. Se contó con la asistencia de herramientas de inteligencia artificial (Claude Sonnet 5.5 y Gemini) exclusivamente como apoyo para la revisión de coherencia interna, generación de borradores iniciales de matrices, pruebas y prototipos visuales. Todas las propuestas fueron sometidas a una estricta evaluación, corrección y validación por parte de las miembros del grupo antes de su inclusión, asumiendo la autoría y responsabilidad total sobre el contenido.

# Inicio rápido — Nexo 8 · Grupo 8

## 1. Preparar el equipo servidor (una sola vez)

Requisitos: Windows PowerShell 5.1 o superior, Go 1.22 o superior, Python 3.10 o superior y acceso a Internet para la primera instalación de dependencias Python. Descomprime el ZIP en una carpeta nueva y abre PowerShell en su raíz.

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File .\configurar.ps1
```

Elige un nombre de administrador y una contraseña de 12 a 128 caracteres. El script genera el archivo `.env` privado y conserva los usuarios y las claves si ya existen. No compartas ese archivo ni las carpetas de datos.

## 2. Iniciar el sistema

Detén los servicios de otras instalaciones si siguen utilizando los puertos 8000 y 8080. Desde la raíz:

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File .\iniciar_servidor.ps1
```

El script inicia FastAPI y el servidor Go. Mantén los servicios activos. Abre **http://localhost:8080/web/** en Chrome, Edge o Firefox (ajusta el puerto si lo configuraste). Ingresa con el administrador que creaste. En Usuarios puedes registrar empleados ficticios para las pruebas. Utiliza Recibidos, Enviados y Redactar para gestionar mensajes.

Al terminar, cierra sesión en la web y detén los servicios con Ctrl+C. No necesitas repetir la configuración inicial.


## 3. Crear otro administrador 

Desde la raíz del equipo servidor:

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File .\crear_administrador.ps1
```

Ingresa el nombre y la contraseña solicitados. No es necesario repetir la configuración ni reiniciar el servidor. Para empleados, utiliza Usuarios en la interfaz web.


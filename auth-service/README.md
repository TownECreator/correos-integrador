# Contrato del servicio FastAPI

Este ejemplo usa Argon2id para almacenar contraseñas, SQLite para usuarios
y JWT con algoritmo HS256 para la sesión. La primera cuenta administradora se
crea desde la terminal con `python create_user.py admin1 --admin`. Después,
ese administrador puede registrar empleados desde la sección Usuarios de Nexo 8,
sin dar permiso a los empleados para crear cuentas.
No existe endpoint público de registro. Las nuevas contraseñas deben tener
entre 12 y 128 caracteres. Las cuentas anteriores no se borran ni se cambian
automáticamente de contraseña durante la migración.

La base SQLite anterior se migra de forma automática para agregar la columna
`role` con valor predeterminado `employee`. Conserva `data/users.sqlite` si
actualizas desde una versión anterior; los usuarios existentes no se borran.

## Endpoints que espera Go

| Método y ruta | Entrada | Salida esperada |
| --- | --- | --- |
| `POST /auth/login` | JSON `{"username":"usuario1","password":"..."}` | HTTP 200 `{"access_token":"JWT","token_type":"bearer"}` o HTTP 401 |
| `POST /auth/logout` | Header `Authorization: Bearer JWT` | HTTP 200; el token queda revocado y no sirve para nuevas solicitudes |
| `GET /auth/validate` | Header `Authorization: Bearer JWT` | HTTP 200 `{"username":"usuario1","role":"employee"}` o HTTP 401 |
| `GET /users/{username}/exists` | Header `Authorization: Bearer JWT` | HTTP 200 `{"exists":true/false}` o HTTP 401 |
| `GET /admin/users` | Token de administrador | HTTP 200 `{"users":[{"username":"admin1","role":"admin"}]}`; 403 si no es administrador |
| `POST /admin/users` | Token de administrador y JSON `{"username":"nuevo","password":"..."}` | HTTP 201; 403 si no es administrador, 409 si el usuario ya existe |
| `GET /health` | No requiere autenticación | HTTP 200 `{"status":"ok"}` |

Las respuestas de usuarios inválidos **no diferencian** si falló el usuario
o la contraseña. Tras cinco intentos fallidos de la misma cuenta y origen,
el siguiente intento recibe HTTP **429** durante cinco minutos. El JWT tiene
un máximo de **30 minutos desde el inicio**, incluye rol y `jti` y se invalida
de forma centralizada con `POST /auth/logout`. Go también caduca la sesión
local por **30 minutos de inactividad**. Las tablas de intentos y tokens
revocados se agregan a SQLite sin borrar los usuarios anteriores.

Para iniciar el servicio y crear los usuarios, sigue el archivo
`../README.md`. La clave `JWT_SECRET` no se comparte por GitHub.

## Pruebas automatizadas opcionales

En `auth-service`, instala las dependencias de prueba y ejecútalas:

```bash
python -m pip install -r requirements-test.txt
python -m unittest discover -s tests -v
```

Se utiliza una base temporal, sin alterar las cuentas reales del grupo.

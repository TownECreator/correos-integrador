param([switch]$InstalarDependencias)
. "$PSScriptRoot\configuracion_comun.ps1"
$authDir = Join-Path $Raiz 'auth-service'
$goDir = Join-Path $Raiz 'app-go'
$python = Join-Path $authDir '.venv\Scripts\python.exe'
if (!(Test-Path (Join-Path $goDir 'go.mod')) -or !(Test-Path (Join-Path $authDir 'app\main.py'))) {
    throw 'Coloca los scripts en la raiz del proyecto, junto a app-go y auth-service.'
}
Get-Command go -ErrorAction Stop | Out-Null
& go version
if ($LASTEXITCODE -ne 0) { throw 'No se pudo ejecutar Go.' }

# Crear el entorno virtual solo si no existe.
if (!(Test-Path -LiteralPath $python)) {
    if (Get-Command py -ErrorAction SilentlyContinue) { & py -3 -m venv (Join-Path $authDir '.venv') }
    elseif (Get-Command python -ErrorAction SilentlyContinue) { & python -m venv (Join-Path $authDir '.venv') }
    else { throw 'Instala Python 3.10 o superior.' }
    if ($LASTEXITCODE -ne 0) { throw 'No se pudo crear el entorno virtual.' }
    $InstalarDependencias = $true
}
& $python -c "import sys; sys.exit(0 if sys.version_info >= (3,10) else 1)"
if ($LASTEXITCODE -ne 0) { throw 'Se requiere Python 3.10 o superior y un entorno virtual funcional.' }
if ($InstalarDependencias) {
    & $python -m pip install -r (Join-Path $authDir 'requirements.txt')
    if ($LASTEXITCODE -ne 0) { throw 'No se pudieron instalar las dependencias.' }
}
& $python -c "import fastapi, uvicorn, argon2, jwt"
if ($LASTEXITCODE -ne 0) { throw 'Faltan dependencias. Repite configurar.ps1 -InstalarDependencias.' }

# Evita crear un archivo con secretos que Git no ignore.
$ignore = Join-Path $Raiz '.gitignore'
if (!(Test-Path -LiteralPath $ignore)) { throw 'Primero crea .gitignore con la regla .env.' }
if (-not ((Get-Content -LiteralPath $ignore) -match '^\s*/?\.env\s*$')) {
    throw 'Agrega la regla .env a .gitignore antes de continuar.'
}
if ((Get-Command git -ErrorAction SilentlyContinue) -and (Test-Path (Join-Path $Raiz '.git'))) {
        $tracked = & git -C $Raiz ls-files -- .env
        if ($tracked) { throw '.env ya esta registrado en Git. Retiralo del indice y revisa los secretos antes de continuar.' }
        & git -C $Raiz check-ignore -q -- .env
        if ($LASTEXITCODE -ne 0) { throw 'Git no esta ignorando .env. Revisa las reglas de .gitignore.' }
}

if (Test-Path -LiteralPath $ArchivoEnv) {
    Write-Host 'Configuracion existente conservada. No se regeneraron claves.'
} else {
    $rutaMensajes = Join-Path $goDir 'data\messages_fase4.json'
    $aes = $env:MAIL_ENCRYPTION_KEY
    if ($aes -notmatch '^[0-9a-fA-F]{64}$') {
        if (Test-Path -LiteralPath $rutaMensajes) {
            throw 'Ya existen correos de Fase 4. Ejecuta configurar.ps1 desde la terminal que conserva MAIL_ENCRYPTION_KEY. No se generara una clave nueva.'
        }
        $aes = Nueva-Clave
    }
    $jwt = $env:JWT_SECRET
    if ([string]::IsNullOrWhiteSpace($jwt) -or $jwt.Length -lt 32 -or $jwt -match '[^\x21-\x7e]') {
        $jwt = Nueva-Clave
        Write-Host 'Nueva clave JWT creada. Los tokens anteriores dejaran de ser validos al reiniciar FastAPI.'
    }
    # Escribir sin mostrar claves y sin sobrescribir un archivo existente.
    $contenido = @(
        '# Configuracion privada local. No compartir ni subir a GitHub.'
        'MAIL_SERVER_URL=http://127.0.0.1:8080'
        'MAIL_ADDR=127.0.0.1:8080'
        'MAIL_AUTH_URL=http://127.0.0.1:8000'
        'MAIL_DATA_PATH=data/messages_fase4.json'
        'MAIL_LOG_PATH=data/activity_fase4.jsonl'
        'AUTH_DB_PATH=data/users.sqlite'
        "MAIL_ENCRYPTION_KEY=$aes"
        "JWT_SECRET=$jwt"
        'MAIL_TLS_CERT='
        'MAIL_TLS_KEY='
    )
    $contenido | Out-File -LiteralPath $ArchivoEnv -Encoding ascii -NoClobber
    Write-Host 'Archivo .env privado creado. Guarda un respaldo seguro de la clave AES.'
}

$cfg = Leer-Configuracion
if ($cfg['MAIL_ENCRYPTION_KEY'] -notmatch '^[0-9a-fA-F]{64}$' -or ([string]$cfg['JWT_SECRET']).Length -lt 32) {
    throw 'La configuracion existente tiene claves invalidas. No se sobrescribio.'
}
if (!$cfg['AUTH_DB_PATH']) { $cfg['AUTH_DB_PATH'] = 'data/users.sqlite' }


Establecer-Variables $cfg @('AUTH_DB_PATH')
Push-Location $authDir

try {
    if (!(Test-Path -LiteralPath $env:AUTH_DB_PATH)) {
        Write-Host 'Primera ejecucion: crea tu cuenta de administrador.'

        do {
            $adminName = (Read-Host 'Nombre del administrador').Trim().ToLower()

            if ($adminName -notmatch '^[a-z0-9_.-]{1,32}$') {
                Write-Host '[ERROR] Usa entre 1 y 32 caracteres: letras, numeros, puntos, guiones o guiones bajos.'
            }

        } while ($adminName -notmatch '^[a-z0-9_.-]{1,32}$')

        Write-Host 'Elige una contrasena de 12 a 128 caracteres.'

        & $python create_user.py $adminName --admin

        if ($LASTEXITCODE -ne 0) {
            throw 'No se creo el administrador. Puedes volver a ejecutar configurar.ps1.'
        }

    } else {
        Write-Host 'Base de usuarios existente conservada.'
    }

} finally {
    Pop-Location
}

Write-Host 'Configuracion lista. Usa iniciar_servidor.ps1 e iniciar_cliente.ps1.'

# Nexo 8 - Alta de administradores desde el equipo servidor.
. "$PSScriptRoot\configuracion_comun.ps1"

$authDir = Join-Path $Raiz 'auth-service'
$python = Join-Path $authDir '.venv\Scripts\python.exe'
$creator = Join-Path $authDir 'create_user.py'

if (!(Test-Path -LiteralPath $ArchivoEnv -PathType Leaf) -or
    !(Test-Path -LiteralPath $python -PathType Leaf)) {
    throw 'Primero ejecuta configurar.ps1.'
}
if (!(Test-Path -LiteralPath $creator -PathType Leaf)) {
    throw 'Coloca este script en la raiz de Nexo 8, junto a configurar.ps1.'
}
$cfg = Leer-Configuracion
if ([string]::IsNullOrWhiteSpace($cfg['AUTH_DB_PATH'])) {
    throw 'Falta AUTH_DB_PATH en .env. Revisa la configuracion del servidor.'
}

$previousDB = [Environment]::GetEnvironmentVariable('AUTH_DB_PATH', 'Process')
Push-Location $authDir
try {
    Establecer-Variables $cfg @('AUTH_DB_PATH')
    if (!(Test-Path -LiteralPath $env:AUTH_DB_PATH -PathType Leaf)) {
        throw 'No se encontro la base de usuarios configurada. No se creara otra base de datos.'
    }

    Write-Host '=== Nexo 8: crear administrador ==='
    do {
        $adminName = (Read-Host 'Nombre del nuevo administrador').Trim().ToLowerInvariant()
        if ($adminName -notmatch '^[a-z0-9_.-]{1,32}$') {
            Write-Host '[ERROR] Usa 1 a 32 caracteres: letras, numeros, puntos, guiones o guiones bajos.'
        }
    } while ($adminName -notmatch '^[a-z0-9_.-]{1,32}$')

    Write-Host 'Elige una contrasena de 12 a 128 caracteres.'
    & $python $creator $adminName --admin
    if ($LASTEXITCODE -ne 0) {
        throw 'No se pudo crear el administrador. Revisa el mensaje anterior y vuelve a ejecutar el script.'
    }
    Write-Host 'Listo. Ya puedes iniciar sesion con la nueva cuenta en Nexo 8.'
} finally {
    [Environment]::SetEnvironmentVariable('AUTH_DB_PATH', $previousDB, 'Process')
    Pop-Location
}

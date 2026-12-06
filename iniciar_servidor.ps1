param([switch]$RedLocal)
. "$PSScriptRoot\configuracion_comun.ps1"
if (!(Test-Path -LiteralPath $ArchivoEnv)) { throw 'Primero ejecuta configurar.ps1.' }
$cfg = Leer-Configuracion
foreach ($nombre in @('MAIL_ADDR','MAIL_AUTH_URL','MAIL_DATA_PATH','MAIL_LOG_PATH','AUTH_DB_PATH','JWT_SECRET','MAIL_ENCRYPTION_KEY')) {
    if (!$cfg[$nombre]) { throw "Falta $nombre en .env." }
}
if ($cfg['MAIL_ENCRYPTION_KEY'] -notmatch '^[0-9a-fA-F]{64}$' -or $cfg['JWT_SECRET'].Length -lt 32) { throw 'Claves invalidas en .env.' }
$authDir = Join-Path $Raiz 'auth-service'
$goDir = Join-Path $Raiz 'app-go'
$python = Join-Path $authDir '.venv\Scripts\python.exe'
if (!(Test-Path -LiteralPath $python)) { throw 'Primero ejecuta configurar.ps1.' }
Get-Command go -ErrorAction Stop | Out-Null
$authURI = [uri]$cfg['MAIL_AUTH_URL']
if ($authURI.Scheme -ne 'http' -or $authURI.Host -ne '127.0.0.1' -or $authURI.AbsolutePath -ne '/' -or $authURI.Query -or $authURI.Fragment) {
    throw 'Este script inicia FastAPI localmente. Usa MAIL_AUTH_URL=http://127.0.0.1:8000 (puerto configurable).'
}
if ($cfg['MAIL_ADDR'] -notmatch '^(127\.0\.0\.1|0\.0\.0\.0|):([0-9]{1,5})$') { throw 'MAIL_ADDR debe tener formato 127.0.0.1:8080 o 0.0.0.0:8080.' }
$goPort = [int]$Matches[2]
if ($goPort -lt 1 -or $goPort -gt 65535 -or $goPort -eq $authURI.Port) { throw 'Los puertos deben ser validos y distintos.' }
# Por defecto solo se acepta trafico local; -RedLocal permite clientes de la LAN.
if ($RedLocal) { $cfg['MAIL_ADDR'] = "0.0.0.0:$goPort" }
else { $cfg['MAIL_ADDR'] = "127.0.0.1:$goPort" }
if (($cfg['MAIL_TLS_CERT'] -and !$cfg['MAIL_TLS_KEY']) -or ($cfg['MAIL_TLS_KEY'] -and !$cfg['MAIL_TLS_CERT'])) { throw 'Configura ambos MAIL_TLS_CERT y MAIL_TLS_KEY o ninguno.' }
Comprobar-PuertoLibre $authURI.Port
Comprobar-PuertoLibre $goPort
Establecer-Variables $cfg @('JWT_SECRET','AUTH_DB_PATH')
$auth = $null
try {
    $auth = Start-Process -FilePath $python -ArgumentList @('-m','uvicorn','app.main:app','--host','127.0.0.1','--port',([string]$authURI.Port)) -WorkingDirectory $authDir -PassThru
    $listo = $false
    for ($i=0; $i -lt 25; $i++) {
        if ($auth.HasExited) { throw 'FastAPI se detuvo. Revisa su ventana.' }
        try {
            $respuesta = Invoke-RestMethod -Uri ($cfg['MAIL_AUTH_URL'].TrimEnd('/') + '/health') -TimeoutSec 2 -UseBasicParsing
            if ($respuesta.status -eq 'ok') { $listo = $true; break }
        } catch { Start-Sleep -Milliseconds 500 }
    }
    if (!$listo) { throw 'FastAPI no respondio a /health.' }
    Write-Host 'FastAPI listo. Iniciando servidor Go...'
    if ($RedLocal -and !$cfg['MAIL_TLS_CERT']) { Write-Warning 'HTTP sin cifrado de transporte: usa solo una red privada de laboratorio y cuentas ficticias.' }
    Establecer-Variables $cfg @('MAIL_ADDR','MAIL_AUTH_URL','MAIL_DATA_PATH','MAIL_LOG_PATH','MAIL_ENCRYPTION_KEY','MAIL_TLS_CERT','MAIL_TLS_KEY')
    Push-Location $goDir
    try {
        & go run ./cmd/server
        if ($LASTEXITCODE -ne 0) { throw 'El servidor Go termino con error. Revisa el mensaje anterior.' }
    } finally { Pop-Location }
} finally {
    if ($null -ne $auth -and !$auth.HasExited) { Stop-Process -Id $auth.Id -ErrorAction SilentlyContinue }
}

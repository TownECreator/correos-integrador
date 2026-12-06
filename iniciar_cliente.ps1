param([string]$Servidor)
. "$PSScriptRoot\configuracion_comun.ps1"
if ([string]::IsNullOrWhiteSpace($Servidor)) {
    $cfg = Leer-Configuracion
    $Servidor = $cfg['MAIL_SERVER_URL']
}
if ([string]::IsNullOrWhiteSpace($Servidor)) { $Servidor = Read-Host 'URL del servidor (ejemplo http://127.0.0.1:8080)' }
$uri = $null
if (![uri]::TryCreate($Servidor, [UriKind]::Absolute, [ref]$uri) -or $uri.Scheme -notin @('http','https') -or !$uri.Host -or $uri.UserInfo -or $uri.Query -or $uri.Fragment -or $uri.AbsolutePath -ne '/') {
    throw 'Direccion invalida. Usa la URL HTTP o HTTPS del servidor, sin rutas ni credenciales.'
}
$env:MAIL_SERVER_URL = $Servidor.TrimEnd('/')
Write-Host "Cliente Go conectado a la direccion configurada: $env:MAIL_SERVER_URL"
Push-Location (Join-Path $Raiz 'app-go')
try { & go run ./cmd/client } finally { Pop-Location }

# Funciones compartidas por los scripts de inicio (Windows PowerShell 5.1+).
$ErrorActionPreference = 'Stop'
$Raiz = $PSScriptRoot
$ArchivoEnv = Join-Path $Raiz '.env'

function Leer-Configuracion {
    param([string]$Ruta = $ArchivoEnv)
    $cfg = @{}
    if (Test-Path -LiteralPath $Ruta) {
        foreach ($linea in Get-Content -LiteralPath $Ruta) {
            if ($linea -match '^\s*(#|$)') { continue }
            if ($linea -notmatch '^\s*([A-Za-z_][A-Za-z0-9_]*)\s*=(.*)$') {
                throw 'Linea invalida en .env. Usa NOMBRE=valor sin comillas.'
            }
            $nombre = $Matches[1]
            if ($cfg.ContainsKey($nombre)) { throw "Variable duplicada: $nombre" }
            $cfg[$nombre] = $Matches[2].Trim()
        }
    }
    return $cfg
}

function Nueva-Clave {
    $bytes = New-Object byte[] 32
    $rng = [System.Security.Cryptography.RandomNumberGenerator]::Create()
    try { $rng.GetBytes($bytes) } finally { $rng.Dispose() }
    return ([BitConverter]::ToString($bytes)).Replace('-', '').ToLowerInvariant()
}

function Establecer-Variables {
    param([hashtable]$Config, [string[]]$Nombres)
    foreach ($nombre in $Nombres) {
        if ($Config.ContainsKey($nombre)) {
            Set-Item -Path "Env:$nombre" -Value $Config[$nombre]
        } else {
            Remove-Item -Path "Env:$nombre" -ErrorAction SilentlyContinue
        }
    }
}

function Comprobar-PuertoLibre {
    param([int]$Puerto)
    $tcp = New-Object System.Net.Sockets.TcpClient
    try {
        try { $tcp.Connect('127.0.0.1', $Puerto) } catch { return }
        throw "El puerto $Puerto ya esta ocupado. Cierra el servicio anterior antes de iniciar."
    } finally { $tcp.Dispose() }
}

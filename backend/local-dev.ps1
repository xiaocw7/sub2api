# Starts the local crypto-deposit test stack: portable Postgres and the
# xiaociwei server with its built-in wallet. Idempotent: safe to re-run.
$ErrorActionPreference = 'Stop'
$root = $PSScriptRoot
# Override these paths when using an existing portable development installation.
$dl = if ($env:XIAOCIWEI_DEV_STATE_DIR) { $env:XIAOCIWEI_DEV_STATE_DIR } else {
    Join-Path ([Environment]::GetFolderPath('LocalApplicationData')) 'xiaociwei-dev'
}
$pgbin = if ($env:XIAOCIWEI_DEV_POSTGRES_BIN) { $env:XIAOCIWEI_DEV_POSTGRES_BIN } else {
    Join-Path $dl 'pgsql-portable\bin'
}

# 1. Postgres
$pgUp = (Test-NetConnection 127.0.0.1 -Port 5433 -InformationLevel Quiet -WarningAction SilentlyContinue)
if (-not $pgUp) {
    & "$pgbin\pg_ctl.exe" -D "$dl\pgdata-xiaociwei" -o '-p 5433' -l "$dl\pgdata-xiaociwei\server.log" start | Out-Null
    Start-Sleep -Seconds 3
    Write-Host 'postgres started'
} else {
    Write-Host 'postgres already running'
}

# 2. xiaociwei (the built-in wallet loads from the persistent installation key;
# wallet administration requires a fresh backend-verified 2FA code).
if (-not (Get-Process -Name xiaociwei-local -ErrorAction SilentlyContinue)) {
    $env:DATA_DIR = $root
    Start-Process -FilePath "$root\bin\xiaociwei-local.exe" -WorkingDirectory $root `
        -RedirectStandardOutput "$dl\xiaociwei-run.out.log" `
        -RedirectStandardError "$dl\xiaociwei-run.err.log" -WindowStyle Hidden
    Start-Sleep -Seconds 10
    Write-Host 'xiaociwei started'
} else {
    Write-Host 'xiaociwei already running'
}

Write-Host ''
Write-Host 'Website:  http://127.0.0.1:8090'
Write-Host 'Admin:    use the credentials configured for this local installation'

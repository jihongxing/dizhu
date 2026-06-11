param(
  [Parameter(Mandatory = $true)][string]$BackupFile,
  [string]$PostgresDsn = $env:POSTGRES_DSN
)

$ErrorActionPreference = "Stop"

if (-not $PostgresDsn) {
  Write-Error "POSTGRES_DSN is required"
  exit 1
}

if (-not (Test-Path -LiteralPath $BackupFile)) {
  Write-Error "Backup file not found: $BackupFile"
  exit 1
}

if (-not (Get-Command pg_restore -ErrorAction SilentlyContinue)) {
  Write-Error "pg_restore is required on PATH"
  exit 1
}

Write-Host "Restoring $BackupFile into configured database"
pg_restore --clean --if-exists --no-owner --no-privileges --dbname="$PostgresDsn" "$BackupFile"
if ($LASTEXITCODE -ne 0) {
  exit $LASTEXITCODE
}

Write-Host "Restore completed"

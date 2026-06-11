param(
  [string]$OutputDir = ".\backups",
  [string]$PostgresDsn = $env:POSTGRES_DSN
)

$ErrorActionPreference = "Stop"

if (-not $PostgresDsn) {
  Write-Error "POSTGRES_DSN is required"
  exit 1
}

if (-not (Get-Command pg_dump -ErrorAction SilentlyContinue)) {
  Write-Error "pg_dump is required on PATH"
  exit 1
}

New-Item -ItemType Directory -Force -Path $OutputDir | Out-Null

$timestamp = Get-Date -Format "yyyyMMdd-HHmmss"
$target = Join-Path $OutputDir "dianzhu-$timestamp.dump"

pg_dump --format=custom --no-owner --no-privileges --file="$target" "$PostgresDsn"
if ($LASTEXITCODE -ne 0) {
  exit $LASTEXITCODE
}

Write-Host "Backup written to $target"

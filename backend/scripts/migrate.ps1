if (-not $env:POSTGRES_DSN) {
  Write-Error "POSTGRES_DSN is required"
  exit 1
}

go run ./cmd/migrate up

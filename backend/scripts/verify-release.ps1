param(
  [string]$ApiBaseUrl = "http://127.0.0.1:8080",
  [string]$UserToken = $env:APP_RELEASE_USER_TOKEN,
  [string]$AdminToken = $env:APP_RELEASE_ADMIN_TOKEN,
  [switch]$SkipFrontend
)

$ErrorActionPreference = "Stop"

function Invoke-Step {
  param(
    [string]$Name,
    [scriptblock]$Command
  )

  Write-Host "==> $Name"
  & $Command
  if ($LASTEXITCODE -ne 0) {
    exit $LASTEXITCODE
  }
}

Invoke-Step "go fmt" { go fmt ./... }
Invoke-Step "go vet" { go vet ./... }
Invoke-Step "go test" { go test ./... }
New-Item -ItemType Directory -Force -Path ".\build" | Out-Null
Invoke-Step "go build api" { go build -o ./build/dianzhu-api.exe ./cmd/api }

if (-not $SkipFrontend) {
  Push-Location ..\frontend
  try {
    Invoke-Step "frontend build" { npm run build }
  } finally {
    Pop-Location
  }
}

if ($env:POSTGRES_DSN) {
  Invoke-Step "database migrations" { go run ./cmd/migrate up }
} else {
  Write-Warning "POSTGRES_DSN is empty; migration check skipped. This is not acceptable for staging or production."
}

if ($UserToken -and $AdminToken) {
  & .\scripts\smoke-production-boundaries.ps1 -ApiBaseUrl $ApiBaseUrl -UserToken $UserToken -AdminToken $AdminToken
} else {
  Write-Warning "APP_RELEASE_USER_TOKEN or APP_RELEASE_ADMIN_TOKEN is empty; production boundary smoke skipped."
}

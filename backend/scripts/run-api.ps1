$env:APP_ENV = "local"
if (-not $env:APP_PORT) {
  $env:APP_PORT = "8082"
}

go run ./cmd/api

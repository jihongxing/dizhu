param(
  [string]$ApiBaseUrl = "http://127.0.0.1:8080",
  [Parameter(Mandatory = $true)][string]$UserToken,
  [Parameter(Mandatory = $true)][string]$AdminToken
)

$ErrorActionPreference = "Stop"
$base = $ApiBaseUrl.TrimEnd("/")

function Assert-Status {
  param(
    [string]$Path,
    [int]$ExpectedStatus,
    [hashtable]$Headers = @{}
  )

  try {
    $response = Invoke-WebRequest "$base$Path" -Headers $Headers
    $status = [int]$response.StatusCode
  } catch {
    $status = [int]$_.Exception.Response.StatusCode
  }

  if ($status -ne $ExpectedStatus) {
    throw "Expected $Path to return $ExpectedStatus, got $status"
  }
}

function Assert-Ok {
  param(
    [string]$Path,
    [hashtable]$Headers = @{}
  )

  $response = Invoke-WebRequest "$base$Path" -Headers $Headers
  if ([int]$response.StatusCode -lt 200 -or [int]$response.StatusCode -ge 300) {
    throw "Expected $Path to return 2xx, got $($response.StatusCode)"
  }
}

Assert-Ok "/healthz"
Assert-Ok "/readyz"
Assert-Status "/api/v1/profile/me" 401
Assert-Ok "/api/v1/profile/me" @{ Authorization = "Bearer $UserToken" }
Assert-Status "/api/v1/ops-admin/overview" 403
Assert-Ok "/api/v1/ops-admin/overview" @{ Authorization = "Bearer $AdminToken" }
Assert-Status "/api/v1/system/info" 404

Write-Host "Production boundary smoke passed for $base"

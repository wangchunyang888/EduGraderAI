param(
    [switch]$Run
)

$ErrorActionPreference = "Stop"
Set-Location $PSScriptRoot

if (-not (Get-Command go -ErrorAction SilentlyContinue)) {
    Write-Host "go not found. Install Go 1.22+ from https://go.dev/dl/" -ForegroundColor Red
    exit 1
}

if (-not $env:GOPROXY) {
    $env:GOPROXY = "https://goproxy.cn,direct"
    Write-Host "GOPROXY=$env:GOPROXY"
}

Write-Host "go mod tidy ..."
& go mod tidy
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

Write-Host "go build ./cmd/server/ ..."
& go build -o edugrader-server.exe ./cmd/server/
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

Write-Host "OK -> edugrader-server.exe" -ForegroundColor Green

if ($Run) {
    if (-not $env:MYSQL_DSN) {
        Write-Host "MYSQL_DSN not set; server uses default DSN in main.go"
    }
    & .\edugrader-server.exe
}
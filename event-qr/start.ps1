$root = Split-Path -Parent $MyInvocation.MyCommand.Path

Write-Host "Starting Event QR Platform..." -ForegroundColor Cyan

# Инфраструктура
Write-Host "[1/4] Starting PostgreSQL + Redis..." -ForegroundColor Yellow
Set-Location $root
docker compose up postgres redis -d
Start-Sleep -Seconds 3

# ticket-svc
Write-Host "[2/4] Starting ticket-svc..." -ForegroundColor Yellow
$env:DATABASE_URL = "postgres://eventqr:secret@localhost:5432/eventqr?sslmode=disable"
$env:QR_SECRET    = "qrsecret123"
$env:PORT         = "8081"
Start-Process powershell -ArgumentList "-NoExit", "-Command", "cd '$root\ticket-svc'; `$env:DATABASE_URL='postgres://eventqr:secret@localhost:5432/eventqr?sslmode=disable'; `$env:QR_SECRET='qrsecret123'; `$env:PORT='8081'; .\server.exe"

# api-gateway
Write-Host "[3/4] Starting api-gateway..." -ForegroundColor Yellow
Start-Process powershell -ArgumentList "-NoExit", "-Command", "cd '$root\api-gateway'; `$env:PORT='8080'; `$env:JWT_SECRET='devsecret123'; `$env:TICKET_SVC_URL='http://localhost:8081'; .\gateway.exe"

# Django admin
Write-Host "[4/4] Starting Django admin..." -ForegroundColor Yellow
Start-Process powershell -ArgumentList "-NoExit", "-Command", "cd '$root\event-admin'; `$env:QR_SECRET='qrsecret123'; python manage.py runserver 8000"

Write-Host ""
Write-Host "All services started!" -ForegroundColor Green
Write-Host "Admin:   http://localhost:8000/admin" -ForegroundColor Cyan
Write-Host "Scanner: http://localhost:3000" -ForegroundColor Cyan
Write-Host "API:     http://localhost:8080" -ForegroundColor Cyan

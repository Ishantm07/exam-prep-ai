$ErrorActionPreference = "Stop"

Write-Host "Starting ExamPrep AI System..." -ForegroundColor Green

# 1. Start Database
Write-Host "`nStarting Database (PostgreSQL)..." -ForegroundColor Cyan
Set-Location "backend"

# Try 'docker compose' (v2) first, then 'docker-compose' (v1)
if (Get-Command "docker" -ErrorAction SilentlyContinue) {
    try {
        Write-Host "Attempting to start with 'docker compose'..." -ForegroundColor Gray
        docker compose -f docker-compose.prod.yml up -d
    }
    catch {
        try {
            Write-Host "v2 failed, trying 'docker-compose'..." -ForegroundColor Gray
            docker-compose -f docker-compose.prod.yml up -d
        }
        catch {
            Write-Host "Failed to start Docker. Please ensure Docker Desktop is running." -ForegroundColor Red
            Write-Host "Error: $_" -ForegroundColor Red
            exit 1
        }
    }
}
else {
    Write-Host "Docker is not installed or not in PATH. Please install Docker Desktop." -ForegroundColor Red
    exit 1
}

# Wait for DB to be potentially ready
Write-Host "Waiting 5 seconds for Database initialization..." -ForegroundColor Yellow
Start-Sleep -Seconds 5

# 2. Run Seeder
Write-Host "`nSeeding Database..." -ForegroundColor Cyan
try {
    go run cmd/seeder/main.go
}
catch {
    Write-Host "Seeding encountered an error (DB might already be populated or unavailable)." -ForegroundColor Yellow
}

# 3. Start Backend
Write-Host "`nStarting Backend API..." -ForegroundColor Cyan
$backendProcess = Start-Process -FilePath "go" -ArgumentList "run", "cmd/server/main.go" -WorkingDirectory "." -PassThru -NoNewWindow
Write-Host "Backend running (PID: $($backendProcess.Id))" -ForegroundColor Green

# 4. Start Frontend
Set-Location ".."
Write-Host "`nStarting Frontend..." -ForegroundColor Cyan
Write-Host "The application will be available at http://127.0.0.1:5500" -ForegroundColor Green

# Check for Python (preferred fallback since Node is missing)
if (Get-Command "python" -ErrorAction SilentlyContinue) {
    Write-Host "Using Python to serve frontend..." -ForegroundColor Green
    python -m http.server 5500
}
elseif (Get-Command "npx" -ErrorAction SilentlyContinue) {
    npx -y http-server -p 5500 . -c-1
}
else {
    Write-Host "No web server found (Python/Node). Please open index.html manually." -ForegroundColor Yellow
    Pause
}

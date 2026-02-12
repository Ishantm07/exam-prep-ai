# Database Reset Script for PowerShell
# This script resets the PostgreSQL database and runs migrations

Write-Host "================================================" -ForegroundColor Cyan
Write-Host "ExamPrep AI - Database Reset Script" -ForegroundColor Cyan
Write-Host "================================================" -ForegroundColor Cyan
Write-Host ""

# Set database connection details
$env:PGPASSWORD = "postgres"
$DB_USER = "postgres"
$DB_NAME = "examprep_ai"
$DB_HOST = "localhost"
$DB_PORT = "5432"

try {
    Write-Host "[1/3] Resetting database tables..." -ForegroundColor Yellow
    
    # Check if PostgreSQL is in PATH
    $psqlPath = Get-Command psql -ErrorAction SilentlyContinue
    if (-not $psqlPath) {
        Write-Host "Error: psql not found in PATH. Using direct SQL via Go..." -ForegroundColor Red
        Write-Host "Running migration through Go seeder..." -ForegroundColor Yellow
        
        # Just run the seeder which will handle cleanup
        go run cmd/seeder/main.go
        if ($LASTEXITCODE -ne 0) {
            throw "Seeding failed!"
        }
    }
    else {
        # Run SQL reset script
        & psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -f migrations/reset_db.sql
        if ($LASTEXITCODE -ne 0) {
            throw "Database reset failed!"
        }

        Write-Host "[2/3] Running migrations and seeding..." -ForegroundColor Yellow
        go run cmd/seeder/main.go
        if ($LASTEXITCODE -ne 0) {
            throw "Seeding failed!"
        }
    }

    Write-Host ""
    Write-Host "================================================" -ForegroundColor Green
    Write-Host "Database reset and seeding completed successfully!" -ForegroundColor Green
    Write-Host "================================================" -ForegroundColor Green
    Write-Host "Demo User: demo@examprep.ai / demo123" -ForegroundColor Cyan
    Write-Host ""
    
}
catch {
    Write-Host ""
    Write-Host "================================================" -ForegroundColor Red
    Write-Host "Error: $($_.Exception.Message)" -ForegroundColor Red
    Write-Host "================================================" -ForegroundColor Red
    Write-Host ""
    exit 1
}

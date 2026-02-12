@echo off
REM Database Reset Script for Windows
REM This script resets the PostgreSQL database and runs migrations

echo ================================================
echo ExamPrep AI - Database Reset Script
echo ================================================
echo.

REM Set database connection details
set PGPASSWORD=postgres
set DB_USER=postgres
set DB_NAME=examprep_ai
set DB_HOST=localhost  
set DB_PORT=5432

echo [1/3] Resetting database tables...
psql -h %DB_HOST% -p %DB_PORT% -U %DB_USER% -d %DB_NAME% -f migrations\reset_db.sql
if %ERRORLEVEL% NEQ 0 (
    echo Error: Database reset failed!
    pause
    exit /b 1
)

echo [2/3] Running migrations...
go run cmd/seeder/main.go
if %ERRORLEVEL% NEQ 0 (
    echo Error: Seeding failed!
    pause
    exit /b 1
)

echo.
echo ================================================
echo Database reset and seeding completed successfully!
echo ================================================
echo Demo User: demo@examprep.ai / demo123
echo.
pause

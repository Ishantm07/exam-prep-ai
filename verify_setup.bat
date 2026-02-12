@echo off
echo Starting Backend Server...
start "ExamPrep Backend" cmd /c "cd backend && go run cmd/server/main.go"

echo Waiting for server to start...
timeout /t 5 /nobreak

echo Running Verification Script...
cd backend
go run verify_api.go

pause

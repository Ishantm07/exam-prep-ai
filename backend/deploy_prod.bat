@echo off
echo Building ExamPrep AI Backend for Production...

docker-compose -f docker-compose.prod.yml up -d --build

if %errorlevel% neq 0 (
    echo Build failed!
    exit /b %errorlevel%
)

echo.
echo Deployment successful! 🚀
echo API available at http://localhost:8080
pause

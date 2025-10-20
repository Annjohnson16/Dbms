@echo off
echo Setting up Bus Management System...

echo.
echo 1. Setting up Backend...
cd backend
go mod tidy
go build -o bus-api.exe .

echo.
echo 2. Setting up Frontend...
cd ..\frontend
npm install

echo.
echo Setup completed!
echo.
echo To run the application:
echo 1. Make sure PostgreSQL is running
echo 2. Update backend/config.env with your database credentials
echo 3. Run backend: cd backend && go run main.go
echo 4. Run frontend: cd frontend && npm start
echo.
echo Default admin account:
echo Email: admin@busbook.com
echo Password: admin123
echo.
pause






# Bus Management System - Backend

A Go-based REST API for managing bus bookings, routes, and schedules with JWT authentication.

## Features

- JWT Authentication & Authorization
- User Registration & Login
- Bus Route Management
- Schedule Management
- Booking System
- Admin Panel APIs
- PostgreSQL Database Integration

## Prerequisites

- Go 1.21 or higher
- PostgreSQL 12 or higher
- Git

## Setup Instructions

### 1. Database Setup

1. **Start PostgreSQL service**
   ```bash
   # On Windows (if using PostgreSQL installer)
   # Start PostgreSQL service from Services.msc
   
   # On Linux/Mac
   sudo systemctl start postgresql
   ```

2. **Create database and user**
   ```bash
   # Connect to PostgreSQL as superuser
   psql -U postgres
   
   # Run the setup script
   \i scripts/setup_db.sql
   ```

3. **Or manually create database**
   ```sql
   CREATE DATABASE bus_management;
   CREATE USER bususer WITH PASSWORD 'your_password';
   GRANT ALL PRIVILEGES ON DATABASE bus_management TO bususer;
   ```

### 2. Environment Configuration

1. **Update config.env file**
   ```env
   DB_HOST=localhost
   DB_PORT=5432
   DB_USER=postgres
   DB_PASSWORD=your_actual_password
   DB_NAME=bus_management
   JWT_SECRET=your_very_long_and_secure_jwt_secret_key_here
   PORT=8080
   ```

2. **Or set environment variables**
   ```bash
   export DB_HOST=localhost
   export DB_PORT=5432
   export DB_USER=postgres
   export DB_PASSWORD=your_password
   export DB_NAME=bus_management
   export JWT_SECRET=your_jwt_secret
   export PORT=8080
   ```

### 3. Install Dependencies

```bash
cd backend
go mod tidy
```

### 4. Run the Application

```bash
# Development mode
go run main.go

# Or build and run
go build -o bus-api
./bus-api
```

The API will be available at `http://localhost:8080`

## API Endpoints

### Authentication
- `POST /api/v1/auth/register` - User registration
- `POST /api/v1/auth/login` - User login

### Public Routes
- `POST /api/v1/buses/search` - Search buses
- `GET /api/v1/routes` - Get all routes
- `GET /api/v1/routes/:id/stops` - Get bus stops for a route
- `GET /api/v1/schedules/:id` - Get schedule details

### Protected Routes (Requires JWT Token)
- `GET /api/v1/profile` - Get user profile
- `POST /api/v1/bookings` - Create booking
- `GET /api/v1/bookings` - Get user bookings
- `GET /api/v1/bookings/:id` - Get specific booking
- `PUT /api/v1/bookings/:id/cancel` - Cancel booking

### Admin Routes (Requires Admin Role)
- `GET /api/v1/admin/buses` - Get all buses
- `POST /api/v1/admin/buses` - Create bus
- `PUT /api/v1/admin/buses/:id` - Update bus
- `DELETE /api/v1/admin/buses/:id` - Delete bus
- `GET /api/v1/admin/bookings` - Get all bookings
- `PUT /api/v1/admin/bookings/:id/status` - Update booking status

## Sample API Usage

### Register User
```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "name": "John Doe",
    "email": "john@example.com",
    "phone": "+1234567890",
    "password": "password123"
  }'
```

### Login
```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "john@example.com",
    "password": "password123"
  }'
```

### Search Buses
```bash
curl -X POST http://localhost:8080/api/v1/buses/search \
  -H "Content-Type: application/json" \
  -d '{
    "from": "New York",
    "to": "Boston",
    "date": "2024-01-20"
  }'
```

### Create Booking (with JWT token)
```bash
curl -X POST http://localhost:8080/api/v1/bookings \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -d '{
    "schedule_id": 1,
    "seats": [1, 2],
    "passenger_details": [
      {
        "name": "John Doe",
        "age": 30,
        "gender": "male",
        "seat_number": 1
      },
      {
        "name": "Jane Doe",
        "age": 28,
        "gender": "female",
        "seat_number": 2
      }
    ]
  }'
```

## Default Admin Account

- **Email**: admin@busbook.com
- **Password**: admin123
- **Role**: admin

## Database Schema

The application uses the following main tables:
- `users` - User accounts
- `buses` - Bus information
- `routes` - Bus routes
- `bus_stops` - Bus stops for routes
- `schedules` - Bus schedules
- `bookings` - Ticket bookings
- `passenger_details` - Passenger information

## Development

### Project Structure
```
backend/
├── config/          # Configuration files
├── database/        # Database connection and migrations
├── handlers/        # HTTP handlers
├── middleware/      # Middleware functions
├── models/          # Data models
├── routes/          # Route definitions
├── scripts/         # Database scripts
├── main.go          # Application entry point
└── go.mod           # Go modules
```

### Adding New Features

1. Create models in `models/`
2. Add handlers in `handlers/`
3. Define routes in `routes/`
4. Update database schema if needed

## Testing

```bash
# Run tests
go test ./...

# Run with coverage
go test -cover ./...
```

## Production Deployment

1. Set production environment variables
2. Use a production PostgreSQL instance
3. Configure proper CORS settings
4. Use HTTPS
5. Set secure JWT secret
6. Configure proper logging

## Troubleshooting

### Common Issues

1. **Database connection failed**
   - Check PostgreSQL is running
   - Verify database credentials
   - Ensure database exists

2. **JWT token invalid**
   - Check JWT_SECRET is set
   - Verify token format (Bearer <token>)
   - Check token expiration

3. **CORS errors**
   - Verify frontend URL in CORS config
   - Check preflight requests

### Logs

The application logs important events to stdout. Check the console output for debugging information.






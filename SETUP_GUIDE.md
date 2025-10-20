# Bus Management System - Setup Guide

This guide will help you set up the complete Bus Management System with Go backend and React frontend.

## 🚀 Quick Start

### Prerequisites
- Go 1.21 or higher
- Node.js 16 or higher  
- PostgreSQL 12 or higher
- Git

### 1. Database Setup

**Step 1: Start PostgreSQL**
```bash
# Windows: Start PostgreSQL service from Services.msc
# Linux/Mac:
sudo systemctl start postgresql
```

**Step 2: Create Database**
```bash
# Connect to PostgreSQL
psql -U postgres

# Create database and user
CREATE DATABASE bus_management;
CREATE USER bususer WITH PASSWORD 'your_password';
GRANT ALL PRIVILEGES ON DATABASE bus_management TO bususer;

# Exit psql
\q
```

**Step 3: Run Database Setup Script**
```bash
# Connect to the database
psql -U postgres -d bus_management

# Run the setup script
\i backend/scripts/setup_db.sql

# Exit psql
\q
```

### 2. Backend Setup

**Step 1: Configure Environment**
```bash
cd backend

# Edit config.env file with your database credentials
# Update the following values:
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your_actual_password
DB_NAME=bus_management
JWT_SECRET=your_very_long_and_secure_jwt_secret_key_here
PORT=8080
```

**Step 2: Install Dependencies**
```bash
cd backend
go mod tidy
```

**Step 3: Initialize Database (Optional)**
```bash
# This will seed the database with sample data
go run scripts/init.go
```

**Step 4: Run Backend**
```bash
go run main.go
```

The backend will be available at `http://localhost:8080`

### 3. Frontend Setup

**Step 1: Install Dependencies**
```bash
cd frontend
npm install
```

**Step 2: Start Frontend**
```bash
npm start
```

The frontend will be available at `http://localhost:3000`

## 🔧 Configuration

### Backend Configuration

The backend uses the `config.env` file for configuration:

```env
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your_password
DB_NAME=bus_management
JWT_SECRET=your_jwt_secret_key_here
PORT=8080
```

### Frontend Configuration

The frontend automatically connects to the backend at `http://localhost:8080`. If your backend runs on a different port, update the proxy setting in `frontend/package.json`:

```json
{
  "proxy": "http://localhost:8080"
}
```

## 🎯 Default Accounts

### Admin Account
- **Email**: admin@busbook.com
- **Password**: admin123
- **Role**: admin

### Sample Data
The system comes with:
- 4 sample buses (City Express, Travel Line, Comfort Plus, Budget Bus)
- 5 sample routes (New York ↔ Boston, Philadelphia, Washington DC)
- Sample schedules for testing

## 📱 Features

### User Features
- ✅ User registration and login
- ✅ Search buses by route and date
- ✅ View bus details and seat availability
- ✅ Book tickets with passenger details
- ✅ View booking history
- ✅ Cancel bookings
- ✅ User profile management

### Admin Features
- ✅ Admin dashboard
- ✅ Bus management (CRUD operations)
- ✅ Booking management
- ✅ View all bookings and users
- ✅ Update booking status

### Technical Features
- ✅ JWT Authentication
- ✅ Role-based access control
- ✅ Responsive design
- ✅ Real-time seat availability
- ✅ Secure password hashing
- ✅ RESTful API
- ✅ PostgreSQL database

## 🔍 API Endpoints

### Authentication
- `POST /api/v1/auth/register` - User registration
- `POST /api/v1/auth/login` - User login

### Public Routes
- `POST /api/v1/buses/search` - Search buses
- `GET /api/v1/routes` - Get all routes
- `GET /api/v1/routes/:id/stops` - Get bus stops
- `GET /api/v1/schedules/:id` - Get schedule details

### Protected Routes (JWT Required)
- `GET /api/v1/profile` - Get user profile
- `POST /api/v1/bookings` - Create booking
- `GET /api/v1/bookings` - Get user bookings
- `GET /api/v1/bookings/:id` - Get specific booking
- `PUT /api/v1/bookings/:id/cancel` - Cancel booking

### Admin Routes (Admin Role Required)
- `GET /api/v1/admin/buses` - Get all buses
- `POST /api/v1/admin/buses` - Create bus
- `PUT /api/v1/admin/buses/:id` - Update bus
- `DELETE /api/v1/admin/buses/:id` - Delete bus
- `GET /api/v1/admin/bookings` - Get all bookings
- `PUT /api/v1/admin/bookings/:id/status` - Update booking status

## 🧪 Testing the Application

### 1. Test User Registration
1. Go to `http://localhost:3000/register`
2. Fill in the registration form
3. Verify you're logged in and redirected to home

### 2. Test Bus Search
1. On the homepage, search for buses from "New York" to "Boston"
2. Select today's date
3. Click "Search Buses"
4. Verify results are displayed

### 3. Test Booking Flow
1. Select a bus from search results
2. Choose seats
3. Enter passenger details
4. Complete the booking process

### 4. Test Admin Features
1. Login with admin account (admin@busbook.com / admin123)
2. Go to Admin Dashboard
3. Test bus management features
4. View all bookings

## 🐛 Troubleshooting

### Common Issues

**1. Database Connection Failed**
```
Error: failed to connect to database
```
**Solution**: 
- Check PostgreSQL is running
- Verify database credentials in `config.env`
- Ensure database `bus_management` exists

**2. Frontend Can't Connect to Backend**
```
Error: Network Error
```
**Solution**:
- Ensure backend is running on port 8080
- Check CORS configuration in backend
- Verify proxy setting in frontend package.json

**3. JWT Token Invalid**
```
Error: Invalid token
```
**Solution**:
- Check JWT_SECRET is set in backend
- Clear browser localStorage and login again
- Verify token format in API requests

**4. Migration Errors**
```
Error: failed to run migrations
```
**Solution**:
- Check database permissions
- Ensure PostgreSQL version is 12+
- Manually run the SQL script if needed

### Logs and Debugging

**Backend Logs**: Check console output when running `go run main.go`

**Frontend Logs**: Check browser developer console (F12)

**Database Logs**: Check PostgreSQL logs for connection issues

## 🚀 Production Deployment

### Backend Deployment
1. Build the Go application: `go build -o bus-api main.go`
2. Set production environment variables
3. Use a production PostgreSQL instance
4. Configure proper CORS settings
5. Use HTTPS in production

### Frontend Deployment
1. Build the React app: `npm run build`
2. Deploy to static hosting (Netlify, Vercel, etc.)
3. Update API URLs for production
4. Configure environment variables

## 📞 Support

If you encounter any issues:
1. Check the troubleshooting section above
2. Verify all prerequisites are installed
3. Check logs for error messages
4. Ensure database is properly set up

## 🎉 You're All Set!

Your Bus Management System is now ready to use! 

- **Frontend**: http://localhost:3000
- **Backend API**: http://localhost:8080
- **Admin Login**: admin@busbook.com / admin123

Happy coding! 🚌✨






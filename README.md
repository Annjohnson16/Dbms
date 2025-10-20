# Bus Management System

A full-stack web application for managing bus bookings, routes, and schedules with JWT authentication.

## Features

### User Features
- User registration and login with JWT authentication
- Search buses by route, date, and time
- View bus details, schedules, and seat availability
- Book tickets with passenger details
- View booking history and manage bookings
- Cancel bookings (with restrictions)
- User profile management

### Admin Features
- Admin dashboard for managing buses, routes, and schedules
- View all bookings and manage booking status
- Add, edit, and delete buses
- Update booking and payment status
- User management

### Technical Features
- **Backend**: Go with Gin framework, JWT authentication, PostgreSQL database
- **Frontend**: React.js with TypeScript, Tailwind CSS
- **Database**: PostgreSQL with proper relationships and constraints
- **Authentication**: JWT tokens with role-based access control
- **API**: RESTful API with comprehensive endpoints

## Tech Stack

### Backend
- **Language**: Go 1.21+
- **Framework**: Gin
- **Database**: PostgreSQL
- **ORM**: GORM
- **Authentication**: JWT
- **Password Hashing**: bcrypt

### Frontend
- **Language**: TypeScript
- **Framework**: React 18
- **Routing**: React Router v6
- **Styling**: Tailwind CSS
- **Icons**: Lucide React
- **HTTP Client**: Axios
- **State Management**: React Context API

## Project Structure

```
bus-management-system/
├── backend/                 # Go backend
│   ├── config/             # Configuration files
│   ├── database/           # Database connection and migrations
│   ├── handlers/           # HTTP handlers
│   ├── middleware/         # Middleware functions
│   ├── models/             # Data models
│   ├── routes/             # Route definitions
│   ├── scripts/            # Database setup scripts
│   ├── main.go             # Application entry point
│   ├── go.mod              # Go modules
│   └── README.md           # Backend documentation
├── frontend/               # React frontend
│   ├── public/             # Static files
│   ├── src/
│   │   ├── components/     # React components
│   │   ├── pages/          # Page components
│   │   ├── context/        # React context
│   │   ├── services/       # API services
│   │   ├── types/          # TypeScript types
│   │   └── App.tsx         # Main app component
│   ├── package.json        # Node.js dependencies
│   └── tailwind.config.js  # Tailwind configuration
└── README.md               # This file
```

## Setup Instructions

### Prerequisites
- Go 1.21 or higher
- Node.js 16 or higher
- PostgreSQL 12 or higher
- Git

### Backend Setup

1. **Clone the repository**
   ```bash
   git clone <repository-url>
   cd bus-management-system
   ```

2. **Set up PostgreSQL database**
   ```bash
   # Start PostgreSQL service
   sudo systemctl start postgresql  # Linux
   # Or start from Services.msc on Windows
   
   # Connect to PostgreSQL
   psql -U postgres
   
   # Run the setup script
   \i backend/scripts/setup_db.sql
   ```

3. **Configure environment variables**
   ```bash
   cd backend
   cp config.env.example config.env
   # Edit config.env with your database credentials
   ```

4. **Install Go dependencies**
   ```bash
   cd backend
   go mod tidy
   ```

5. **Run the backend**
   ```bash
   go run main.go
   ```

   The backend will be available at `http://localhost:8080`

### Frontend Setup

1. **Install Node.js dependencies**
   ```bash
   cd frontend
   npm install
   ```

2. **Start the development server**
   ```bash
   npm start
   ```

   The frontend will be available at `http://localhost:3000`

## Database Schema

### Tables
- `users` - User accounts and authentication
- `buses` - Bus information and capacity
- `routes` - Bus routes between cities
- `bus_stops` - Intermediate stops for routes
- `schedules` - Bus schedules with timings
- `bookings` - Ticket bookings
- `passenger_details` - Passenger information for bookings

### Relationships
- Users can have multiple bookings
- Buses can have multiple schedules
- Routes can have multiple schedules and bus stops
- Bookings belong to users and schedules
- Passenger details belong to bookings

## API Endpoints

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

## Default Admin Account

- **Email**: admin@busbook.com
- **Password**: admin123
- **Role**: admin

## Usage Examples

### Register a new user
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

### Search buses
```bash
curl -X POST http://localhost:8080/api/v1/buses/search \
  -H "Content-Type: application/json" \
  -d '{
    "from": "New York",
    "to": "Boston",
    "date": "2024-01-20"
  }'
```

### Create booking (with JWT token)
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
      }
    ]
  }'
```

## Development

### Backend Development
- The backend uses Go with Gin framework
- GORM is used for database operations
- JWT middleware handles authentication
- CORS is configured for frontend integration

### Frontend Development
- React with TypeScript for type safety
- Tailwind CSS for styling
- Axios for API calls
- React Router for navigation
- Context API for state management

### Adding New Features

1. **Backend**: Add models, handlers, and routes
2. **Frontend**: Add components, pages, and API calls
3. **Database**: Update schema if needed
4. **Test**: Test both frontend and backend integration

## Deployment

### Backend Deployment
1. Build the Go application
2. Set up PostgreSQL database
3. Configure environment variables
4. Deploy using Docker or directly

### Frontend Deployment
1. Build the React application
2. Deploy to static hosting (Netlify, Vercel, etc.)
3. Update API URLs for production

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests if applicable
5. Submit a pull request

## License

This project is licensed under the MIT License.

## Support

For support and questions, please create an issue in the repository.






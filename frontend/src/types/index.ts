export interface User {
  id: number;
  name: string;
  email: string;
  phone: string;
  role: 'user' | 'admin';
}

export interface Bus {
  id: number;
  name: string;
  type: 'AC' | 'Non-AC' | 'Sleeper' | 'Semi-Sleeper';
  total_seats: number;
  available_seats: number;
  amenities: string[];
  fare: number;
  created_at: string;
  updated_at: string;
}

export interface Route {
  id: number;
  from: string;
  to: string;
  distance: number;
  duration: string;
  created_at: string;
  updated_at: string;
}

export interface BusStop {
  id: number;
  route_id: number;
  name: string;
  time: string;
  sequence: number;
}

export interface Schedule {
  id: number;
  bus_id: number;
  route_id: number;
  departure_time: string;
  arrival_time: string;
  date: string;
  status: 'active' | 'cancelled' | 'delayed';
  created_at: string;
  updated_at: string;
}

export interface ScheduleWithDetails extends Schedule {
  bus: Bus;
  route: Route;
}

export interface Booking {
  id: number;
  user_id: number;
  schedule_id: number;
  seats: number[];
  total_fare: number;
  status: 'confirmed' | 'cancelled' | 'completed';
  payment_status: 'pending' | 'completed' | 'failed';
  booking_date: string;
  created_at: string;
  updated_at: string;
  schedule?: ScheduleWithDetails;
  user?: User;
  passenger_details?: PassengerDetail[];
}

export interface PassengerDetail {
  id: number;
  booking_id: number;
  name: string;
  age: number;
  gender: 'male' | 'female' | 'other';
  seat_number: number;
}

export interface SearchFilters {
  from: string;
  to: string;
  date: string;
  time?: string;
  busType?: string;
}

export interface Seat {
  number: number;
  isAvailable: boolean;
  isSelected: boolean;
  type: 'window' | 'aisle' | 'middle';
}

// API Request/Response types
export interface LoginRequest {
  email: string;
  password: string;
}

export interface RegisterRequest {
  name: string;
  email: string;
  phone: string;
  password: string;
}

export interface SearchRequest {
  from: string;
  to: string;
  date: string;
}

export interface BookingRequest {
  schedule_id: number;
  seats: number[];
  passenger_details: PassengerDetailInput[];
}

export interface PassengerDetailInput {
  name: string;
  age: number;
  gender: 'male' | 'female' | 'other';
  seat_number: number;
}

export interface ApiResponse<T> {
  message: string;
  data?: T;
  error?: string;
}

export interface AuthResponse {
  message: string;
  token: string;
  user: User;
}

export interface SearchResponse {
  message: string;
  route: Route;
  schedules: ScheduleWithDetails[];
}






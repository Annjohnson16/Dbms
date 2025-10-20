import axios from 'axios';
import { 
  AuthResponse, 
  LoginRequest, 
  RegisterRequest, 
  SearchRequest, 
  SearchResponse,
  BookingRequest,
  Booking,
  ScheduleWithDetails,
  Route,
  Bus,
  BusStop,
  User,
  ApiResponse
} from '../types';

const API_BASE_URL = process.env.REACT_APP_API_URL || 'http://localhost:8080/api/v1';

// Create axios instance
const api = axios.create({
  baseURL: API_BASE_URL,
  headers: {
    'Content-Type': 'application/json',
  },
});

// Request interceptor to add auth token
api.interceptors.request.use(
  (config) => {
    const token = localStorage.getItem('token');
    if (token) {
      config.headers.Authorization = `Bearer ${token}`;
    }
    return config;
  },
  (error) => {
    return Promise.reject(error);
  }
);

// Response interceptor to handle auth errors
api.interceptors.response.use(
  (response) => response,
  (error) => {
    if (error.response?.status === 401) {
      localStorage.removeItem('token');
      localStorage.removeItem('user');
      window.location.href = '/login';
    }
    return Promise.reject(error);
  }
);

// Auth API
export const authAPI = {
  login: async (data: LoginRequest): Promise<AuthResponse> => {
    const response = await api.post('/auth/login', data);
    return response.data;
  },

  register: async (data: RegisterRequest): Promise<AuthResponse> => {
    const response = await api.post('/auth/register', data);
    return response.data;
  },

  getProfile: async (): Promise<{ user: User }> => {
    const response = await api.get('/profile');
    return response.data;
  },
};

// Bus API
export const busAPI = {
  search: async (data: SearchRequest): Promise<SearchResponse> => {
    const response = await api.post('/buses/search', data);
    return response.data;
  },

  getRoutes: async (): Promise<{ routes: Route[] }> => {
    const response = await api.get('/routes');
    return response.data;
  },

  getBusStops: async (routeId: number): Promise<{ bus_stops: BusStop[] }> => {
    const response = await api.get(`/routes/${routeId}/stops`);
    return response.data;
  },

  getScheduleDetails: async (scheduleId: number): Promise<{ schedule: ScheduleWithDetails; bus_stops: BusStop[] }> => {
    const response = await api.get(`/schedules/${scheduleId}`);
    return response.data;
  },
};

// Booking API
export const bookingAPI = {
  create: async (data: BookingRequest): Promise<{ booking: Booking }> => {
    const response = await api.post('/bookings', data);
    return response.data;
  },

  getUserBookings: async (): Promise<{ bookings: Booking[] }> => {
    const response = await api.get('/bookings');
    return response.data;
  },

  getBooking: async (id: number): Promise<{ booking: Booking }> => {
    const response = await api.get(`/bookings/${id}`);
    return response.data;
  },

  cancelBooking: async (id: number): Promise<{ message: string }> => {
    const response = await api.put(`/bookings/${id}/cancel`);
    return response.data;
  },
};

// Admin API
export const adminAPI = {
  getBuses: async (): Promise<{ buses: Bus[] }> => {
    const response = await api.get('/admin/buses');
    return response.data;
  },

  createBus: async (data: Partial<Bus>): Promise<{ bus: Bus }> => {
    const response = await api.post('/admin/buses', data);
    return response.data;
  },

  updateBus: async (id: number, data: Partial<Bus>): Promise<{ bus: Bus }> => {
    const response = await api.put(`/admin/buses/${id}`, data);
    return response.data;
  },

  deleteBus: async (id: number): Promise<{ message: string }> => {
    const response = await api.delete(`/admin/buses/${id}`);
    return response.data;
  },

  getAllBookings: async (): Promise<{ bookings: Booking[] }> => {
    const response = await api.get('/admin/bookings');
    return response.data;
  },

  updateBookingStatus: async (id: number, status: string, paymentStatus?: string): Promise<{ message: string }> => {
    const response = await api.put(`/admin/bookings/${id}/status`, {
      status,
      payment_status: paymentStatus,
    });
    return response.data;
  },
};

export default api;






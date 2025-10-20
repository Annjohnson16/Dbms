import React, { useState, useEffect } from 'react';
import { useNavigate } from 'react-router-dom';
import { useAppContext } from '../context/AppContext';
import { bookingAPI } from '../services/api';
import { ScheduleWithDetails, PassengerDetailInput } from '../types';
import { 
  ArrowLeft,
  Clock,
  MapPin,
  Users,
  Wifi,
  Coffee,
  User,
  CreditCard,
  CheckCircle
} from 'lucide-react';

const BookingPage: React.FC = () => {
  const { state, dispatch } = useAppContext();
  const navigate = useNavigate();
  const [schedule, setSchedule] = useState<ScheduleWithDetails | null>(null);
  const [selectedSeats, setSelectedSeats] = useState<number[]>([]);
  const [passengerDetails, setPassengerDetails] = useState<PassengerDetailInput[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');
  const [step, setStep] = useState(1); // 1: Seat Selection, 2: Passenger Details, 3: Payment, 4: Confirmation

  useEffect(() => {
    if (!state.selectedSchedule) {
      navigate('/search');
      return;
    }
    setSchedule(state.selectedSchedule);
    dispatch({ type: 'SET_SELECTED_SEATS', payload: [] });
  }, [state.selectedSchedule, navigate, dispatch]);

  const generateSeatLayout = (totalSeats: number) => {
    const seats = [];
    const seatsPerRow = 4;
    const rows = Math.ceil(totalSeats / seatsPerRow);

    for (let row = 0; row < rows; row++) {
      const rowSeats = [];
      for (let col = 0; col < seatsPerRow; col++) {
        const seatNumber = row * seatsPerRow + col + 1;
        if (seatNumber <= totalSeats) {
          const isWindow = col === 0 || col === seatsPerRow - 1;
          const isAisle = col === 1 || col === 2;
          
          rowSeats.push({
            number: seatNumber,
            isAvailable: seatNumber <= (totalSeats - (schedule?.bus?.available_seats ?? 0)) ? false : true,
            type: isWindow ? 'window' : isAisle ? 'aisle' : 'middle',
          });
        }
      }
      seats.push(rowSeats);
    }
    return seats;
  };

  const handleSeatSelect = (seatNumber: number) => {
    if (selectedSeats.includes(seatNumber)) {
      setSelectedSeats(selectedSeats.filter(seat => seat !== seatNumber));
    } else {
      setSelectedSeats([...selectedSeats, seatNumber]);
    }
  };

  const handleNext = () => {
    if (step === 1) {
      if (selectedSeats.length === 0) {
        setError('Please select at least one seat');
        return;
      }
      // Initialize passenger details
      const details: PassengerDetailInput[] = selectedSeats.map((seat, index) => ({
        name: '',
        age: 0,
        gender: 'male' as const,
        seat_number: seat,
      }));
      setPassengerDetails(details);
      setStep(2);
    } else if (step === 2) {
      // Validate passenger details
      for (const detail of passengerDetails) {
        if (!detail.name || detail.age <= 0) {
          setError('Please fill in all passenger details');
          return;
        }
      }
      setStep(3);
    }
  };

  const handleBooking = async () => {
    if (!schedule) return;

    setLoading(true);
    setError('');

    try {
      const response = await bookingAPI.create({
        schedule_id: schedule.id,
        seats: selectedSeats,
        passenger_details: passengerDetails,
      });

      dispatch({ type: 'ADD_BOOKING', payload: response.booking });
      setStep(4);
    } catch (error: any) {
      setError(error.response?.data?.error || 'Booking failed. Please try again.');
    } finally {
      setLoading(false);
    }
  };

  const handlePassengerDetailChange = (index: number, field: keyof PassengerDetailInput, value: string | number) => {
    const updated = [...passengerDetails];
    updated[index] = { ...updated[index], [field]: value };
    setPassengerDetails(updated);
  };

  const totalFare = selectedSeats.length * (schedule?.bus.fare || 0);

  if (!schedule) {
    return (
      <div className="min-h-screen flex items-center justify-center">
        <div className="loading-spinner"></div>
      </div>
    );
  }

  const seatLayout = generateSeatLayout(schedule.bus.total_seats);

  return (
    <div className="min-h-screen bg-gray-50">
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
        {/* Header */}
        <div className="flex items-center space-x-4 mb-8">
          <button
            onClick={() => navigate('/search')}
            className="flex items-center space-x-2 text-gray-600 hover:text-gray-900"
          >
            <ArrowLeft className="h-5 w-5" />
            <span>Back to Search</span>
          </button>
          <div className="flex-1">
            <h1 className="text-2xl font-bold text-gray-900">
              {schedule.bus.name} - {schedule.route.from} to {schedule.route.to}
            </h1>
            <div className="flex items-center space-x-4 text-sm text-gray-600 mt-2">
              <div className="flex items-center space-x-1">
                <Clock className="h-4 w-4" />
                <span>{schedule.departure_time} - {schedule.arrival_time}</span>
              </div>
              <div className="flex items-center space-x-1">
                <MapPin className="h-4 w-4" />
                <span>{schedule.route.duration}</span>
              </div>
            </div>
          </div>
        </div>

        {error && (
          <div className="bg-red-50 border border-red-200 text-red-600 px-4 py-3 rounded-lg mb-6">
            {error}
          </div>
        )}

        {/* Progress Steps */}
        <div className="mb-8">
          <div className="flex items-center justify-center space-x-8">
            {[1, 2, 3, 4].map((stepNumber) => (
              <div key={stepNumber} className="flex items-center">
                <div className={`w-8 h-8 rounded-full flex items-center justify-center text-sm font-medium ${
                  step >= stepNumber 
                    ? 'bg-primary-600 text-white' 
                    : 'bg-gray-200 text-gray-600'
                }`}>
                  {stepNumber}
                </div>
                <span className={`ml-2 text-sm ${
                  step >= stepNumber ? 'text-primary-600 font-medium' : 'text-gray-500'
                }`}>
                  {stepNumber === 1 && 'Select Seats'}
                  {stepNumber === 2 && 'Passenger Details'}
                  {stepNumber === 3 && 'Payment'}
                  {stepNumber === 4 && 'Confirmation'}
                </span>
                {stepNumber < 4 && (
                  <div className={`w-16 h-0.5 ml-4 ${
                    step > stepNumber ? 'bg-primary-600' : 'bg-gray-200'
                  }`} />
                )}
              </div>
            ))}
          </div>
        </div>

        <div className="grid grid-cols-1 lg:grid-cols-3 gap-8">
          {/* Main Content */}
          <div className="lg:col-span-2">
            {step === 1 && (
              <div className="card p-6">
                <h2 className="text-xl font-semibold mb-6">Select Seats</h2>
                <div className="space-y-4">
                  {seatLayout.map((row, rowIndex) => (
                    <div key={rowIndex} className="flex justify-center space-x-2">
                      {row.map((seat) => (
                        <button
                          key={seat.number}
                          onClick={() => handleSeatSelect(seat.number)}
                          disabled={!seat.isAvailable}
                          className={`w-10 h-10 rounded-lg flex items-center justify-center text-sm font-medium transition-colors ${
                            selectedSeats.includes(seat.number)
                              ? 'bg-primary-600 text-white'
                              : seat.isAvailable
                              ? 'bg-white border-2 border-gray-300 hover:border-primary-500 text-gray-700'
                              : 'bg-gray-300 text-gray-500 cursor-not-allowed'
                          }`}
                        >
                          {seat.number}
                        </button>
                      ))}
                    </div>
                  ))}
                </div>
                <div className="mt-6 flex items-center justify-center space-x-6 text-sm">
                  <div className="flex items-center space-x-2">
                    <div className="w-4 h-4 bg-white border-2 border-gray-300 rounded"></div>
                    <span>Available</span>
                  </div>
                  <div className="flex items-center space-x-2">
                    <div className="w-4 h-4 bg-primary-600 rounded"></div>
                    <span>Selected</span>
                  </div>
                  <div className="flex items-center space-x-2">
                    <div className="w-4 h-4 bg-gray-300 rounded"></div>
                    <span>Occupied</span>
                  </div>
                </div>
              </div>
            )}

            {step === 2 && (
              <div className="card p-6">
                <h2 className="text-xl font-semibold mb-6">Passenger Details</h2>
                <div className="space-y-6">
                  {passengerDetails.map((detail, index) => (
                    <div key={index} className="border border-gray-200 rounded-lg p-4">
                      <h3 className="font-medium text-gray-900 mb-4">
                        Passenger {index + 1} - Seat {detail.seat_number}
                      </h3>
                      <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
                        <div>
                          <label className="block text-sm font-medium text-gray-700 mb-1">
                            Full Name
                          </label>
                          <input
                            type="text"
                            value={detail.name}
                            onChange={(e) => handlePassengerDetailChange(index, 'name', e.target.value)}
                            className="input-field"
                            placeholder="Enter full name"
                            required
                          />
                        </div>
                        <div>
                          <label className="block text-sm font-medium text-gray-700 mb-1">
                            Age
                          </label>
                          <input
                            type="number"
                            value={detail.age}
                            onChange={(e) => handlePassengerDetailChange(index, 'age', parseInt(e.target.value) || 0)}
                            className="input-field"
                            placeholder="Enter age"
                            min="1"
                            max="120"
                            required
                          />
                        </div>
                        <div>
                          <label className="block text-sm font-medium text-gray-700 mb-1">
                            Gender
                          </label>
                          <select
                            value={detail.gender}
                            onChange={(e) => handlePassengerDetailChange(index, 'gender', e.target.value)}
                            className="input-field"
                          >
                            <option value="male">Male</option>
                            <option value="female">Female</option>
                            <option value="other">Other</option>
                          </select>
                        </div>
                      </div>
                    </div>
                  ))}
                </div>
              </div>
            )}

            {step === 3 && (
              <div className="card p-6">
                <h2 className="text-xl font-semibold mb-6">Payment</h2>
                <div className="space-y-4">
                  <div className="bg-gray-50 rounded-lg p-4">
                    <h3 className="font-medium text-gray-900 mb-4">Payment Method</h3>
                    <div className="space-y-3">
                      <label className="flex items-center space-x-3">
                        <input type="radio" name="payment" value="card" defaultChecked className="text-primary-600" />
                        <CreditCard className="h-5 w-5 text-gray-400" />
                        <span>Credit/Debit Card</span>
                      </label>
                      <label className="flex items-center space-x-3">
                        <input type="radio" name="payment" value="upi" className="text-primary-600" />
                        <span>UPI</span>
                      </label>
                      <label className="flex items-center space-x-3">
                        <input type="radio" name="payment" value="wallet" className="text-primary-600" />
                        <span>Digital Wallet</span>
                      </label>
                    </div>
                  </div>
                  
                  <div className="bg-yellow-50 border border-yellow-200 rounded-lg p-4">
                    <p className="text-sm text-yellow-800">
                      <strong>Note:</strong> This is a demo application. No actual payment will be processed.
                      The booking will be created with pending payment status.
                    </p>
                  </div>
                </div>
              </div>
            )}

            {step === 4 && (
              <div className="card p-6 text-center">
                <div className="text-green-600 mb-4">
                  <CheckCircle className="h-16 w-16 mx-auto" />
                </div>
                <h2 className="text-2xl font-bold text-gray-900 mb-4">
                  Booking Confirmed!
                </h2>
                <p className="text-gray-600 mb-6">
                  Your bus tickets have been booked successfully. You will receive a confirmation email shortly.
                </p>
                <div className="flex space-x-4 justify-center">
                  <button
                    onClick={() => navigate('/profile')}
                    className="btn-primary"
                  >
                    View My Bookings
                  </button>
                  <button
                    onClick={() => navigate('/')}
                    className="btn-secondary"
                  >
                    Book Another Ticket
                  </button>
                </div>
              </div>
            )}
          </div>

          {/* Sidebar */}
          <div className="lg:col-span-1">
            <div className="card p-6 sticky top-8">
              <h3 className="text-lg font-semibold mb-4">Booking Summary</h3>
              
              <div className="space-y-4">
                <div className="flex items-center justify-between">
                  <span className="text-gray-600">Bus</span>
                  <span className="font-medium">{schedule.bus.name}</span>
                </div>
                <div className="flex items-center justify-between">
                  <span className="text-gray-600">Route</span>
                  <span className="font-medium">{schedule.route.from} → {schedule.route.to}</span>
                </div>
                <div className="flex items-center justify-between">
                  <span className="text-gray-600">Date & Time</span>
                  <span className="font-medium">{schedule.departure_time}</span>
                </div>
                <div className="flex items-center justify-between">
                  <span className="text-gray-600">Seats</span>
                  <span className="font-medium">{selectedSeats.length}</span>
                </div>
                <div className="flex items-center justify-between">
                  <span className="text-gray-600">Seat Numbers</span>
                  <span className="font-medium">{selectedSeats.join(', ')}</span>
                </div>
                
                <div className="border-t border-gray-200 pt-4">
                  <div className="flex items-center justify-between">
                    <span className="text-gray-600">Fare per seat</span>
                    <span className="font-medium">₹{schedule.bus.fare}</span>
                  </div>
                  <div className="flex items-center justify-between mt-2">
                    <span className="text-lg font-semibold">Total</span>
                    <span className="text-lg font-bold">₹{totalFare}</span>
                  </div>
                </div>
              </div>

              {step < 4 && (
                <button
                  onClick={step === 3 ? handleBooking : handleNext}
                  disabled={loading}
                  className="w-full mt-6 btn-primary"
                >
                  {loading ? (
                    <div className="loading-spinner h-5 w-5"></div>
                  ) : step === 3 ? (
                    'Confirm Booking'
                  ) : (
                    'Next'
                  )}
                </button>
              )}
            </div>
          </div>
        </div>
      </div>
    </div>
  );
};

export default BookingPage;





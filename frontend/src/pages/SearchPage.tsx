import React, { useState, useEffect } from 'react';
import { useNavigate } from 'react-router-dom';
import { useAppContext } from '../context/AppContext';
import { busAPI } from '../services/api';
import { SearchFilters, ScheduleWithDetails } from '../types';
import { 
  Search, 
  MapPin, 
  Calendar, 
  Clock, 
  Users, 
  Star,
  ArrowRight,
  Filter,
  Wifi,
  Coffee
} from 'lucide-react';

const SearchPage: React.FC = () => {
  const { state, dispatch } = useAppContext();
  const navigate = useNavigate();
  const [searchData, setSearchData] = useState<SearchFilters>({
    from: '',
    to: '',
    date: new Date().toISOString().split('T')[0],
  });
  const [schedules, setSchedules] = useState<ScheduleWithDetails[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');
  const [showFilters, setShowFilters] = useState(false);

  useEffect(() => {
    // Use search filters from context if available
    if (state.searchFilters) {
      setSearchData(state.searchFilters);
      handleSearch(state.searchFilters);
    }
  }, [state.searchFilters]);

  const handleSearch = async (filters: SearchFilters) => {
    setLoading(true);
    setError('');

    try {
      const response = await busAPI.search({
        from: filters.from,
        to: filters.to,
        date: filters.date,
      });
      
      setSchedules(response.schedules);
    } catch (error: any) {
      setError(error.response?.data?.error || 'Failed to search buses');
    } finally {
      setLoading(false);
    }
  };

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    if (searchData.from && searchData.to && searchData.date) {
      dispatch({ type: 'SET_SEARCH_FILTERS', payload: searchData });
      handleSearch(searchData);
    }
  };

  const handleSelectBus = (schedule: ScheduleWithDetails) => {
    dispatch({ type: 'SET_SELECTED_SCHEDULE', payload: schedule });
    navigate('/booking');
  };

  const formatTime = (time: string) => {
    return time;
  };

  const formatDate = (dateStr: string) => {
    const date = new Date(dateStr);
    return date.toLocaleDateString('en-US', {
      weekday: 'long',
      year: 'numeric',
      month: 'long',
      day: 'numeric',
    });
  };

  return (
    <div className="min-h-screen bg-gray-50">
      {/* Search Section */}
      <div className="bg-white shadow-sm border-b border-gray-200">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-6">
          <form onSubmit={handleSubmit} className="space-y-4">
            <div className="grid grid-cols-1 md:grid-cols-4 gap-4">
              <div>
                <label className="block text-sm font-medium text-gray-700 mb-1">
                  From
                </label>
                <div className="relative">
                  <MapPin className="absolute left-3 top-1/2 transform -translate-y-1/2 h-4 w-4 text-gray-400" />
                  <input
                    type="text"
                    value={searchData.from}
                    onChange={(e) => setSearchData({ ...searchData, from: e.target.value })}
                    className="input-field pl-10"
                    placeholder="Departure city"
                    required
                  />
                </div>
              </div>
              <div>
                <label className="block text-sm font-medium text-gray-700 mb-1">
                  To
                </label>
                <div className="relative">
                  <MapPin className="absolute left-3 top-1/2 transform -translate-y-1/2 h-4 w-4 text-gray-400" />
                  <input
                    type="text"
                    value={searchData.to}
                    onChange={(e) => setSearchData({ ...searchData, to: e.target.value })}
                    className="input-field pl-10"
                    placeholder="Destination city"
                    required
                  />
                </div>
              </div>
              <div>
                <label className="block text-sm font-medium text-gray-700 mb-1">
                  Date
                </label>
                <div className="relative">
                  <Calendar className="absolute left-3 top-1/2 transform -translate-y-1/2 h-4 w-4 text-gray-400" />
                  <input
                    type="date"
                    value={searchData.date}
                    onChange={(e) => setSearchData({ ...searchData, date: e.target.value })}
                    className="input-field pl-10"
                    min={new Date().toISOString().split('T')[0]}
                    required
                  />
                </div>
              </div>
              <div className="flex items-end space-x-2">
                <button
                  type="submit"
                  disabled={loading}
                  className="flex-1 btn-primary flex items-center justify-center space-x-2"
                >
                  <Search className="h-4 w-4" />
                  <span>{loading ? 'Searching...' : 'Search'}</span>
                </button>
                <button
                  type="button"
                  onClick={() => setShowFilters(!showFilters)}
                  className="btn-secondary flex items-center justify-center"
                >
                  <Filter className="h-4 w-4" />
                </button>
              </div>
            </div>

            {/* Additional Filters */}
            {showFilters && (
              <div className="grid grid-cols-1 md:grid-cols-3 gap-4 pt-4 border-t border-gray-200">
                <div>
                  <label className="block text-sm font-medium text-gray-700 mb-1">
                    Bus Type
                  </label>
                  <select
                    value={searchData.busType || ''}
                    onChange={(e) => setSearchData({ ...searchData, busType: e.target.value })}
                    className="input-field"
                  >
                    <option value="">All Types</option>
                    <option value="AC">AC</option>
                    <option value="Non-AC">Non-AC</option>
                    <option value="Sleeper">Sleeper</option>
                    <option value="Semi-Sleeper">Semi-Sleeper</option>
                  </select>
                </div>
                <div>
                  <label className="block text-sm font-medium text-gray-700 mb-1">
                    Departure Time
                  </label>
                  <select
                    value={searchData.time || ''}
                    onChange={(e) => setSearchData({ ...searchData, time: e.target.value })}
                    className="input-field"
                  >
                    <option value="">Any Time</option>
                    <option value="morning">Morning (6AM - 12PM)</option>
                    <option value="afternoon">Afternoon (12PM - 6PM)</option>
                    <option value="evening">Evening (6PM - 12AM)</option>
                    <option value="night">Night (12AM - 6AM)</option>
                  </select>
                </div>
              </div>
            )}
          </form>
        </div>
      </div>

      {/* Results Section */}
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
        {error && (
          <div className="bg-red-50 border border-red-200 text-red-600 px-4 py-3 rounded-lg mb-6">
            {error}
          </div>
        )}

        {loading ? (
          <div className="flex items-center justify-center py-12">
            <div className="loading-spinner"></div>
          </div>
        ) : schedules.length > 0 ? (
          <>
            <div className="flex items-center justify-between mb-6">
              <h2 className="text-2xl font-bold text-gray-900">
                Available Buses ({schedules.length})
              </h2>
              <div className="text-sm text-gray-600">
                {formatDate(searchData.date)}
              </div>
            </div>

            <div className="space-y-6">
              {schedules.map((schedule) => (
                <div key={schedule.id} className="card p-6 hover:shadow-lg transition-shadow">
                  <div className="grid grid-cols-1 lg:grid-cols-4 gap-6">
                    {/* Bus Info */}
                    <div className="lg:col-span-2">
                      <div className="flex items-center justify-between mb-4">
                        <div>
                          <h3 className="text-xl font-semibold text-gray-900">
                            {schedule.bus.name}
                          </h3>
                          <p className="text-sm text-gray-600">
                            {schedule.bus.type} • {schedule.bus.total_seats} Seats
                          </p>
                        </div>
                        <div className="flex items-center space-x-1">
                          <Star className="h-4 w-4 text-yellow-400 fill-current" />
                          <span className="text-sm font-medium">4.8</span>
                        </div>
                      </div>

                      <div className="space-y-2">
                        <div className="flex items-center space-x-2 text-sm text-gray-600">
                          <Clock className="h-4 w-4" />
                          <span>
                            {formatTime(schedule.departure_time)} - {formatTime(schedule.arrival_time)}
                          </span>
                        </div>
                        <div className="flex items-center space-x-2 text-sm text-gray-600">
                          <MapPin className="h-4 w-4" />
                          <span>{schedule.route.from} → {schedule.route.to}</span>
                        </div>
                        <div className="flex items-center space-x-2 text-sm text-gray-600">
                          <Users className="h-4 w-4" />
                          <span>{schedule.bus.available_seats} seats available</span>
                        </div>
                      </div>

                      {/* Amenities */}
                      <div className="mt-4 flex flex-wrap gap-2">
                        {schedule.bus.amenities.map((amenity, index) => (
                          <span
                            key={index}
                            className="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-green-100 text-green-800"
                          >
                            {amenity === 'WiFi' && <Wifi className="h-3 w-3 mr-1" />}
                            {amenity === 'Snacks' && <Coffee className="h-3 w-3 mr-1" />}
                            {amenity}
                          </span>
                        ))}
                      </div>
                    </div>

                    {/* Price and Action */}
                    <div className="lg:col-span-2 flex flex-col justify-between">
                      <div className="text-right">
                        <div className="text-3xl font-bold text-gray-900">
                          ₹{schedule.bus.fare}
                        </div>
                        <div className="text-sm text-gray-600">per seat</div>
                        <div className="text-sm text-gray-600 mt-2">
                          Journey Time: {schedule.route.duration}
                        </div>
                      </div>

                      <button
                        onClick={() => handleSelectBus(schedule)}
                        className="w-full mt-4 btn-primary flex items-center justify-center space-x-2"
                      >
                        <span>Select Bus</span>
                        <ArrowRight className="h-4 w-4" />
                      </button>
                    </div>
                  </div>
                </div>
              ))}
            </div>
          </>
        ) : (
          <div className="text-center py-12">
            <div className="text-gray-400 mb-4">
              <Search className="h-12 w-12 mx-auto" />
            </div>
            <h3 className="text-lg font-medium text-gray-900 mb-2">
              No buses found
            </h3>
            <p className="text-gray-600">
              Try adjusting your search criteria or check back later for more options.
            </p>
          </div>
        )}
      </div>
    </div>
  );
};

export default SearchPage;






const API_BASE = '/api/v1';

export function getToken() {
  return localStorage.getItem('shoira_token') || '';
}

export function setToken(token) {
  if (token) {
    localStorage.setItem('shoira_token', token);
  } else {
    localStorage.removeItem('shoira_token');
  }
}

async function request(path, options = {}) {
  const headers = { ...(options.headers || {}) };
  if (options.body && !headers['Content-Type']) {
    headers['Content-Type'] = 'application/json';
  }
  const token = getToken();
  if (token) {
    headers['Authorization'] = `Bearer ${token}`;
  }

  const res = await fetch(`${API_BASE}${path}`, {
    ...options,
    headers
  });

  const text = await res.text();
  let data = null;
  try {
    data = text ? JSON.parse(text) : null;
  } catch {
    data = { error: text };
  }

  if (!res.ok) {
    throw new Error(data?.error || `So'rov xatoligi (${res.status})`);
  }
  return data;
}

export const api = {
  register: (payload) => request('/auth/register', { method: 'POST', body: JSON.stringify(payload) }),
  login: (payload) => request('/auth/login', { method: 'POST', body: JSON.stringify(payload) }),
  me: () => request('/me'),
  adminListUsers: (role = '') => request(`/admin/users${role ? `?role=${encodeURIComponent(role)}` : ''}`),
  adminCreateUser: (payload) => request('/admin/users', { method: 'POST', body: JSON.stringify(payload) }),

  listSanatoriums: () => request('/sanatoriums'),
  createSanatorium: (payload) => request('/admin/sanatoriums', { method: 'POST', body: JSON.stringify(payload) }),
  listAmenities: () => request('/amenities'),

  listProperties: (params = {}) => {
    const qs = new URLSearchParams();
    Object.entries(params).forEach(([k, v]) => {
      if (v !== '' && v !== null && v !== undefined) qs.set(k, String(v));
    });
    const suffix = qs.toString() ? `?${qs.toString()}` : '';
    return request(`/properties${suffix}`);
  },
  getProperty: (id) => request(`/properties/${id}`),
  createProperty: (payload) => request('/properties', { method: 'POST', body: JSON.stringify(payload) }),
  updateProperty: (id, payload) => request(`/properties/${id}`, { method: 'PUT', body: JSON.stringify(payload) }),
  addRoom: (propId, payload) => request(`/properties/${propId}/rooms`, { method: 'POST', body: JSON.stringify(payload) }),
  adminUpdatePricing: (propId, price_per_day) =>
    request(`/admin/properties/${propId}/pricing`, { method: 'PATCH', body: JSON.stringify({ price_per_day }) }),
  adminUpdateLocation: (propId, payload) =>
    request(`/admin/properties/${propId}/location`, { method: 'PATCH', body: JSON.stringify(payload) }),

  getAvailability: (propId) => request(`/properties/${propId}/availability`),
  createBooking: (payload) => request('/bookings', { method: 'POST', body: JSON.stringify(payload) }),
  updateBookingDates: (id, payload) =>
    request(`/bookings/${id}/dates`, { method: 'PATCH', body: JSON.stringify(payload) }),
  cancelBooking: (id) => request(`/bookings/${id}/cancel`, { method: 'PATCH' }),
  adminConnectBooking: (id, payload) =>
    request(`/admin/bookings/${id}/connect`, { method: 'PATCH', body: JSON.stringify(payload) }),
  myBookings: () => request('/bookings/my')
};

export function formatSom(amount) {
  return `${Number(amount || 0).toLocaleString('uz-UZ')} so'm`;
}

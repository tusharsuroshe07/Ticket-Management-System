import axios from 'axios';

const api = axios.create({
  baseURL: 'http://localhost:8080/api',
  headers: {
    'Content-Type': 'application/json'
  }
});

export default {
  // Tickets
  getTickets(query = '') {
    return api.get(`/tickets${query ? `?q=${query}` : ''}`);
  },
  getTicket(id) {
    return api.get(`/tickets/${id}`);
  },
  createTicket(ticket) {
    return api.post('/tickets', ticket);
  },
  updateTicketStatus(id, status) {
    return api.put(`/tickets/${id}/status`, { status });
  },
  
  // Responses
  addResponse(ticketId, content) {
    return api.post(`/tickets/${ticketId}/responses`, { content });
  }
};

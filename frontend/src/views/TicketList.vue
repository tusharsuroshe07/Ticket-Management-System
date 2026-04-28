<script setup>
import { ref, onMounted } from 'vue';
import { useRouter } from 'vue-router';
import api from '../services/api';

const router = useRouter();
const tickets = ref([]);
const searchQuery = ref('');
const loading = ref(false);
const error = ref('');

// Modal state
const showModal = ref(false);
const newTicket = ref({ title: '', description: '' });
const creating = ref(false);

const fetchTickets = async () => {
  loading.value = true;
  error.value = '';
  try {
    const response = await api.getTickets(searchQuery.value);
    tickets.value = response.data;
  } catch (err) {
    error.value = 'Failed to fetch tickets. Please try again.';
    console.error(err);
  } finally {
    loading.value = false;
  }
};

const handleSearch = () => {
  fetchTickets();
};

const viewTicket = (id) => {
  router.push({ name: 'TicketDetail', params: { id } });
};

const submitTicket = async () => {
  if (!newTicket.value.title || !newTicket.value.description) {
    alert('Title and description are required.');
    return;
  }
  
  creating.value = true;
  try {
    await api.createTicket(newTicket.value);
    showModal.value = false;
    newTicket.value = { title: '', description: '' };
    fetchTickets(); // Refresh list
  } catch (err) {
    alert('Failed to create ticket.');
    console.error(err);
  } finally {
    creating.value = false;
  }
};

const getStatusClass = (status) => {
  const map = {
    'Open': 'status-open',
    'In Progress': 'status-in-progress',
    'Resolved': 'status-resolved',
    'Closed': 'status-closed'
  };
  return map[status] || '';
};

const formatDate = (dateString) => {
  return new Date(dateString).toLocaleDateString() + ' ' + new Date(dateString).toLocaleTimeString();
};

onMounted(() => {
  fetchTickets();
});
</script>

<template>
  <div class="ticket-list-view">
    <div class="header-actions">
      <div class="search-bar">
        <input 
          v-model="searchQuery" 
          @keyup.enter="handleSearch"
          type="text" 
          placeholder="Search tickets..." 
          class="form-control"
        />
        <button @click="handleSearch" class="btn btn-primary">Search</button>
      </div>
      <button @click="showModal = true" class="btn btn-primary create-btn">+ New Ticket</button>
    </div>

    <div v-if="error" class="error-msg">{{ error }}</div>
    <div v-if="loading" class="loading">Loading tickets...</div>

    <div v-if="!loading && tickets.length === 0" class="empty-state">
      No tickets found. Create one to get started!
    </div>

    <div class="ticket-grid">
      <div 
        v-for="ticket in tickets" 
        :key="ticket.id" 
        class="card ticket-card"
        @click="viewTicket(ticket.id)"
      >
        <div class="ticket-header">
          <h3>#{{ ticket.id }} - {{ ticket.title }}</h3>
          <span :class="['badge', getStatusClass(ticket.status)]">{{ ticket.status }}</span>
        </div>
        <p class="ticket-desc">{{ ticket.description.substring(0, 100) }}{{ ticket.description.length > 100 ? '...' : '' }}</p>
        <div class="ticket-meta">
          <small>Created: {{ formatDate(ticket.created_at) }}</small>
        </div>
      </div>
    </div>

    <!-- Create Ticket Modal -->
    <div v-if="showModal" class="modal-overlay" @click.self="showModal = false">
      <div class="modal-content card">
        <h2>Create New Ticket</h2>
        <div class="form-group">
          <label>Title</label>
          <input v-model="newTicket.title" type="text" class="form-control" required />
        </div>
        <div class="form-group">
          <label>Description</label>
          <textarea v-model="newTicket.description" class="form-control" rows="5" required></textarea>
        </div>
        <div class="modal-actions">
          <button @click="showModal = false" class="btn" :disabled="creating">Cancel</button>
          <button @click="submitTicket" class="btn btn-primary" :disabled="creating">
            {{ creating ? 'Creating...' : 'Create Ticket' }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.header-actions {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 2rem;
  flex-wrap: wrap;
  gap: 1rem;
}

.search-bar {
  display: flex;
  gap: 0.5rem;
  flex: 1;
  max-width: 500px;
}

.ticket-grid {
  display: grid;
  gap: 1rem;
}

.ticket-card {
  cursor: pointer;
  transition: transform 0.2s, box-shadow 0.2s;
}

.ticket-card:hover {
  transform: translateY(-2px);
  box-shadow: 0 4px 12px rgba(0,0,0,0.1);
}

.ticket-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 0.5rem;
}

.ticket-header h3 {
  margin: 0;
  color: #2c3e50;
  font-size: 1.1rem;
}

.ticket-desc {
  color: #666;
  margin-bottom: 1rem;
}

.ticket-meta {
  color: #999;
}

.error-msg {
  color: #e74c3c;
  padding: 1rem;
  background: #fadbd8;
  border-radius: 4px;
  margin-bottom: 1rem;
}

.empty-state {
  text-align: center;
  padding: 3rem;
  color: #666;
  background: white;
  border-radius: 8px;
}

/* Modal Styles */
.modal-overlay {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: rgba(0,0,0,0.5);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 1000;
}

.modal-content {
  width: 100%;
  max-width: 500px;
  margin: 1rem;
}

.modal-actions {
  display: flex;
  justify-content: flex-end;
  gap: 1rem;
  margin-top: 1.5rem;
}
</style>

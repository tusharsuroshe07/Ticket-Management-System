<script setup>
import { ref, onMounted } from 'vue';
import { useRouter } from 'vue-router';
import api from '../services/api';

const props = defineProps({
  id: {
    type: String,
    required: true
  }
});

const router = useRouter();
const ticket = ref(null);
const loading = ref(true);
const error = ref('');
const newResponse = ref('');
const submittingResponse = ref(false);
const updatingStatus = ref(false);

const availableStatuses = ['Open', 'In Progress', 'Resolved', 'Closed'];

const fetchTicket = async () => {
  loading.value = true;
  error.value = '';
  try {
    const response = await api.getTicket(props.id);
    ticket.value = response.data;
  } catch (err) {
    error.value = 'Failed to load ticket details.';
    console.error(err);
  } finally {
    loading.value = false;
  }
};

const updateStatus = async (newStatus) => {
  if (ticket.value.status === newStatus) return;
  
  updatingStatus.value = true;
  try {
    await api.updateTicketStatus(props.id, newStatus);
    ticket.value.status = newStatus;
  } catch (err) {
    alert('Failed to update status.');
    console.error(err);
  } finally {
    updatingStatus.value = false;
  }
};

const submitResponse = async () => {
  if (!newResponse.value.trim()) return;
  
  submittingResponse.value = true;
  try {
    const response = await api.addResponse(props.id, newResponse.value);
    // Initialize array if null
    if (!ticket.value.responses) {
      ticket.value.responses = [];
    }
    ticket.value.responses.push(response.data);
    newResponse.value = '';
  } catch (err) {
    alert('Failed to add response.');
    console.error(err);
  } finally {
    submittingResponse.value = false;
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

const goBack = () => {
  router.push('/');
};

onMounted(() => {
  fetchTicket();
});
</script>

<template>
  <div class="ticket-detail-view">
    <button @click="goBack" class="btn btn-secondary back-btn">&larr; Back to Tickets</button>

    <div v-if="loading" class="loading">Loading ticket details...</div>
    <div v-else-if="error" class="error-msg">{{ error }}</div>
    
    <div v-else-if="ticket">
      <!-- Main Ticket Card -->
      <div class="card main-ticket">
        <div class="ticket-header-row">
          <h2>#{{ ticket.id }} - {{ ticket.title }}</h2>
          <div class="status-control">
            <span class="status-label">Status:</span>
            <select 
              :value="ticket.status" 
              @change="updateStatus($event.target.value)"
              :disabled="updatingStatus"
              :class="['form-control', 'status-select', getStatusClass(ticket.status)]"
            >
              <option v-for="status in availableStatuses" :key="status" :value="status">
                {{ status }}
              </option>
            </select>
            <span v-if="updatingStatus" class="updating-spinner">...</span>
          </div>
        </div>
        
        <div class="ticket-meta-info">
          Requested on: {{ formatDate(ticket.created_at) }}
        </div>
        
        <div class="ticket-description">
          {{ ticket.description }}
        </div>
      </div>

      <!-- Responses Section -->
      <div class="responses-section">
        <h3>History & Responses</h3>
        
        <div v-if="!ticket.responses || ticket.responses.length === 0" class="no-responses">
          No responses yet.
        </div>
        
        <div class="responses-list" v-else>
          <div v-for="response in ticket.responses" :key="response.id" class="card response-card">
            <div class="response-header">
              <span class="response-time">{{ formatDate(response.created_at) }}</span>
            </div>
            <div class="response-content">
              {{ response.content }}
            </div>
          </div>
        </div>

        <!-- Add Response Box -->
        <div class="card add-response-card">
          <h4>Add a Response</h4>
          <textarea 
            v-model="newResponse" 
            class="form-control" 
            rows="4" 
            placeholder="Type your response here..."
            :disabled="submittingResponse"
          ></textarea>
          <div class="response-actions">
            <button 
              @click="submitResponse" 
              class="btn btn-primary"
              :disabled="!newResponse.trim() || submittingResponse"
            >
              {{ submittingResponse ? 'Submitting...' : 'Submit Response' }}
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.back-btn {
  margin-bottom: 1.5rem;
  background-color: transparent;
  border: 1px solid #ccc;
  color: #555;
}

.back-btn:hover {
  background-color: #f0f0f0;
}

.ticket-header-row {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  flex-wrap: wrap;
  gap: 1rem;
  margin-bottom: 1rem;
}

.ticket-header-row h2 {
  margin: 0;
  color: #2c3e50;
  flex: 1;
}

.status-control {
  display: flex;
  align-items: center;
  gap: 0.5rem;
}

.status-label {
  font-weight: 500;
  color: #666;
}

.status-select {
  padding: 0.5rem;
  border-radius: 4px;
  font-weight: 600;
  cursor: pointer;
  border: none;
  outline: none;
}

.ticket-meta-info {
  font-size: 0.9rem;
  color: #888;
  margin-bottom: 2rem;
  padding-bottom: 1rem;
  border-bottom: 1px solid #eee;
}

.ticket-description {
  white-space: pre-wrap;
  line-height: 1.6;
  color: #444;
}

.responses-section {
  margin-top: 2rem;
}

.responses-section h3 {
  margin-bottom: 1.5rem;
  color: #2c3e50;
}

.no-responses {
  color: #888;
  font-style: italic;
  margin-bottom: 2rem;
}

.responses-list {
  display: flex;
  flex-direction: column;
  gap: 1rem;
  margin-bottom: 2rem;
}

.response-card {
  background-color: #f9f9f9;
  border-left: 4px solid #3498db;
  padding: 1rem;
}

.response-header {
  margin-bottom: 0.5rem;
}

.response-time {
  font-size: 0.85rem;
  color: #999;
}

.response-content {
  white-space: pre-wrap;
  color: #333;
  line-height: 1.5;
}

.add-response-card {
  background-color: #fcfcfc;
}

.add-response-card h4 {
  margin-top: 0;
  margin-bottom: 1rem;
  color: #2c3e50;
}

.response-actions {
  display: flex;
  justify-content: flex-end;
  margin-top: 1rem;
}

.updating-spinner {
  font-size: 0.8rem;
  color: #666;
  animation: blink 1s infinite;
}

@keyframes blink {
  0% { opacity: 0.2; }
  50% { opacity: 1; }
  100% { opacity: 0.2; }
}

/* Base styles overridden for the select dropdown */
.status-open { background-color: #fadbd8; color: #c0392b; }
.status-in-progress { background-color: #fdebd0; color: #d35400; }
.status-resolved { background-color: #d6eaf8; color: #2980b9; }
.status-closed { background-color: #d5f5e3; color: #27ae60; }
</style>

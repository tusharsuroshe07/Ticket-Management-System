<script setup>
</script>

<template>
  <div class="app-container">
    <header class="app-header">
      <h1>Support Ticket Management System</h1>
    </header>
    <main class="app-main">
      <router-view></router-view>
    </main>
  </div>
</template>

<style>
body {
  margin: 0;
  font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, Oxygen, Ubuntu, Cantarell, 'Open Sans', 'Helvetica Neue', sans-serif;
  background-color: #f4f6f8;
  color: #333;
}

.app-container {
  max-width: 1000px;
  margin: 0 auto;
}

.app-header {
  background-color: #fff;
  padding: 1rem 2rem;
  border-bottom: 1px solid #e0e0e0;
  margin-bottom: 2rem;
  box-shadow: 0 2px 4px rgba(0,0,0,0.05);
}

.app-header h1 {
  margin: 0;
  font-size: 1.5rem;
  color: #2c3e50;
}

.app-main {
  padding: 0 1rem;
}

/* Global utility classes */
.btn {
  padding: 0.5rem 1rem;
  border: none;
  border-radius: 4px;
  cursor: pointer;
  font-weight: 500;
  transition: background-color 0.2s;
}

.btn-primary {
  background-color: #3498db;
  color: white;
}

.btn-primary:hover {
  background-color: #2980b9;
}

.card {
  background: white;
  border-radius: 8px;
  padding: 1.5rem;
  box-shadow: 0 2px 8px rgba(0,0,0,0.05);
  margin-bottom: 1rem;
}

.form-group {
  margin-bottom: 1rem;
}

.form-group label {
  display: block;
  margin-bottom: 0.5rem;
  font-weight: 500;
}

.form-control {
  width: 100%;
  padding: 0.75rem;
  border: 1px solid #ccc;
  border-radius: 4px;
  box-sizing: border-box;
}

.badge {
  padding: 0.25rem 0.5rem;
  border-radius: 12px;
  font-size: 0.8rem;
  font-weight: 600;
}

.status-open { background-color: #e74c3c; color: white; }
.status-in-progress { background-color: #f39c12; color: white; }
.status-resolved { background-color: #3498db; color: white; }
.status-closed { background-color: #2ecc71; color: white; }
</style>

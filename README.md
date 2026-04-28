# Ticket Management System

A full-stack Support Ticket Management System built to streamline the process of handling, tracking, and resolving employee or customer requests efficiently.

## 🛠️ Tech Stack
- **Frontend**: Vue.js 3, Vite, JavaScript
- **Backend**: Go (Golang), RESTful API Architecture
- **Database**: SQL Database (connected via the backend)

## ✨ Features
- **Ticket Creation**: Users can submit support tickets with relevant issues and details.
- **Ticket Tracking**: Real-time status updates and tracking of ticket progression (e.g., Open, In Progress, Resolved).
- **Service & Repository Pattern**: Clean backend architecture separating business logic from data access.

## 🚀 Installation & Setup

### Requirements
- [Node.js](https://nodejs.org/) & npm 
- [Go](https://go.dev/) 1.18+ 

### Backend Setup
1. Open your terminal and navigate to the `backend` directory:
   ```bash
   cd backend
   ```
2. Install the necessary Go dependencies:
   ```bash
   go mod tidy
   ```
3. Start the backend API server:
   ```bash
   go run main.go
   ```

### Frontend Setup
1. Open a new terminal and navigate to the `frontend` directory:
   ```bash
   cd frontend
   ```
2. Install the required npm dependencies:
   ```bash
   npm install
   ```
3. Start the Vite development server:
   ```bash
   npm run dev
   ```

## 🎯 Purpose
This project demonstrates a practical implementation of a full-stack application, ensuring a strong separation of concerns between the client UI and the server-side logic while achieving performant and clean code.

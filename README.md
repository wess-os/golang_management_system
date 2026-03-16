# Management System

A robust and scalable Enterprise Resource Planning (ERP) backend built with Go (Golang). This system manages inventory, order processing, and financial cash flow using Clean Architecture and secure Database Transactions.

## 🚀 Key Features

- **Authentication & Authorization:** Secure JWT-based login with Role-Based Access Control (Admin/Seller).
- **Inventory Management:** Full CRUD for products with strict stock control.
- **Transactional Checkout:** Atomic order processing. Deducts stock, registers the order, and creates a financial transaction simultaneously using PostgreSQL Row Locking (`FOR NO KEY UPDATE`) to prevent race conditions.
- **Financial Tracking:** Tracks income transactions automatically tied to orders.
- **Type-Safe Database:** No heavy ORMs. Uses raw SQL compiled into type-safe Go code via `sqlc`.

## 🛠️ Tech Stack

- **Language:** Go (Golang)
- **Router:** `go-chi/chi` (Lightweight and idiomatic)
- **Database:** PostgreSQL
- **DB Driver & Toolkit:** `pgx/v5` and `sqlc`
- **Migrations:** `golang-migrate`
- **Environment:** Docker & Docker Compose

## ⚙️ Getting Started

Follow these steps to run the project locally.

### Prerequisites
- Go 1.21 or higher
- Docker and Docker Compose
- Make (optional, but recommended for shortcuts)
- [golang-migrate](https://github.com/golang-migrate/migrate) CLI

### Installation

1. **Clone the repository:**
   ```bash
   git clone [https://github.com/wess-os/golang_management_system.git](https://github.com/wess-os/golang_management_system.git)
   cd golang_management_system

2. **Set up Environment Variables:**
   ```bash
   cp .env.example .env

3. **Start the Database:**
   ```bash
   make db-up

4. **Run Migrations:**
   ```bash
   make migrate-up

5. **Start the API:**
   ```bash
   go run cmd/api/main.go

### 📁 Project Structure (Clean Architecture)

- **cmd/api:** `Application entry point.`
- **internal/delivery/http:** `HTTP Handlers, Routers, and Middlewares.`
- **internal/usecase:** `Core business logic and rules.`
- **internal/repository:** `Database implementation, transactions (DBTX), and sqlc generated code.`
- **sql:** `SQL queries and migration files.`

### 📝 License

- This project is open-source and available under the MIT License.
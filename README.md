# CafePOS - Modern Point of Sale System

A full-stack, production-ready POS system for cafes built with **Go (Fiber)** backend and **Vue.js 3** frontend.

## Tech Stack

### Backend
- **Go 1.21+** with Fiber v2 framework
- **GORM** ORM with PostgreSQL
- **JWT** authentication with multi-role support
- **WebSocket** realtime (kitchen display, order updates)
- **Redis** for caching
- Clean architecture (Handler → Service → Repository)

### Frontend
- **Vue.js 3** with Composition API
- **Vite** build tool
- **Tailwind CSS** with custom design system
- **Pinia** state management
- **Vue Router** with auth guards
- **Axios** HTTP client
- **Lucide** icons
- Dark mode support

### Infrastructure
- **Docker** & Docker Compose
- **PostgreSQL 16**
- **Redis 7**
- **Nginx** reverse proxy

## Features

| Module | Description |
|--------|------------|
| Authentication | JWT login, multi-role (Owner, Admin, Kasir, Waiter, Kitchen) |
| Dashboard | Sales stats, active orders, quick actions |
| POS | Menu grid, cart, order types (dine-in/takeaway/delivery) |
| Kitchen Display | Realtime order queue, item-level status, fullscreen KDS |
| Table Management | Visual table map, status (available/occupied/reserved), areas |
| Menu Management | CRUD menus, categories, variants (size/temp/sugar) |
| Orders | Order list, status filtering, history |
| Inventory | Stock management, suppliers, recipes (UI ready) |
| Customers | Membership, loyalty points (UI ready) |
| Reports | Revenue, order stats, export (UI ready) |
| Settings | Cafe profile, tax config, theme toggle |
| WebSocket | Realtime kitchen updates, notifications |

## Project Structure

```
├── backend/
│   ├── config/          # App, DB, Redis configuration
│   ├── database/        # Migration & seeder
│   ├── dto/             # Request/response data transfer objects
│   ├── handler/         # HTTP handlers (controllers)
│   ├── middleware/       # Auth & role middleware
│   ├── models/          # GORM models
│   ├── repository/      # Data access layer
│   ├── routes/          # Route definitions
│   ├── service/         # Business logic layer
│   ├── utils/           # JWT, password, response helpers
│   ├── websocket/       # WebSocket hub & handler
│   ├── main.go          # Entry point
│   ├── Dockerfile
│   └── .env
├── frontend/
│   ├── src/
│   │   ├── api/         # Axios instance
│   │   ├── layouts/     # MainLayout with sidebar
│   │   ├── router/      # Vue Router with auth guards
│   │   ├── stores/      # Pinia stores (auth, order, theme)
│   │   ├── views/       # Page components
│   │   ├── App.vue
│   │   ├── main.js
│   │   └── style.css    # Tailwind + custom classes
│   ├── Dockerfile
│   ├── nginx.conf
│   └── package.json
├── nginx/
│   └── nginx.conf       # Reverse proxy config
├── docker-compose.yml
└── README.md
```

## Quick Start

### Prerequisites
- Go 1.21+
- Node.js 20+
- PostgreSQL 16
- Redis 7
- Docker & Docker Compose (optional)

### Option 1: Docker (Recommended)

```bash
# Clone and start all services
docker-compose up --build

# Access:
# Frontend: http://localhost
# Backend API: http://localhost/api/v1
# Direct backend: http://localhost:8080
```

### Option 2: Manual Setup

**Backend:**
```bash
cd backend

# Install Go dependencies
go mod tidy

# Configure environment
# Edit .env with your database credentials

# Run the server (auto-migrates & seeds)
go run main.go
```

**Frontend:**
```bash
cd frontend

# Install dependencies
npm install

# Start dev server
npm run dev
```

### Access the App
- Frontend: http://localhost:3000
- Backend API: http://localhost:8080/api/v1
- Health check: http://localhost:8080/health

## Demo Accounts

| Role | Email | Password |
|------|-------|----------|
| Owner | owner@cafepos.com | password123 |
| Admin | admin@cafepos.com | password123 |
| Kasir | kasir@cafepos.com | password123 |
| Waiter | waiter@cafepos.com | password123 |
| Kitchen | kitchen@cafepos.com | password123 |

## API Endpoints

### Auth
- `POST /api/v1/auth/login` - Login
- `POST /api/v1/auth/register` - Register (admin only)
- `GET /api/v1/auth/profile` - Get profile

### Dashboard
- `GET /api/v1/dashboard` - Dashboard stats

### Tables
- `GET /api/v1/tables` - List tables
- `POST /api/v1/tables` - Create table
- `PUT /api/v1/tables/:id` - Update table
- `PATCH /api/v1/tables/:id/status` - Update status
- `DELETE /api/v1/tables/:id` - Delete table

### Menus
- `GET /api/v1/menus` - List menus
- `GET /api/v1/menus/:id` - Get menu detail
- `POST /api/v1/menus` - Create menu
- `PUT /api/v1/menus/:id` - Update menu
- `DELETE /api/v1/menus/:id` - Delete menu

### Categories
- `GET /api/v1/categories` - List categories
- `POST /api/v1/categories` - Create category
- `PUT /api/v1/categories/:id` - Update category
- `DELETE /api/v1/categories/:id` - Delete category

### Orders
- `GET /api/v1/orders` - List orders
- `GET /api/v1/orders/active` - Active orders
- `GET /api/v1/orders/:id` - Order detail
- `POST /api/v1/orders` - Create order
- `PATCH /api/v1/orders/:id/status` - Update order status
- `PATCH /api/v1/orders/items/:id/status` - Update item status

### Payments
- `POST /api/v1/payments` - Process payment

### WebSocket
- `ws://localhost:8080/ws?channel=kitchen&user_id=xxx`

## ERD (Entity Relationship)

```
Users ──── Roles ──── Permissions
  │
Orders ──── OrderItems ──── Menus ──── Categories
  │              │              │
  │              │         MenuVariants
  │              │
Tables       Payments
  │
Customers ──── Vouchers

Suppliers ──── Inventory ──── Recipes
                   │
              StockMovements

Settings    Notifications
```

## Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| APP_NAME | CafePOS | Application name |
| APP_PORT | 8080 | Server port |
| APP_ENV | development | Environment |
| DB_HOST | localhost | PostgreSQL host |
| DB_PORT | 5432 | PostgreSQL port |
| DB_USER | postgres | Database user |
| DB_PASSWORD | postgres | Database password |
| DB_NAME | cafe_pos | Database name |
| REDIS_HOST | localhost | Redis host |
| REDIS_PORT | 6379 | Redis port |
| JWT_SECRET | (change this) | JWT signing secret |
| JWT_EXPIRY | 24h | Token expiration |

## License

MIT

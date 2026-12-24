# Restaurant Management API

A scalable, modular, and production-oriented Restaurant Management REST API built with **Golang, Echo Framework, PostgreSQL, and GORM**.

The system is designed to manage restaurant operations, including restaurant branches, menu items, dining tables, reservations, customers, orders, kitchen operations, payments, inventory, suppliers, and sales reporting.

## 🚀 Technology Stack

| Technology     | Purpose                      |
| -------------- | ---------------------------- |
| Go (Golang)    | Backend Programming Language |
| Echo v4        | REST API Framework           |
| PostgreSQL     | Relational Database          |
| GORM           | Object Relational Mapping    |
| JWT            | Authentication               |
| bcrypt         | Password Hashing             |
| UUID           | Unique Identifiers           |
| Docker         | Containerization             |
| Docker Compose | Development Environment      |
| Swagger        | API Documentation            |
| Testify        | Unit & Integration Testing   |
| golang-migrate | Database Migrations          |

## ✨ Core Features

### 1. Authentication & Authorization

- User registration and login.
- JWT-based authentication.
- Access and refresh token management.
- Secure password hashing.
- Role-Based Access Control (RBAC).
- Permission-based authorization.
- Password reset functionality.

### 2. Restaurant & Branch Management

- Create and manage restaurants.
- Multiple branch support.
- Branch-specific configurations.
- Restaurant profile management.
- Branch-level access control.

### 3. Menu Management

- Food category management.
- Menu item CRUD operations.
- Food descriptions and images.
- Menu pricing.
- Food availability management.
- Menu variants and customization.
- Search, filtering, and pagination.

### 4. Table & Reservation Management

- Dining table management.
- Table capacity and section management.
- Table availability tracking.
- Customer reservations.
- Reservation confirmation and cancellation.
- Reservation status management.

### 5. Customer Management

- Customer registration.
- Customer profiles.
- Contact information management.
- Customer order history.
- Customer activity tracking.

### 6. Order Management

- Create and manage orders.
- Dine-in, takeaway, and delivery orders.
- Multiple items per order.
- Quantity and price calculations.
- Discount and tax calculations.
- Order status management.
- Order cancellation.
- Order history.
- Transaction-based order creation.

### 7. Kitchen Management

- Kitchen order tickets.
- Real-time order status tracking.
- Food preparation workflow.
- Preparation status updates.
- Ready and served order management.

### 8. Payment & Invoice Management

- Multiple payment methods.
- Cash and online payments.
- Payment transaction tracking.
- Refund management.
- Invoice generation.
- Payment status tracking.
- Idempotent payment processing.

### 9. Inventory Management

- Ingredient management.
- Stock quantity tracking.
- Stock adjustments.
- Low-stock alerts.
- Stock movement history.
- Recipe-based ingredient consumption.
- Inventory tracking.

### 10. Supplier & Purchase Management

- Supplier management.
- Purchase order creation.
- Purchase order tracking.
- Stock receiving.
- Purchase history.

### 11. Reports & Analytics

- Dashboard statistics.
- Daily and monthly sales reports.
- Order statistics.
- Best-selling menu items.
- Payment reports.
- Inventory reports.
- Revenue analysis.

## 🏗️ Project Architecture

The application follows a modular architecture with separation of concerns.

```text
restaurant-management-api/
│
├── cmd/
│   └── api/
│       └── main.go
│
├── config/
│   └── config.go
│
├── database/
│   ├── postgres.go
│   └── migrations/
│
├── internal/
│   ├── server/
│   ├── middleware/
│   ├── common/
│   │   ├── response/
│   │   ├── errors/
│   │   ├── pagination/
│   │   └── utils/
│   │
│   ├── modules/
│   │   ├── auth/
│   │   ├── users/
│   │   ├── roles/
│   │   ├── restaurants/
│   │   ├── branches/
│   │   ├── categories/
│   │   ├── menu_items/
│   │   ├── tables/
│   │   ├── reservations/
│   │   ├── customers/
│   │   ├── orders/
│   │   ├── kitchen/
│   │   ├── payments/
│   │   ├── invoices/
│   │   ├── inventory/
│   │   ├── suppliers/
│   │   ├── purchase_orders/
│   │   └── reports/
│   │
│   └── models/
│
├── pkg/
│   ├── jwt/
│   ├── password/
│   └── logger/
│
├── docs/
├── tests/
│   ├── integration/
│   └── fixtures/
│
├── .env.example
├── .gitignore
├── Dockerfile
├── docker-compose.yml
├── Makefile
├── go.mod
├── go.sum
└── README.md
```

### Module Structure

Each feature module follows a consistent structure:

```text
orders/
├── order.model.go
├── order.dto.go
├── order.handler.go
├── order.service.go
├── order.repository.go
└── order.routes.go
```

| Layer      | Responsibility                  |
| ---------- | ------------------------------- |
| Handler    | HTTP requests and responses     |
| Service    | Business logic and validation   |
| Repository | Database operations             |
| Model      | Database entities               |
| DTO        | Request and response structures |
| Routes     | API endpoint registration       |

## 🗄️ Database Design

The system uses PostgreSQL with GORM for relational data management.

### Main Database Entities

- Users
- Roles
- Permissions
- Restaurants
- Branches
- Categories
- Menu Items
- Menu Variants
- Dining Tables
- Reservations
- Customers
- Orders
- Order Items
- Kitchen Tickets
- Payments
- Refunds
- Invoices
- Inventory Items
- Ingredients
- Stock Movements
- Suppliers
- Purchase Orders
- Recipes
- Expenses
- Audit Logs

### Database Relationships

```text
Restaurant
    |
    └── Branches
          |
          ├── Categories
          |      └── Menu Items
          |
          ├── Dining Tables
          |      └── Reservations
          |
          ├── Customers
          |
          └── Orders
                 |
                 ├── Order Items
                 ├── Kitchen Tickets
                 ├── Payments
                 └── Invoices

Inventory
    |
    ├── Ingredients
    ├── Recipes
    ├── Stock Movements
    └── Suppliers
           └── Purchase Orders
```

## 🔌 API Endpoints

Base URL:

```text
http://localhost:8080/api/v1
```

### Authentication

| Method | Endpoint         | Description          |
| ------ | ---------------- | -------------------- |
| POST   | `/auth/register` | Register user        |
| POST   | `/auth/login`    | User login           |
| POST   | `/auth/refresh`  | Refresh access token |
| POST   | `/auth/logout`   | User logout          |
| GET    | `/auth/me`       | Current user profile |

### Restaurants & Branches

| Method | Endpoint           | Description       |
| ------ | ------------------ | ----------------- |
| POST   | `/restaurants`     | Create restaurant |
| GET    | `/restaurants`     | Get restaurants   |
| GET    | `/restaurants/:id` | Get restaurant    |
| PATCH  | `/restaurants/:id` | Update restaurant |
| POST   | `/branches`        | Create branch     |
| GET    | `/branches`        | Get branches      |
| PATCH  | `/branches/:id`    | Update branch     |

### Menu Management

| Method | Endpoint          | Description      |
| ------ | ----------------- | ---------------- |
| POST   | `/categories`     | Create category  |
| GET    | `/categories`     | List categories  |
| PATCH  | `/categories/:id` | Update category  |
| DELETE | `/categories/:id` | Delete category  |
| POST   | `/menu-items`     | Create menu item |
| GET    | `/menu-items`     | List menu items  |
| GET    | `/menu-items/:id` | Get menu item    |
| PATCH  | `/menu-items/:id` | Update menu item |
| DELETE | `/menu-items/:id` | Delete menu item |

### Tables & Reservations

| Method | Endpoint                    | Description         |
| ------ | --------------------------- | ------------------- |
| POST   | `/tables`                   | Create table        |
| GET    | `/tables`                   | List tables         |
| GET    | `/tables/availability`      | Check availability  |
| POST   | `/reservations`             | Create reservation  |
| GET    | `/reservations`             | List reservations   |
| PATCH  | `/reservations/:id/confirm` | Confirm reservation |
| PATCH  | `/reservations/:id/cancel`  | Cancel reservation  |

### Orders & Kitchen

| Method | Endpoint                   | Description         |
| ------ | -------------------------- | ------------------- |
| POST   | `/orders`                  | Create order        |
| GET    | `/orders`                  | List orders         |
| GET    | `/orders/:id`              | Get order details   |
| POST   | `/orders/:id/items`        | Add order item      |
| PATCH  | `/orders/:id/confirm`      | Confirm order       |
| PATCH  | `/orders/:id/cancel`       | Cancel order        |
| GET    | `/kitchen/tickets`         | Get kitchen tickets |
| PATCH  | `/kitchen/items/:id/start` | Start preparation   |
| PATCH  | `/kitchen/items/:id/ready` | Mark item ready     |

### Payments & Inventory

| Method | Endpoint                 | Description           |
| ------ | ------------------------ | --------------------- |
| POST   | `/payments`              | Process payment       |
| GET    | `/payments`              | List payments         |
| POST   | `/payments/:id/refund`   | Refund payment        |
| GET    | `/inventory/items`       | List inventory        |
| POST   | `/inventory/items`       | Create inventory item |
| GET    | `/inventory/low-stock`   | Low-stock items       |
| POST   | `/inventory/adjustments` | Adjust stock          |
| POST   | `/suppliers`             | Create supplier       |
| POST   | `/purchase-orders`       | Create purchase order |

### Reports

| Method | Endpoint             | Description           |
| ------ | -------------------- | --------------------- |
| GET    | `/reports/dashboard` | Dashboard statistics  |
| GET    | `/reports/sales`     | Sales reports         |
| GET    | `/reports/orders`    | Order reports         |
| GET    | `/reports/products`  | Best-selling products |
| GET    | `/reports/inventory` | Inventory reports     |

_Note: This is the planned API contract. Individual endpoints become available as their modules are implemented._

## ⚙️ Installation & Setup

### Prerequisites

Make sure you have installed:

- Go 1.24+
- PostgreSQL 16+
- Git
- Docker and Docker Compose (optional)

### 1. Clone Repository

```bash
git clone https://github.com/alive1258/restaurant-management-api.git

cd restaurant-management-api
```

### 2. Install Dependencies

```bash
go mod download
```

### 3. Configure Environment Variables

Create a `.env` file:

```bash
cp .env.example .env
```

Update your database credentials and JWT secrets.

Example:

```env
APP_NAME=Restaurant Management API
APP_ENV=development
APP_PORT=8080

DATABASE_HOST=localhost
DATABASE_PORT=5432
DATABASE_USER=postgres
DATABASE_PASSWORD=your_password
DATABASE_NAME=restaurant_management
DATABASE_SSLMODE=disable

JWT_ACCESS_SECRET=your_access_secret
JWT_REFRESH_SECRET=your_refresh_secret

JWT_ACCESS_EXPIRY=15m
JWT_REFRESH_EXPIRY=168h
```

### 4. Create PostgreSQL Database

```sql
CREATE DATABASE restaurant_management;
```

### 5. Run Database Migrations

```bash
make migrate-up
```

_Configure the migration commands in the Makefile and create migration files before running this command._

### 6. Start Development Server

```bash
make run
```

The API will be available at:

```text
http://localhost:8080
```

Health check:

```text
GET http://localhost:8080/health
```

## 🐳 Docker Setup

Start the application and PostgreSQL:

```bash
docker compose up --build -d
```

Stop containers:

```bash
docker compose down
```

View logs:

```bash
docker compose logs -f api
```

## 🧪 Testing

Run all tests:

```bash
go test ./...
```

Run tests with verbose output:

```bash
go test ./... -v
```

Generate coverage report:

```bash
go test ./... -cover
```

Run static analysis:

```bash
go vet ./...
```

Format source code:

```bash
go fmt ./...
```

## 📖 API Documentation

Swagger/OpenAPI documentation is planned for interactive API exploration and testing.

Documentation endpoint:

```text
http://localhost:8080/swagger/index.html
```

## 🔐 Security Considerations

- JWT-based authentication.
- Secure password hashing.
- Role-Based Access Control.
- Restaurant and branch-level data isolation.
- Request validation.
- SQL injection protection through parameterized queries.
- Rate limiting.
- Secure environment configuration.
- Payment idempotency.
- Audit logging.
- HTTPS in production.
- Database backup and recovery strategy.

## ⚡ Engineering Best Practices

- Modular architecture.
- Separation of concerns.
- Repository and service patterns.
- Dependency injection.
- Database transactions for critical workflows.
- Server-side price calculations.
- Order item price snapshots.
- Consistent API responses.
- Centralized error handling.
- Pagination and filtering.
- Structured logging.
- Unit and integration testing.
- Version-controlled database migrations.

## 🛣️ Development Roadmap

- [x] Project architecture planning
- [ ] Project initialization
- [ ] PostgreSQL and GORM integration
- [ ] Authentication and authorization
- [ ] Restaurant and branch management
- [ ] Menu and category management
- [ ] Dining table management
- [ ] Reservation management
- [ ] Customer management
- [ ] Order management
- [ ] Kitchen management
- [ ] Payment and invoice management
- [ ] Inventory management
- [ ] Supplier and purchase management
- [ ] Reports and analytics
- [ ] Swagger documentation
- [ ] Unit and integration testing
- [ ] Docker deployment
- [ ] CI/CD pipeline

## 🎯 Project Goals

This project aims to demonstrate practical backend engineering concepts through a real-world restaurant management use case.

Key learning and engineering objectives:

- Building RESTful APIs with Golang and Echo.
- Designing relational database schemas.
- Implementing complex business workflows.
- Managing concurrent database operations.
- Implementing secure authentication and authorization.
- Writing maintainable and testable backend code.
- Building containerized applications.
- Applying production-oriented backend engineering practices.

## 👨‍💻 Author

**Zamirul Kabir**

Full-Stack Developer | Backend Engineer

- GitHub: https://github.com/alive1258
- LinkedIn: https://www.linkedin.com/in/zamirul-kabir-575a41279/
- Portfolio: https://alive1258.github.io/portfolio-zamirul-kabir

## 📄 License

This project is licensed under the MIT License. See the `LICENSE` file for details.

---

**Built with Go, Echo, PostgreSQL, and GORM.**

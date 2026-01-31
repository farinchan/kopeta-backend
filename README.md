# Kopeta POS Backend API

A RESTful API for Point of Sale (POS) System built with Go using Clean Architecture principles.

## Features

- **Multi-tenant Architecture**: Support multiple businesses with isolated outlets
- **Staff Management**: Role-based access control (Admin, Manager, Kasir)
- **Product Management**: Categories and products with decimal pricing
- **Sales Transaction**: Complete POS workflow with items, coupons, and payment processing
- **Customer Management**: Customer database with loyalty tracking
- **Coupon System**: Percentage and nominal discounts with usage limits
- **Table Management**: For restaurant/cafe outlets
- **Payment Methods**: Multiple payment options (cash, card, e-wallet, transfer)
- **Sales Reporting**: Summary, top products, daily sales analytics

## Tech Stack

- **Language**: Go 1.21+
- **Framework**: Gin (HTTP router)
- **Database**: PostgreSQL
- **Cache**: Redis (optional)
- **ORM**: GORM
- **Authentication**: JWT
- **Documentation**: Swagger/OpenAPI
- **Architecture**: Clean Architecture

## Project Structure

```
kopeta-backend/
├── cmd/
│   ├── api/           # Main application entry point
│   ├── migrate/       # Database migration tool
│   └── seed/          # Database seeder
├── config/            # Configuration management
├── database/
│   └── migrations/    # SQL migration files
├── docs/              # Swagger documentation
├── internal/
│   ├── dto/           # Data Transfer Objects
│   ├── entity/        # Domain entities
│   ├── handler/       # HTTP handlers
│   ├── middleware/    # HTTP middleware
│   ├── repository/    # Data access layer
│   ├── router/        # Route definitions
│   └── usecase/       # Business logic layer
└── pkg/
    ├── apperrors/     # Custom errors
    ├── constants/     # Application constants
    ├── database/      # Database connections
    ├── logger/        # Logging utilities
    ├── mail/          # Email utilities
    ├── response/      # API response helpers
    ├── utils/         # Helper utilities
    └── validator/     # Custom validators
```

## API Endpoints

### Authentication
- `POST /api/v1/auth/register` - Register new user
- `POST /api/v1/auth/login` - User login
- `POST /api/v1/outlet-staff/login` - Staff login

### Business
- `POST /api/v1/businesses` - Create business
- `GET /api/v1/businesses` - List businesses
- `GET /api/v1/businesses/:id` - Get business detail
- `PUT /api/v1/businesses/:id` - Update business
- `DELETE /api/v1/businesses/:id` - Delete business

### Outlets
- `POST /api/v1/outlets` - Create outlet
- `GET /api/v1/outlets` - List outlets by business
- `GET /api/v1/outlets/:id` - Get outlet detail
- `PUT /api/v1/outlets/:id` - Update outlet
- `DELETE /api/v1/outlets/:id` - Delete outlet

### Outlet Staff
- `POST /api/v1/outlet-staff` - Create staff
- `GET /api/v1/outlet-staff` - List staff by outlet
- `GET /api/v1/outlet-staff/:id` - Get staff detail
- `PUT /api/v1/outlet-staff/:id` - Update staff
- `DELETE /api/v1/outlet-staff/:id` - Delete staff

### Products
- `POST /api/v1/products` - Create product
- `GET /api/v1/products` - List products by business
- `GET /api/v1/products/search` - Search products
- `GET /api/v1/products/:id` - Get product detail
- `PUT /api/v1/products/:id` - Update product
- `DELETE /api/v1/products/:id` - Delete product

### Product Categories
- `POST /api/v1/product-categories` - Create category
- `GET /api/v1/product-categories` - List categories
- `GET /api/v1/product-categories/:id` - Get category detail
- `PUT /api/v1/product-categories/:id` - Update category
- `DELETE /api/v1/product-categories/:id` - Delete category

### Customers
- `POST /api/v1/customers` - Create customer
- `GET /api/v1/customers` - List customers
- `GET /api/v1/customers/search` - Search customers
- `GET /api/v1/customers/:id` - Get customer detail
- `PUT /api/v1/customers/:id` - Update customer
- `DELETE /api/v1/customers/:id` - Delete customer

### Sales
- `POST /api/v1/sales` - Create sale transaction
- `GET /api/v1/sales` - List sales by outlet
- `GET /api/v1/sales/summary` - Get sales summary
- `GET /api/v1/sales/:id` - Get sale detail
- `PUT /api/v1/sales/:id` - Update sale
- `POST /api/v1/sales/:id/pay` - Process payment
- `POST /api/v1/sales/:id/void` - Void sale

### Coupons
- `POST /api/v1/coupons` - Create coupon
- `GET /api/v1/coupons` - List coupons by outlet
- `GET /api/v1/coupons/active` - Get active coupons
- `POST /api/v1/coupons/validate` - Validate coupon
- `GET /api/v1/coupons/:id` - Get coupon detail
- `PUT /api/v1/coupons/:id` - Update coupon
- `DELETE /api/v1/coupons/:id` - Delete coupon

### Payment Methods
- `POST /api/v1/payment-methods` - Create payment method
- `GET /api/v1/payment-methods` - List payment methods
- `GET /api/v1/payment-methods/:id` - Get payment method detail
- `PUT /api/v1/payment-methods/:id` - Update payment method
- `DELETE /api/v1/payment-methods/:id` - Delete payment method

### Tables
- `POST /api/v1/tables` - Create table
- `GET /api/v1/tables` - List tables by outlet
- `GET /api/v1/tables/available` - Get available tables
- `GET /api/v1/tables/:id` - Get table detail
- `PUT /api/v1/tables/:id` - Update table
- `PATCH /api/v1/tables/:id/status` - Update table status
- `DELETE /api/v1/tables/:id` - Delete table

## Getting Started

### Prerequisites

- Go 1.21+
- PostgreSQL 14+
- Redis (optional)
- Make (optional, for using Makefile)

### Installation

1. Clone the repository:
```bash
git clone https://github.com/farinchan/kopeta-backend.git
cd kopeta-backend
```

2. Copy environment file:
```bash
cp .env.example .env
```

3. Configure your `.env` file with database credentials

4. Install dependencies:
```bash
go mod tidy
```

5. Run migrations:
```bash
go run cmd/migrate/main.go up
```

6. Run the application:
```bash
go run cmd/api/main.go
```

### Using Docker

```bash
docker-compose up -d
```

### Using Make

```bash
# Run development server
make run

# Build application
make build

# Run tests
make test

# Run migrations
make migrate-up
make migrate-down
```

## API Documentation

Once the server is running, access Swagger documentation at:
```
http://localhost:8080/swagger/index.html
```

## Database Schema

The POS system uses the following main entities:

- **Business**: The top-level organization
- **Outlet**: Physical store locations under a business
- **Outlet Staff**: Employees with specific roles (Admin, Manager, Kasir)
- **Product Category**: Product groupings
- **Product**: Items for sale
- **Customer**: Customer database
- **Payment Method**: Available payment options
- **Table**: Restaurant/cafe table management
- **Coupon**: Discount coupons
- **Sale**: Transaction records
- **Sale Item**: Line items in a sale
- **Sale Coupon**: Applied coupons to sales
- **Setting**: Outlet-specific configurations
- **Printer**: Receipt printer configurations

## Contributing

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## License

This project is licensed under the MIT License - see the LICENSE file for details.

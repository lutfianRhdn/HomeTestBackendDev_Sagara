# HomeTestBackendDev_Sagara

[![MIT License](https://img.shields.io/badge/License-MIT-blue.svg)](https://choosealicense.com/licenses/mit/)
[![Go](https://img.shields.io/badge/Go-1.24+-blue.svg)](https://go.dev/)
[![PostgreSQL](https://img.shields.io/badge/PostgreSQL-15-green.svg)](https://www.postgresql.org/)
[![Docker](https://img.shields.io/badge/Docker-latest-blue.svg)](https://www.docker.com/)

## Project Description
HomeTestBackendDev_Sagara is a field booking and payment management API designed to facilitate sports field reservations with integrated payment processing. This project provides a RESTful API for managing field availability, booking schedules with overlap prevention, and payment transactions through a mock payment gateway. Built with Go and following MVC architecture, it features JWT authentication, role-based access control, and comprehensive Swagger documentation.

## Table of Content

- [How to Install and Run the Project](#how-to-install-and-run-the-project)
- [API Endpoints](#api-endpoints)
- [Demo](#demo)
- [How to Use the Project](#how-to-use-the-project)
- [Credits](#credits)
- [License](#license)
- [How to Contribute to the Project](#how-to-contribute-to-the-project)

## How to Install and Run the Project
To install and run the HomeTestBackendDev_Sagara project locally, please follow these steps:

1. Clone the repository from GitHub:
```bash
git clone https://github.com/lutfianrhdn/HomeTestBackendDev_Sagara.git
```

2. Navigate to the project directory:
```bash
cd HomeTestBackendDev_Sagara
```

3. Copy example environment file to new file:
```bash
cp .env.example .env
```

4. Build and run with Docker Compose:
```bash
docker-compose up -d
```

5. Access the API at http://localhost:8080
6. Access Swagger documentation at http://localhost:8080/swagger/index.html

## API Endpoints

### Authentication
- `POST /auth/register` - Register new user
- `POST /auth/login` - Login and get JWT token

### Users (Protected)
- `GET /users/profile` - Get current user profile

### Roles (Protected, Admin only)
- `GET /roles` - List all roles
- `POST /roles` - Create new role
- `GET /roles/:id` - Get role by ID
- `PUT /roles/:id` - Update role
- `DELETE /roles/:id` - Delete role

### Fields
- `GET /fields` - List all fields (Public)
- `GET /fields/:id` - Get field by ID (Public)
- `POST /fields` - Create field (Admin only)
- `PUT /fields/:id` - Update field (Admin only)
- `DELETE /fields/:id` - Delete field (Admin only)

### Bookings (Protected)
- `GET /bookings` - List user's bookings
- `POST /bookings` - Create new booking
- `GET /bookings/:id` - Get booking details

### Payments (Protected)
- `POST /payments` - Process payment for booking

## Demo

| **Role** | **Email** | **Password** |
| :---: | :-----------: | :----------------------: |
| Admin | admin@example.com | admin123 |
| User | (register your own) | - |

## How to Use the Project

Once you have accessed the HomeTestBackendDev_Sagara API, you can perform the following actions:

### Register a new user:
```bash
curl -X POST http://localhost:8080/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "name": "John Doe",
    "email": "john@example.com",
    "password": "password123"
  }'
```

### Login to get JWT token:
```bash
curl -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "john@example.com",
    "password": "password123"
  }'
```

### Browse available fields:
```bash
curl -X GET http://localhost:8080/fields
```

### Create a booking (requires JWT token):
```bash
curl -X POST http://localhost:8080/bookings \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -d '{
    "field_id": 1,
    "start_time": "2024-03-20T10:00:00Z",
    "end_time": "2024-03-20T12:00:00Z"
  }'
```

### Process payment for booking:
```bash
curl -X POST http://localhost:8080/payments \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -d '{
    "booking_id": 1,
    "amount": 100000
  }'
```

### Admin: Create a new field:
```bash
curl -X POST http://localhost:8080/fields \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer ADMIN_JWT_TOKEN" \
  -d '{
    "name": "Football Field A",
    "type": "Football",
    "price_per_hour": 50000
  }'
```

## Credits

The HomeTestBackendDev_Sagara project was developed by [@lutfianrhdn](https://www.github.com/lutfianrhdn).

## License

This project is licensed under the MIT License.

## How to Contribute to the Project

If you would like to contribute to the HomeTestBackendDev_Sagara project, please follow these guidelines:

- Fork the repository on GitHub.
- Create a new branch for your feature or bug fix.
- Make the necessary changes and commit them.
- Push your changes to your forked repository.
- Submit a pull request detailing your changes and the problem they solve.

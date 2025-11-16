# RBAC + ReBAC Authorization System

A production-ready Go application demonstrating Role-Based Access Control (RBAC) and Relationship-Based Access Control (ReBAC) authorization patterns for healthcare patient records management.

## Table of Contents

- [Overview](#overview)
- [Architecture](#architecture)
- [Features](#features)
- [Prerequisites](#prerequisites)
- [Quick Start](#quick-start)
- [Configuration](#configuration)
- [API Documentation](#api-documentation)
- [Testing](#testing)
- [Docker Deployment](#docker-deployment)
- [Development](#development)
- [Project Structure](#project-structure)

## Overview

This application implements a hybrid authorization system that combines:
- **RBAC (Role-Based Access Control)**: Users are assigned roles (doctor, nurse, admin) with specific permissions
- **ReBAC (Relationship-Based Access Control)**: Access is granted based on relationships between users and resources
- **Hybrid Mode**: Combines both RBAC and ReBAC for flexible access control

The system is designed for healthcare scenarios where patient records need fine-grained access control based on both user roles and relationships (e.g., assigned doctor-patient relationships).

## Architecture

### Authorization Models

1. **RBAC Model**
   - Users → Roles → Permissions
   - Example: A doctor role has `record:read` and `record:write` permissions

2. **ReBAC Model**
   - Users → Relationships → Resources
   - Example: A doctor has an `assigned_to` relationship with a patient, granting access to that patient's records

3. **Hybrid Model**
   - First checks RBAC permissions
   - Falls back to ReBAC if RBAC check fails
   - Provides maximum flexibility

### Technology Stack

- **Language**: Go 1.21+
- **Web Framework**: Gin
- **Database**: MongoDB
- **Authentication**: JWT (JSON Web Tokens)
- **Password Hashing**: bcrypt

## Features

- ✅ User registration and authentication
- ✅ JWT-based token authentication
- ✅ RBAC authorization middleware
- ✅ ReBAC authorization middleware
- ✅ Hybrid RBAC+ReBAC authorization
- ✅ Patient record management
- ✅ Relationship management
- ✅ Comprehensive test suite
- ✅ Docker containerization
- ✅ Database seeding utility

## Prerequisites

- Go 1.21 or higher
- MongoDB 4.4 or higher (or use Docker)
- Make (optional, for convenience commands)

## Quick Start

### Option 1: Using Docker (Recommended)

```bash
# Clone the repository
git clone <repository-url>
cd go-rebac-rbac-mongo

# Start services with Docker Compose
docker-compose up -d

# Seed the database
docker-compose exec app go run . -seed

# The API will be available at http://localhost:4000
```

### Option 2: Local Development

```bash
# Install dependencies
go mod download

# Set environment variables (or use .env file)
export MONGO_URI="mongodb://localhost:27017"
export MONGO_DB="rebac_rbac_example"
export JWT_SECRET="your-secret-key"
export PORT="4000"

# Start MongoDB (if not running)
# macOS: brew services start mongodb-community
# Linux: sudo systemctl start mongod
# Windows: net start MongoDB

# Seed the database
go run . -seed

# Run the application
go run .
```

The API will be available at `http://localhost:4000`

## Configuration

### Environment Variables

Create a `.env` file in the root directory (see `.env.example`):

```env
# MongoDB Configuration
MONGO_URI=mongodb://localhost:27017
MONGO_DB=rebac_rbac_example

# JWT Configuration
JWT_SECRET=your-super-secret-jwt-key-change-in-production

# Server Configuration
PORT=4000
```

### Default Values

- `MONGO_URI`: `mongodb://localhost:27017`
- `MONGO_DB`: `rebac_rbac_example`
- `JWT_SECRET`: `secret` (⚠️ Change in production!)
- `PORT`: `4000`

## API Documentation

### Base URL

```
http://localhost:4000
```

### Authentication

All protected endpoints require a JWT token in the Authorization header:

```
Authorization: Bearer <your-jwt-token>
```

### Endpoints

#### 0. Root - API Information

**GET** `/`

Get API information and list of available endpoints.

**Response (200 OK):**
```json
{
  "message": "RBAC + ReBAC API",
  "version": "1.0.0",
  "endpoints": {
    "register": "POST /auth/register",
    "login": "POST /auth/login",
    "seed": "POST /seed",
    "rbac": "GET /records/rbac/:id",
    "rebac": "GET /records/rebac/:id",
    "hybrid": "GET /records/hybrid/:id",
    "health": "GET /health"
  }
}
```

---

#### 0.1. Health Check

**GET** `/health`

Check if the API is running and healthy.

**Response (200 OK):**
```json
{
  "status": "healthy",
  "service": "rbac-rebac-api"
}
```

---

#### 1. Register User

**POST** `/auth/register`

Register a new user account.

**Request Body:**
```json
{
  "email": "user@example.com",
  "password": "securepassword",
  "name": "John Doe"
}
```

**Response (200 OK):**
```json
{
  "message": "ok",
  "userId": "507f1f77bcf86cd799439011"
}
```

**Error Responses:**
- `400 Bad Request`: Invalid input or user already exists
- `500 Internal Server Error`: Server error

---

#### 2. Login

**POST** `/auth/login`

Authenticate and receive a JWT token.

**Request Body:**
```json
{
  "email": "doc@example.com",
  "password": "password"
}
```

**Response (200 OK):**
```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
}
```

**Error Responses:**
- `400 Bad Request`: Invalid input
- `401 Unauthorized`: Invalid credentials

---

#### 3. Get Record (RBAC)

**GET** `/records/rbac/:id`

Retrieve a patient record using RBAC authorization. Requires `record:read` permission.

**Headers:**
```
Authorization: Bearer <token>
```

**Path Parameters:**
- `id`: Patient record ID (MongoDB ObjectID)

**Response (200 OK):**
```json
{
  "id": "507f1f77bcf86cd799439011",
  "patientName": "Patient Paul",
  "data": "Record A",
  "owner": "507f1f77bcf86cd799439012"
}
```

**Error Responses:**
- `400 Bad Request`: Invalid ID format
- `401 Unauthorized`: Missing or invalid token
- `403 Forbidden`: User lacks required permission
- `404 Not Found`: Record not found

---

#### 4. Get Record (ReBAC)

**GET** `/records/rebac/:id`

Retrieve a patient record using ReBAC authorization. Requires an `assigned_to` relationship between the user and the record owner.

**Headers:**
```
Authorization: Bearer <token>
```

**Path Parameters:**
- `id`: Patient record ID (MongoDB ObjectID)

**Response (200 OK):**
```json
{
  "id": "507f1f77bcf86cd799439011",
  "patientName": "Patient Paul",
  "data": "Record A",
  "owner": "507f1f77bcf86cd799439012"
}
```

**Error Responses:**
- `400 Bad Request`: Invalid ID format
- `401 Unauthorized`: Missing or invalid token
- `403 Forbidden`: No relationship found
- `404 Not Found`: Record not found

---

#### 5. Get Record (Hybrid)

**GET** `/records/hybrid/:id`

Retrieve a patient record using hybrid authorization. First checks RBAC, then falls back to ReBAC if RBAC fails.

**Headers:**
```
Authorization: Bearer <token>
```

**Path Parameters:**
- `id`: Patient record ID (MongoDB ObjectID)

**Response (200 OK):**
```json
{
  "id": "507f1f77bcf86cd799439011",
  "patientName": "Patient Paul",
  "data": "Record A",
  "owner": "507f1f77bcf86cd799439012"
}
```

**Error Responses:**
- `400 Bad Request`: Invalid ID format
- `401 Unauthorized`: Missing or invalid token
- `403 Forbidden`: Both RBAC and ReBAC checks failed
- `404 Not Found`: Record not found

---

#### 6. Seed Database

**POST** `/seed`

Seed the database with sample data (permissions, roles, users, records, and relationships).

**Response (200 OK):**
```json
{
  "message": "seed started (check logs)"
}
```

**Note:** This endpoint drops all existing collections before seeding.

---

### Seeded Test Data

After running the seed command, the following test accounts are available:

| Email | Password | Role | Description |
|-------|----------|------|-------------|
| `doc@example.com` | `password` | doctor | Has `record:read` and `record:write` permissions |
| `nurse@example.com` | `password` | nurse | Has `record:read` permission only |
| `patient@example.com` | `password` | - | Patient user (no roles) |
| `outsider@example.com` | `password` | - | User with no roles or relationships |

**Relationships:**
- Doctor is `assigned_to` Patient Paul
- Two patient records are created for Patient Paul

## Testing

### Run All Tests

```bash
go test ./... -v
```

Or using Make:

```bash
make test
```

### Run Tests with Coverage

```bash
go test ./... -cover
```

Or using Make:

```bash
make test-cover
```

This will generate:
- `coverage.out` - Coverage data file
- `coverage.html` - HTML coverage report (open in browser)

### Run Specific Test Package

```bash
go test ./... -run TestRBACandReBAC -v
```

### Test Coverage

The test suite includes:
- Authentication flow tests (registration, login, invalid credentials)
- RBAC authorization tests (doctor, nurse, patient access)
- ReBAC authorization tests (relationship-based access)
- Hybrid authorization tests (RBAC + ReBAC fallback)
- Edge cases and error handling (invalid IDs, missing tokens, etc.)

## API Testing with Postman

A complete Postman collection is included in `postman_collection.json`.

### Importing the Collection

1. Open Postman
2. Click **Import** button
3. Select `postman_collection.json` file
4. The collection will be imported with all endpoints and test scenarios

### Using the Collection

1. **Set Environment Variables:**
   - `baseUrl`: `http://localhost:4000` (default)
   - `recordId`: Will be auto-populated after first successful record request

2. **Test Flow:**
   - Start by running **"Seed Database"** to populate test data
   - Login as different users (Doctor, Nurse, Patient, Outsider)
   - Test RBAC endpoints with different user tokens
   - Test ReBAC endpoints to see relationship-based access
   - Test Hybrid endpoints to see combined authorization

3. **Pre-configured Test Accounts:**
   - After seeding, use these credentials:
     - Doctor: `doc@example.com` / `password`
     - Nurse: `nurse@example.com` / `password`
     - Patient: `patient@example.com` / `password`
     - Outsider: `outsider@example.com` / `password`

4. **Automated Tests:**
   - Each request includes automated tests
   - Tokens are automatically saved to environment variables
   - Record IDs are automatically captured for subsequent requests

## Docker Deployment

### Build Docker Image

```bash
docker build -t go-rebac-rbac:latest .
```

### Run with Docker Compose

```bash
# Start all services
docker-compose up -d

# View logs
docker-compose logs -f app

# Stop services
docker-compose down

# Rebuild and restart
docker-compose up -d --build
```

### Docker Compose Services

- **app**: Go application (port 4000)
- **mongo**: MongoDB database (port 27017)

### Environment Variables in Docker

Environment variables can be set in `docker-compose.yml` or via a `.env` file.

## Development

### Project Structure

```
.
├── cmd/
│   └── seed/
│       └── main.go          # CLI seed command
├── auth.go                  # Authentication utilities
├── db.go                    # Database connection
├── handlers.go              # HTTP request handlers
├── main.go                  # Application entry point
├── middleware.go            # RBAC/ReBAC middleware
├── middleware_test.go       # Middleware tests
├── models.go                # Data models
├── seed.go                  # Database seeding logic
├── Dockerfile              # Docker image definition
├── docker-compose.yml      # Docker Compose configuration
├── go.mod                  # Go module dependencies
├── go.sum                  # Go module checksums
└── README.md               # This file
```

### Adding New Endpoints

1. Define handler function in `handlers.go`
2. Add route in `main.go`
3. Apply appropriate middleware (`RequireAuth()`, `RBAC()`, `ReBACResource()`)
4. Add tests in `*_test.go` files

### Adding New Permissions

1. Add permission to seed data in `seed.go`
2. Assign permission to roles as needed
3. Use permission name in `RBAC()` middleware

### Code Style

- Follow Go standard formatting (`gofmt`)
- Use meaningful variable names
- Add comments for exported functions
- Keep functions focused and small

## Security Considerations

⚠️ **Production Checklist:**

- [ ] Change `JWT_SECRET` to a strong, random value
- [ ] Use environment variables for all secrets
- [ ] Enable MongoDB authentication
- [ ] Use HTTPS in production
- [ ] Implement rate limiting
- [ ] Add request validation
- [ ] Set up proper logging and monitoring
- [ ] Review and audit permissions regularly
- [ ] Implement token refresh mechanism
- [ ] Add CORS configuration if needed

## Troubleshooting

### MongoDB Connection Issues

```bash
# Check if MongoDB is running
mongosh --eval "db.adminCommand('ping')"

# Check connection string
echo $MONGO_URI
```

### Port Already in Use

```bash
# Find process using port 4000
lsof -i :4000

# Kill the process
kill -9 <PID>
```

### Database Not Seeded

```bash
# Manually run seed
go run . -seed

# Or via API
curl -X POST http://localhost:4000/seed
```

## License

This project is provided as-is for educational and demonstration purposes.

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests
5. Submit a pull request

## Support

For issues and questions, please open an issue on the repository.

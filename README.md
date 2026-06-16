# User DOB API

A RESTful API built with GoFiber for managing user records. The application stores a user's name and date of birth in PostgreSQL and calculates age dynamically at runtime instead of storing it in the database.

## Features

* Create, retrieve, update, and delete users
* Dynamic age calculation using Go's `time` package
* PostgreSQL database integration
* SQLC for type-safe database queries
* Request validation using `go-playground/validator`
* Structured logging with Uber Zap
* Swagger API documentation
* Request ID and request logging middleware

## Tech Stack

* Go
* GoFiber
* PostgreSQL
* SQLC
* Uber Zap
* go-playground/validator
* Docker

## Project Structure

```text
cmd/server/main.go
config/
db/
├── migrations/
├── query/
└── sqlc/
internal/
├── handler/
├── service/
├── repository/
├── models/
├── routes/
├── middleware/
└── logger/
```

## Getting Started

### 1. Start PostgreSQL

```bash
docker compose up -d
```

### 2. Run Database Migration

```bash
psql "postgres://postgres:postgres@localhost:5433/users_db?sslmode=disable" -f db/migrations/001_create_users.sql
```

### 3. Run the Application

```bash
go mod tidy
go run ./cmd/server
```

The API will be available at:

```text
http://localhost:8080
```

### Swagger Documentation

```text
http://localhost:8080/swagger/index.html
```

## API Endpoints

| Method | Endpoint    | Description             |
| ------ | ----------- | ----------------------- |
| POST   | /users      | Create a new user       |
| GET    | /users      | Retrieve all users      |
| GET    | /users/{id} | Retrieve a user by ID   |
| PUT    | /users/{id} | Update an existing user |
| DELETE | /users/{id} | Delete a user           |

## Example

### Create User

```json
{
  "name": "humer ali",
  "dob": "1990-05-10"
}
```

### Response

```json
{
  "id": 1,
  "name": "humer ali",
  "dob": "2004-05-10"
}
```

### Get User

```json
{
  "id": 1,
  "name": "humer ali",
  "dob": "2004-05-10",
  "age": 22
}
```

## Running Tests

```bash
go test ./...
```

## Design Decision

The database stores only the user's date of birth. Age is calculated dynamically in the service layer whenever user information is requested. This ensures that age remains accurate over time and avoids storing derived data in the database.

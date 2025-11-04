# Simple CRUD API

A simple RESTful API built with Go and Gorilla Mux for managing users. This project demonstrates basic CRUD operations with an in-memory data store.

## Features

- **GET** `/` - Welcome endpoint
- **GET** `/users` - Retrieve all users
- **POST** `/users` - Create a new user

## Prerequisites

- Go 1.25.0 or higher
- Git

## Installation

1. Clone the repository:
```bash
git clone https://github.com/SarahAyuNanda/simple-crud.git
cd simple-crud
```

2. Install dependencies:
```bash
go mod download
```

## Running the Application

### Local Development

Run the application directly:
```bash
go run main.go
```

The server will start on `http://localhost:8080`

### Build and Run

Build the application:
```bash
go build -o simple-crud main.go
```

Run the binary:
```bash
./simple-crud
```

## API Endpoints

### GET `/`
Welcome endpoint that returns a welcome message.

**Response:**
```
Welcome to the User Management API
```

### GET `/users`
Retrieve all users.

**Response:**
```json
[
  {
    "id": 1,
    "username": "sarahayunanda",
    "email": "sarahayunanda@gmail.com",
    "name": "Sarah Ayu Nanda",
    "phone": "081234567890"
  },
  {
    "id": 2,
    "username": "dandunadinugroho",
    "email": "dandunadinugroho@gmail.com",
    "name": "Dandun Adi Nugroho",
    "phone": "081234567890"
  }
]
```

### POST `/users`
Create a new user.

**Request Body:**
```json
{
  "username": "newuser",
  "email": "newuser@example.com",
  "name": "New User",
  "phone": "081234567890"
}
```

**Response:**
```json
{
  "id": 5,
  "username": "newuser",
  "email": "newuser@example.com",
  "name": "New User",
  "phone": "081234567890"
}
```

**Note:** The `id` field is automatically generated and does not need to be provided in the request.

## User Model

```go
type User struct {
    ID       int    `json:"id"`
    Username string `json:"username"`
    Email    string `json:"email"`
    Name     string `json:"name"`
    Phone    string `json:"phone"`
}
```

## Project Structure

```
simple-crud/
├── main.go          # Main application file
├── go.mod           # Go module dependencies
├── go.sum           # Go module checksums
└── README.md        # Project documentation
```

## Dependencies

- [Gorilla Mux](https://github.com/gorilla/mux) - HTTP router and URL matcher

## Notes

- This application uses in-memory storage. All data will be lost when the server restarts.
- The API runs on port 8080 by default.

## License

This project is open source and available for personal use.

## Author

Sarah Ayu Nanda


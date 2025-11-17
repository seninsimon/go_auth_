# Go JWT Auth with Cookies

This is a simple Go project demonstrating JWT-based authentication using cookies with a PostgreSQL database.

## Features

- User registration and login
- JWT generation and validation
- Storing JWTs in secure HTTP-only cookies
- Protected routes
- Password hashing with bcrypt

## Dependencies

This project uses the following main packages:

- [github.com/gofiber/fiber/v2](https://github.com/gofiber/fiber/v2): Express-inspired web framework for Go.
- [github.com/golang-jwt/jwt](https://github.com/golang-jwt/jwt): A Go implementation of JSON Web Tokens (JWT).
- [golang.org/x/crypto](https://pkg.go.dev/golang.org/x/crypto/bcrypt): For hashing passwords.
- [gorm.io/gorm](https://gorm.io/): The fantastic ORM library for Go.
- [gorm.io/driver/postgres](https://gorm.io/docs/connecting_to_the_database.html): PostgreSQL driver for GORM.

## Getting Started

### Prerequisites

- [Go](https://golang.org/dl/) (version 1.22 or later)
- [PostgreSQL](https://www.postgresql.org/download/)

### Installation

1.  **Clone the repository:**

    ```bash
    git clone <your-repo-url>
    cd go_auth
    ```

2.  **Install dependencies:**

    The dependencies are listed in the `go.mod` file. They will be automatically downloaded when you run the application. You can also explicitly install them:

    ```bash
    go mod tidy
    ```

3.  **Configure your environment:**

    You will need to set up a PostgreSQL database and configure the connection details in the application. (Note: The current implementation might have hardcoded connection strings, which should be externalized to environment variables in a production environment).

### Usage

1.  **Run the application:**

    ```bash
    go run main.go
    ```

    The server will start, and you can access the API endpoints.

2.  **Build the application:**

    ```bash
    go build
    ```

    This will create an executable file.

## Project Structure

```
.
├── .air.toml        # Configuration for live-reloading with air
├── go.mod           # Go module definition
├── go.sum           # Go module checksums
├── main.go          # Application entry point
├── config           # Configuration files (if any)
├── controllers
│   └── auth_controller.go # Handles authentication logic
├── database
│   └── dbconn.go      # Database connection setup
├── models
│   └── models.go      # GORM database models
└── routes
    └── auth_route.go    # Defines authentication routes
```

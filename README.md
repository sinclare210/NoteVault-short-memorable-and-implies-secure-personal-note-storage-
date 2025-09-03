# NoteVault

A simple, secure, and personal note storage REST API built with Go, Gin, GORM, and SQLite.  
NoteVault allows users to sign up, log in, and manage their notes securely using JWT authentication.

---

## 📥 Download This README

[Download README.md](https://raw.githubusercontent.com/sinclare210/NoteVault-short-memorable-and-implies-secure-personal-note-storage/main/README.md)

---

## Features

- **User Authentication:** Sign up and log in with hashed passwords and JWT-based authentication.
- **CRUD Notes:** Create, read, update, and delete personal notes.
- **Authorization:** Only authenticated users can manage their own notes.
- **SQLite Database:** Lightweight and easy to set up for development and testing.

---

## Tech Stack

- [Go](https://golang.org/)
- [Gin Web Framework](https://github.com/gin-gonic/gin)
- [GORM ORM](https://gorm.io/)
- [SQLite](https://www.sqlite.org/index.html)
- [JWT (golang-jwt)](https://github.com/golang-jwt/jwt)

---

## Getting Started

### Prerequisites

- Go 1.24+
- Git

### Installation

1. **Clone the repository:**
   ```sh
   git clone https://github.com/sinclare210/NoteVault-short-memorable-and-implies-secure-personal-note-storage.git
   cd NoteVault-short-memorable-and-implies-secure-personal-note-storage
   ```

2. **Install dependencies:**
   ```sh
   go mod tidy
   ```

3. **Run the application:**
   ```sh
   go run main.go
   ```

   The server will start on `http://localhost:8080`.

---

## API Endpoints

### Authentication

- **Sign Up**
  ```
  POST /signup
  {
    "Name": "Your Name",
    "Email": "your@email.com",
    "Password": "yourpassword"
  }
  ```

- **Login**
  ```
  POST /login
  {
    "Email": "your@email.com",
    "Password": "yourpassword"
  }
  ```
  Returns a JWT token.

---

### Notes (Authenticated)

All note endpoints require the `Authorization` header with your JWT token.

- **Create Note**
  ```
  POST /note
  Headers: Authorization: <token>
  {
    "Title": "Note Title",
    "Content": "Note content"
  }
  ```

- **Get All Notes**
  ```
  GET /note
  Headers: Authorization: <token>
  ```

- **Update Note**
  ```
  PUT /note/:id
  Headers: Authorization: <token>
  {
    "Title": "Updated Title",
    "Content": "Updated content"
  }
  ```

- **Delete Note**
  ```
  DELETE /note/:id
  Headers: Authorization: <token>
  ```

---

## Project Structure

```
.
├── auth/         # Authentication middleware
├── db/           # Database initialization
├── models/       # GORM models (User, Note)
├── routes/       # HTTP route handlers
├── services/     # Business logic
├── utils/        # Utility functions (hashing, JWT)
├── main.go       # Entry point
```

---

## Example Requests

See the `request/` folder for sample `.http` files to test endpoints with VS Code REST Client.

---

## License

MIT

---

## Author

[sinclare210](https://github.com/sinclare210)

---

**Happy Note Taking!**

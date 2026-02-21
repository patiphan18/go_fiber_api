# go_fiber_api

REST API สำหรับระบบ Authentication (Register / Login / Profile)  
พัฒนาด้วย Go, Fiber, MongoDB และ JWT

---

## Tech Stack

- Go
- Fiber
- MongoDB
- JWT
- godotenv

---

## 📁 Project Structure
.
├── cmd/
│ └── server/
│ └── main.go
├── config/
│ ├── config.go
│ └── env.go
├── handler/
│ └── auth_handler.go
├── middleware/
│ ├── jwt.go
│ └── user.go
├── model/
│ └── user.go
├── repository/
│ └── user_repository.go
├── service/
│ └── auth_service.go
├── .env
├── .gitignore
├── go.mod
├── go.sum
└── README.md

## Run Project
go mod tidy
go run cmd/server/main.go

# Task Manager API 🗂️

A production-style REST API built in **Golang** with role-based access control, JWT authentication, and a clean layered architecture.

---

## 🚀 Tech Stack

| Layer | Technology |
|---|---|
| Language | Go (Golang) |
| Framework | Gin |
| Database | PostgreSQL |
| Query Generation | SQLC |
| Authentication | JWT (JSON Web Tokens) |
| Password Hashing | bcrypt |
| Hot Reload | Air |
| API Docs | Swagger |

---

## ✨ Features

### 🔐 Authentication & Authorization
- JWT-based login — token contains `user_id` and `role`
- Custom middleware validates token before every protected route
- Passwords securely hashed using **bcrypt**

### 👥 Role-Based Access Control (RBAC)

| Action                    | Admin | User |
|---|:---:|:---:|
| Register / Login           | ✅   | ✅ |
| Create Task                | ✅   | ❌ |
| Assign Task to User        | ✅   | ❌ |
| View All Tasks (paginated) | ✅   | ❌ |
| View Task by ID            | ✅   | ✅ |
| Update All Task Fields     | ✅   | ❌ |
| Update Status & priority   | ✅   | ✅ |
| Delete Task                | ✅   | ❌ |

### 🏆 Team Points System
- Every user belongs to a team
- When a user marks a task as **`completed`**, their team automatically earns **5 points**
- Team points are tracked in real time via the `teams.team_point` column
- Points are only awarded **once** — if the task is already completed, no duplicate points are added
- This logic is handled entirely in the **service layer** — keeping business rules clean and separate from the handler

### 🔄 Database Transactions
The update task flow uses a **pgx transaction** to guarantee data consistency:

```
BEGIN transaction
  |
  |-- Fetch current task state
  |-- Validate user role & ownership
  |-- Update task (status, priority, fields)
  |-- If status = completed (and wasn't before):
  |     +-- Add 5 points to user's team
  |
COMMIT   <-- all steps succeed
ROLLBACK <-- any step fails, nothing is saved
```

This ensures task updates and team points always stay in sync — if either operation fails, both are rolled back. Implemented using `pgxpool`, `pool.Begin()`, `q.WithTx()`, and `defer transaction.Rollback()`.

---

## 📁 Project Structure

```
task-manager-api/
├── conn/           # Database connection setup
├── db/             # SQLC generated query files
├── handlers/       # HTTP request & response handling
├── middleware/     # JWT authentication middleware
├── models/         # Request & response models
├── routers/        # Route definitions (Gin)
├── services/       # Business logic & authorization
├── utils/          # JWT generation, password hashing, helpers
├── main.go         # Entry point
├── sqlc.yaml       # SQLC configuration
├── swagger.yaml    # API documentation
└── .air.toml       # Air hot reload config
```

---

## 🏗️ Architecture

```
Client Request
      |
      v
  Middleware  ---  JWT Validation
      |
      v
   Handler   ---  Parse & validate input
      |
      v
   Service   ---  Business logic + RBAC
      |          |
      |          +-- If status = completed -> update team_point
      |
      v
 Repository  ---  SQLC + PostgreSQL
```

---

## 📌 API Endpoints

### 🔓 Auth

| Method | Endpoint | Access | Description |
|---|---|---|---|
| POST | `/auth/signup` | Admin only | Register a new user (only admin can create users) |
| POST | `/auth/login` | Public | Login and receive JWT token |

### 📋 Tasks

| Method | Endpoint | Access | Description |
|---|---|---|---|
| POST | `/tasks` | Admin only | Create a new task |
| GET | `/tasks?page=1&limit=10` | Admin only | Get all tasks with pagination |
| GET | `/tasks/:id` | Admin + User | View any task by ID |
| PUT | `/tasks/:id` | Admin + User | Update task — Admin can update all fields; User can only update status & priority |
| DELETE | `/tasks/:id` | Admin only | Delete a task |

---

## 📦 Task Model

```json
{
  "taskId": 1,
  "createdBy": 1,
  "assignedTo": 5,
  "title": "Fix login issue",
  "description": "JWT refresh token bug",
  "status": "pending",
  "priority": "high",
  "dueDate": "2026-05-25T10:00:00Z",
  "createdAt": "2026-05-20T09:30:00Z",
  "updatedAt": "2026-05-21T11:00:00Z"
}
```

**Status values:** `pending` · `in_progress` · `completed`

**Priority values:** `low` · `medium` · `high`

---

## ⚙️ Local Setup

### Prerequisites
- Go 1.26+ (see `go.mod`)
- PostgreSQL
- [SQLC](https://sqlc.dev/) — `go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest`
- [Air](https://github.com/air-verse/air) — `go install github.com/air-verse/air@latest`

### 1. Clone the repository
```bash
git clone https://github.com/v-ajithkumar/task-manager-api.git
cd task-manager-api
git checkout backend
```

### 2. Set up environment variables

Create a `.env` file in the root directory:
```env
DB_HOST=localhost
DB_PORT=5432
DB_USER=your_postgres_user
DB_PASSWORD=your_postgres_password
DB_NAME=taskmanager
JWT_SECRET=your_jwt_secret_key
```

### 3. Set up the database
```bash
# Create the database in PostgreSQL
createdb taskmanager
```

### 4. Install dependencies
```bash
go mod tidy
```

### 5. Run the server
```bash
# With hot reload (recommended)
air

# Or directly
go run main.go
```

Server runs at `http://localhost:8080`

---

## 🔑 Authentication Flow

1. An admin creates a user via `POST /auth/signup` (requires an admin JWT)
2. Login via `POST /auth/login` — copy the JWT token from the response
3. Add the token to the `Authorization` header for all protected routes:

```
Authorization: Bearer <your_token>
```

---

## 🧪 Example Requests

### Sign up (admin only)
```json
POST /auth/signup
{
  "name": "John Doe",
  "email": "john@gmail.com",
  "password": "secret123",
  "role": "user",
  "phoneNumber": "9876543210",
  "dateOfBirth": "2000-05-10"
}
```

### Login
```json
POST /auth/login
{
  "email": "john@gmail.com",
  "password": "secret123"
}
```

### Create Task (Admin only)
```json
POST /tasks
Authorization: Bearer <admin_token>

{
  "assignedTo": 5,
  "title": "Fix login issue",
  "description": "JWT refresh token bug",
  "status": "pending",
  "priority": "high",
  "dueDate": "2026-08-11T17:30:00+05:30"
}
```

---

## 📖 API Documentation

Full API documentation is available in [`swagger.yaml`](./swagger.yaml).

Import it into [Swagger Editor](https://editor.swagger.io/) to explore all endpoints, request bodies, and response schemas interactively.


---

## 🗄️ Database Schema

> Schema designed using [dbdiagram.io](https://dbdiagram.io/d/TASK-MANAGER-69f895aeddb9320fdccbf2ef)

### Tables

#### `roles`
| Column | Type | Constraints |
|---|---|---|
| role_id | smallserial | Primary Key, Auto Increment |
| role_name | varchar(25) | Unique, Not Null |

#### `teams`
| Column | Type | Constraints |
|---|---|---|
| team_id | smallserial | Primary Key, Auto Increment |
| team_name | varchar(50) | Not Null |
| team_point | smallint | Default: 0 |

#### `users`
| Column | Type | Constraints |
|---|---|---|
| user_id | smallserial | Primary Key, Auto Increment |
| role_id | smallint | Not Null, FK -> roles.role_id |
| team_id | smallint | FK -> teams.team_id |
| name | varchar(100) | Not Null |
| email | varchar(100) | Unique, Not Null |
| password_hash | text | Not Null |
| phone_number | varchar(15) | — |
| date_of_birth | date | — |
| created_at | timestamp | Default: now() |

#### `tasks`
| Column | Type | Constraints |
|---|---|---|
| task_id | smallserial | Primary Key, Auto Increment |
| created_by | smallint | Not Null, FK -> users.user_id |
| assigned_to | smallint | Not Null, FK -> users.user_id |
| title | varchar(50) | Not Null |
| description | text | — |
| status | varchar(25) | pending · in_progress · completed |
| priority | varchar(25) | low · medium · high |
| due_date | timestamp | — |
| created_at | timestamp | Default: now() |
| updated_at | timestamp | — |
| deleted_at | timestamp | — |

### Relationships

```
roles  --< users   (one role -> many users)
teams  --< users   (one team -> many users)
users  --< tasks   (user as creator -> many tasks)
users  --< tasks   (user as assignee -> many tasks)
```

---

## 👨‍💻 Author

**Ajith Kumar V**
- LinkedIn: [linkedin.com/in/ajithcodes](https://linkedin.com/in/ajithcodes)
- GitHub: [github.com/v-ajithkumar](https://github.com/v-ajithkumar)

---

## 📄 License

This project is open source and available under the [MIT License](LICENSE).

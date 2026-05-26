package models

// type UserTable struct {
// 	UserID       int       `json:"userId"`
// 	Name         string    `json:"name"`
// 	Email        string    `json:"email"`
// 	PasswordHash string    `json:"passwordHash"`
// 	Phone        int       `json:"phone"`
// 	DOB          time.Time `json:"dob"`
// 	CreatedAt    time.Time `json:"createdAt"`
// }

// type RolesTable struct {
// 	RoleID   int    `json:"roleId"`
// 	RoleName string `json:"roleName"`
// }

// type TaskTable struct {
// 	TaskID      int       `json:"taskId"`
// 	UserID      int       `json:"userId"`
// 	Title       string    `json:"title"`
// 	Description string    `json:"description"`
// 	Status      string    `json:"status"`
// 	Priority    string    `json:"priority"`
// 	DueDate     time.Time `json:"dueDate"`
// 	CreatedAt   time.Time `json:"createdAt"`
// 	UpdatedAt   time.Time `json:"updatedAt"`
// 	DeletedAt   time.Time `json:"deletedAt"`
// }

// RegisterUser request
type User struct {
	Role        string `json:"role" binding:"required"`
	TeamID      string `json:"team_id" binding:"required"`
	Name        string `json:"name" binding:"required"`
	Email       string `json:"email" binding:"required"`
	Password    string `json:"password" binding:"required"`
	PhoneNumber string `json:"phoneNumber" binding:"required,max=13"`
	DateOfBirth string `json:"dateOfBirth" binding:"required"`
}

// loginUser request
type Login struct {
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type TaskStatus string

const (
	InProgress TaskStatus = "in_progress"
	Pending    TaskStatus = "pending"
	Completed  TaskStatus = "completed"
)

type TaskPriority string

const (
	Low    TaskPriority = "low"
	Medium TaskPriority = "medium"
	High   TaskPriority = "high"
)

// Create Task
type Tasks struct {
	Title       string       `json:"title"`
	Description string       `json:"description"`
	Status      TaskStatus   `json:"status" binding:"required"`   // Note: add enums here
	Priority    TaskPriority `json:"priority" binding:"required"` // Note: add enums here
	DueDate     string       `json:"dueDate"`                     // Note: check why timestamp type is not supported
	AssignedTo  string       `json:"assignedTo"`
}

// Update Task
type UpdateTask struct {
	Title       string       `json:"title" binding:"required"`
	Description string       `json:"description" binding:"required"`
	Status      TaskStatus   `json:"status" binding:"required"`   // Note: add enums here
	Priority    TaskPriority `json:"priority" binding:"required"` // Note: add enums here
	DueDate     string       `json:"dueDate" binding:"required"`
}

// Response Models
type SucessResponse struct {
	Code    int         `json:"code" binding:"required"`
	Message string      `json:"message" binding:"required"`
	Data    interface{} `json:"data" binding:"required"`
}
type ErrorResponse struct {
	Code    int    `json:"code" binding:"required"`
	Message string `json:"message" binding:"required"`
}

// query Sqlc
// type Querysqlc struct {
// 	QuerySqlc *sqlc.Queries
// }

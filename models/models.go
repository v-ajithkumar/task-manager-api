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

type Status string

const (
	InProgress Status = "in_progress"
	Pending    Status = "pending"
	Completed  Status = "completed"
)

type Priority string

const (
	Low    Priority = "low"
	Medium Priority = "medium"
	High   Priority = "high"
)

// Create Task
type Tasks struct {
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Status      Status   `json:"status" binding:"required"`   
	Priority    Priority `json:"priority" binding:"required"` 
	DueDate     string   `json:"dueDate"`                     // Note: check why timestamp type is not supported
	AssignedTo  string   `json:"assignedTo"`
}

// Update Task
type UpdateTask struct {
	Title       string   `json:"title" binding:"required"`
	Description string   `json:"description" binding:"required"`
	Status      Status   `json:"status" binding:"required"`   
	Priority    Priority `json:"priority" binding:"required"` 
	DueDate     string   `json:"dueDate" binding:"required"`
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

package models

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
	DueDate     string   `json:"dueDate"`                    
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

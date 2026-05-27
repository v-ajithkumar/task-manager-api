package services

import (
	"context"
	"errors"
	"taskmanager/db/sqlc"
	"taskmanager/models"
	"taskmanager/utils"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

// func NewService(queries *sqlc.Queries) *models.Querysqlc {
// 	return &models.Querysqlc{
// 		QuerySqlc: queries,
// 	}
// }

func IsValidEmail(user *models.User) error {
	res := utils.ValidateEmail(user.Email)
	if !res {
		return errors.New("invalid email format")
	}
	return nil
}

func UserExits(user *models.User, q *sqlc.Queries, ctx context.Context) (bool, error) {

	_, err := q.GetUserByEmailAndPhone(ctx, sqlc.GetUserByEmailAndPhoneParams{
		Email:       user.Email,
		PhoneNumber: user.PhoneNumber,
	})
	if err != nil {
		//no rows found
		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil
		}
		//db conncection failure or db failure
		return false, err
	}
	return true, nil
}

func InsertUser(ctx context.Context, q *sqlc.Queries, user *models.User) (sqlc.User, error) {

	//change date type into pgtype.Date to use in the func CreateUser
	t, err := time.Parse("2006-01-02", user.DateOfBirth)
	if err != nil {
		return sqlc.User{}, err
	}
	dateOfBirth := pgtype.Date{
		Time:  t,
		Valid: true,
	}

	//change password of string to hash
	hashPassword, err := utils.HashPasswordGenerate(user.Password)

	var role int16
	if user.Role == "user" {
		role = 2
	}
	if user.Role == "admin" {
		role = 1
	}

	if user.Role != "user" && user.Role != "admin" {
		return sqlc.User{}, errors.New("invalid role")
	}

	teamId, err := utils.StringtoPgtypeInt2(user.TeamID)
	if err != nil {
		return sqlc.User{}, err
	}

	dbUser, err := q.CreateUser(ctx, sqlc.CreateUserParams{
		RoleID:       role,
		TeamID:       teamId,
		Name:         user.Name,
		Email:        user.Email,
		PasswordHash: hashPassword,
		PhoneNumber:  user.PhoneNumber,
		DateOfBirth:  dateOfBirth,
	})
	if err != nil {
		return sqlc.User{}, err
	}
	return dbUser, nil
}

func CheckPasswordInDb(ctx context.Context, q *sqlc.Queries, login *models.Login) (bool, error) {

	dbPassword, err := q.GetPasswordByEmail(ctx, login.Email)
	if err != nil {
		return false, err
	}

	exists := utils.CheckPassword(dbPassword, login.Password)
	if exists != nil {
		return false, exists
	}

	return true, nil
}

func GetJwtToken(ctx context.Context, user sqlc.GetUserDataByEmailRow) (string, error) {

	jwtToken, err := utils.GenerateJwtToken(user.UserID, user.RoleName, user.Email)
	if err != nil {
		return "", err
	}

	return jwtToken, nil

}

func GetUserDetails(ctx context.Context, q *sqlc.Queries, login *models.Login) (sqlc.GetUserDataByEmailRow, error) {
	UserDetails, err := q.GetUserDataByEmail(ctx, login.Email)
	if err != nil {
		return sqlc.GetUserDataByEmailRow{}, err
	}

	return UserDetails, nil
}

func InsertTask(ctx context.Context, q sqlc.Queries, tasks *models.Tasks, userId int16, userRole string) (sqlc.Task, error) {

	assignedTo, IdErr := utils.StringToInt16(tasks.AssignedTo)
	if IdErr != nil {
		return sqlc.Task{}, IdErr
	}

	var dbTask sqlc.Task
	var errors error

	var status sqlc.Status
	switch {
	case tasks.Status == models.InProgress:
		status = sqlc.StatusInProgress
	case tasks.Status == models.Pending:
		status = sqlc.StatusPending
	case tasks.Status == models.Completed:
		status = sqlc.StatusPending
	}
	var priority sqlc.Priority
	switch {
	case tasks.Priority == models.High:
		priority = sqlc.PriorityHigh
	case tasks.Priority == models.Medium:
		priority = sqlc.PriorityMedium
	case tasks.Priority == models.Low:
		priority = sqlc.PriorityLow
	}

	if userRole == "admin" {
		dbTask, errors = q.CreateTask(ctx, sqlc.CreateTaskParams{
			CreatedBy:   userId,
			Title:       tasks.Title,
			Description: utils.PgtypeText(tasks.Description),
			Status: sqlc.NullStatus{
				Status: status,
				Valid:  true,
			},
			Priority: sqlc.NullPriority{
				Priority: priority,
				Valid:    true,
			},
			DueDate:    utils.PgtypeTimestamp(tasks.DueDate),
			AssignedTo: assignedTo,
		})
		// fmt.Println(errors.Error())
		if errors != nil {
			return sqlc.Task{}, errors
		}

	}
	return dbTask, nil
}

func UpdateTask(ctx context.Context, UpdateTask *models.Tasks, q *sqlc.Queries, userRole string, taskId int16, pool *pgxpool.Pool, userId int16) (sqlc.Task, error) {

	transaction, transactionErr := pool.Begin(ctx)
	if transactionErr != nil {
		return sqlc.Task{}, transactionErr
	}
	defer transaction.Rollback(ctx)

	qtx := q.WithTx(transaction)

	var UpdatedDbTask sqlc.Task
	var err error

	dbTaskFetched, error := FetchTask(ctx, qtx, taskId)
	if error != nil {
		return sqlc.Task{}, error
	}
	var status sqlc.Status
	switch {
	case UpdateTask.Status == models.InProgress:
		status = sqlc.StatusInProgress
	case UpdateTask.Status == models.Pending:
		status = sqlc.StatusPending
	case UpdateTask.Status == models.Completed:
		status = sqlc.StatusPending
	}

	var priority sqlc.Priority
	switch {
	case UpdateTask.Priority == models.High:
		priority = sqlc.PriorityHigh
	case UpdateTask.Priority == models.Medium:
		priority = sqlc.PriorityMedium
	case UpdateTask.Priority == models.Low:
		priority = sqlc.PriorityLow
	}
	if userRole == "user" {
		if userId == dbTaskFetched.AssignedTo {
			UpdatedDbTask, err = qtx.UpdateTask(ctx, sqlc.UpdateTaskParams{
				TaskID:      taskId,
				Title:       dbTaskFetched.Title,
				Description: dbTaskFetched.Description,
				Status: sqlc.NullStatus{
					Status: status,
					Valid:  true,
				},
				Priority: sqlc.NullPriority{
					Priority: priority,
					Valid:    true,
				},
				DueDate: dbTaskFetched.DueDate,
			})
			if err != nil {
				return sqlc.Task{}, err
			}
		} else {
			return sqlc.Task{}, errors.New("users are only allowed to update only their task")
		}
	}

	if userRole == "admin" {
		UpdatedDbTask, err = qtx.UpdateTask(ctx, sqlc.UpdateTaskParams{
			TaskID:      taskId,
			Title:       UpdateTask.Title,
			Description: utils.PgtypeText(UpdateTask.Description),
			Status: sqlc.NullStatus{
				Status: status,
				Valid:  true,
			},
			Priority: sqlc.NullPriority{
				Priority: priority,
				Valid:    true,
			},
			DueDate: utils.PgtypeTimestamp(UpdateTask.DueDate),
		})
		if err != nil {
			return sqlc.Task{}, err
		}
	}
	points, err := utils.StringtoPgtypeInt2("5")
	if err != nil {
		return sqlc.Task{}, err
	}

	UserDB, UserFectchErr := qtx.GetUserByUserID(ctx, userId)
	if UserFectchErr != nil {
		return sqlc.Task{}, UserFectchErr
	}

	var UpdatePointStatus sqlc.NullStatus = sqlc.NullStatus{Status: sqlc.StatusCompleted}

	if UpdatedDbTask.Status == UpdatePointStatus && dbTaskFetched.Status != UpdatePointStatus {

		pointsAddErr := qtx.AddTeamPoints(ctx, sqlc.AddTeamPointsParams{
			Points: points,
			TeamID: (UserDB.TeamID.Int16),
		})
		if pointsAddErr != nil {
			return sqlc.Task{}, pointsAddErr
		}
	}

	commitErr := transaction.Commit(ctx)
	if commitErr != nil {
		return sqlc.Task{}, commitErr
	}
	return UpdatedDbTask, nil
}

func DeleteTask(ctx context.Context, q *sqlc.Queries, taskId int16) (sqlc.Task, error) {

	dbTask, err := q.DeleteTask(ctx, taskId)
	if err != nil {
		return sqlc.Task{}, err
	}
	return dbTask, nil
}

func FetchTask(ctx context.Context, q *sqlc.Queries, taskid int16) (sqlc.Task, error) {
	dbTask, error := q.GetTaskByID(ctx, taskid)
	if error != nil {
		return sqlc.Task{}, error
	}
	return dbTask, nil
}

func FetchTaskAsUser(ctx context.Context, q *sqlc.Queries, userId int16, limit int32, offset int32) ([]sqlc.GetTasksByAssignedUserRow, error) {

	dbTasks, err := q.GetTasksByAssignedUser(ctx, sqlc.GetTasksByAssignedUserParams{
		AssignedTo: userId,
		Limit:      limit,
		Offset:     offset,
	})
	if err != nil {
		return []sqlc.GetTasksByAssignedUserRow{}, err
	}
	return dbTasks, nil
}

func FetchTaskAsAdmin(ctx context.Context, q *sqlc.Queries, limit int32, offset int32) ([]sqlc.GetAllTasksRow, error) {

	dbTask, err := q.GetAllTasks(ctx, sqlc.GetAllTasksParams{
		Limit:  limit,
		Offset: offset,
	})
	if err != nil {
		return []sqlc.GetAllTasksRow{}, err
	}
	return dbTask, nil
}

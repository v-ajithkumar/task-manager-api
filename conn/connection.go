package conn

import (
	"context"
	"fmt"
	"log"
	"taskmanager/db/sqlc"

	"github.com/jackc/pgx/v5/pgxpool"
)

var Queries *sqlc.Queries
var Pool *pgxpool.Pool 

func Conn() (*pgxpool.Pool, error) {
	Ctx := context.Background() // empty context obj , later used for db operations
	connStr := "postgres://postgres:sql@123@localhost:5432/TaskManager"
	var err error
	Pool, err = pgxpool.New(Ctx, connStr) //used for connection pool obj creation
	if err != nil {
		log.Fatalf("Unable to connect to database: %v", err)
	}


	fmt.Println("connected to db....")

	Queries = sqlc.New(Pool)

	return Pool, err
}

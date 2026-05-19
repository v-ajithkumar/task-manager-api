package main

import (
	"taskmanager/conn"
	"taskmanager/routers"
)

func main() {
	pool, _ := conn.Conn()

	routers.Routers()

	defer pool.Close()
}

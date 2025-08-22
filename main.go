package main

import (
	"fmt"
	"log"
	"os"

	"github.com/var4yn/crud-gin-pgx/database"
	"github.com/var4yn/crud-gin-pgx/routers"

	"github.com/gin-gonic/gin"
)

func main() {
	defer database.Db.Close()

	database.Init()

	log.Println("Connected to DB")

	router := gin.Default()

	// register routers
	routers.Register(router)

	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
	}

	addr := fmt.Sprintf(":%s", port)
	router.Run(addr)
}

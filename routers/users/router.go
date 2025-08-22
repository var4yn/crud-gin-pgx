package users

import (
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/var4yn/crud-gin-pgx/database"
)

var db *pgxpool.Pool

// register router for /users
func RegisterGroup(router *gin.Engine) {
	// init db
	db = database.Db

	// init router for /users
	routerUsers := router.Group("/users")
	routerUsers.POST("/", createUser)
	routerUsers.GET("/:id", getUser)
	routerUsers.PUT("/:id", updateUser)
	routerUsers.DELETE("/:id", deleteUser)

	routerUsers.GET("/", getUsers)
	routerUsers.PUT("/:id/increment", updateUserIncrement)
}

package routers

import (
	"github.com/gin-gonic/gin"

	"github.com/var4yn/crud-gin-pgx/routers/users"
)

// main register routers
func Register(router *gin.Engine) {
	users.RegisterGroup(router)
}

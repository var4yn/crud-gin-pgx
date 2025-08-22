package users

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/var4yn/crud-gin-pgx/models"
)

type User models.User

func createUser(c *gin.Context) {
	var u User
	if err := c.ShouldBindJSON(&u); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := db.QueryRow(c.Request.Context(),
		"INSERT INTO users (name, useds) VALUES ($1, $2) RETURNING id", u.Name, u.ID).Scan(&u.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, u)
}

func getUser(c *gin.Context) {
	id := c.Param("id")

	var u User
	err := db.QueryRow(c.Request.Context(),
		"SELECT id, name, useds FROM users WHERE id=$1", id).Scan(&u.ID, &u.Name, &u.Useds)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}

	c.JSON(http.StatusOK, u)
}

func getUsers(c *gin.Context) {

	rows, err := db.Query(c.Request.Context(), "SELECT id, name, useds FROM users")

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	users, err := pgx.CollectRows(rows,
		func(row pgx.CollectableRow) (User, error) {
			var u User
			err := row.Scan(&u.ID, &u.Name, &u.Useds)
			return u, err
		})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, users)
}

func updateUser(c *gin.Context) {
	id := c.Param("id")

	var u User
	if err := c.ShouldBindJSON(&u); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := db.QueryRow(c.Request.Context(),
		"UPDATE users SET name=$1 WHERE id=$2 RETURNING id, name, useds", u.Name, id).Scan(&u.ID, &u.Name, &u.Useds)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, u)
}

func updateUserIncrement(c *gin.Context) {
	id := c.Param("id")

	var u User
	err := db.QueryRow(c.Request.Context(), "UPDATE users SET useds = useds + 1 WHERE id = $1 RETURNING id, name, useds", id).Scan(&u.ID, &u.Name, &u.Useds)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, u)
}

func deleteUser(c *gin.Context) {
	id := c.Param("id")

	_, err := db.Exec(c.Request.Context(), "DELETE FROM users WHERE id=$1", id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "deleted"})
}

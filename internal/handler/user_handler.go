package handler

import (
	"log"
	"net/http"

	"github.com/Harshit-kumar24/golang-generator/internal/repository"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func GetAllUsers(db *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		users, err := repository.FetchAllUsers(c.Request.Context(), db)
		if err != nil {
			log.Printf("Error fetching users: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch users"})
			return
		}
		c.JSON(http.StatusOK, users)
	}
}

package handler

import (
	"log"
	"net/http"
	"strconv"

	"github.com/Harshit-kumar24/golang-generator/config"
	"github.com/Harshit-kumar24/golang-generator/internal/repository"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func SaveAllEmployees(db *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {

		users, err := repository.FetchAllUsers(c.Request.Context(), db)
		log.Println("successfully fetched ", len(users), " records from db...")

		if err != nil {
			log.Printf("Error fetching users: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch users"})
			return
		}

		isBatchProcessStr := config.GetEnv("IS_BATCH_PROCESS", "false")
		batchSizeStr := config.GetEnv("CHUNK_SIZE", "200")

		isBatchProcess, _ := strconv.ParseBool(isBatchProcessStr)
		batchSize, _ := strconv.Atoi(batchSizeStr)

		if isBatchProcess {
			log.Println("the request is a batch process with batch size of: ", batchSize)
			repository.SaveAllEmployeesBatch(c.Request.Context(), db, users, batchSize)
			// repository.SaveAllEmployeesBatch(c.Request.Context(), db, users, batchSize)
		} else {
			log.Println("the request is not a batch process...")
			repository.SaveAllEmployees(c.Request.Context(), db, users)
		}

		log.Println("successfully saved ", len(users), " users to employees table...")

		c.JSON(http.StatusOK, gin.H{
			"status":      true,
			"noOfRecords": len(users)})
	}
}

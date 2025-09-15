package router

import (
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func SetupRoutes(r *gin.Engine, db *pgxpool.Pool) {
	api := r.Group("api/v1")
	RegisterUserRoutes(api, db)
	RegisterEmployeeRoutes(api, db)
}

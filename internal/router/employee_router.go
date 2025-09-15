package router

import (
	"github.com/Harshit-kumar24/golang-generator/internal/handler"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func RegisterEmployeeRoutes(rg *gin.RouterGroup, db *pgxpool.Pool) {
	rg.GET("/employee", handler.SaveAllEmployees(db))
}

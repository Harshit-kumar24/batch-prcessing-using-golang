package repository

import (
	"context"

	"github.com/Harshit-kumar24/golang-generator/internal/models"

	"github.com/jackc/pgx/v5/pgxpool"
)

func FetchAllUsers(ctx context.Context, db *pgxpool.Pool) ([]models.User, error) {
	rows, err := db.Query(ctx, "SELECT id, name,language,bio,version FROM public.users")
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var users []models.User

	for rows.Next() {
		var user models.User
		err := rows.Scan(&user.Id, &user.Name, &user.Language, &user.Bio, &user.Version)
		if err != nil {
			return nil, err
		}
		users = append(users, user)
	}

	return users, nil
}

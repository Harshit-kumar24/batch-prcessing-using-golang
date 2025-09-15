package repository

import (
	"context"
	"fmt"

	"github.com/Harshit-kumar24/golang-generator/internal/models"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func SaveAllEmployees(ctx context.Context, db *pgxpool.Pool, users []models.User) error {
	for _, user := range users {
		_, err := db.Exec(ctx, "INSERT INTO public.employee (id,name,language,bio,version) VALUES ($1,$2,$3,$4,$5)", user.Id, user.Name, user.Language, user.Bio, user.Version)
		if err != nil {
			return err
		}
	}
	return nil
}

func SaveAllEmployeesBatch(ctx context.Context, db *pgxpool.Pool, users []models.User, batchSize int) error {

	for start := 0; start < len(users); start += batchSize {
		end := start + batchSize
		if end > len(users) {
			end = len(users)
		}

		batchUsers := users[start:end]

		//start a batch
		batch := &pgx.Batch{}
		for _, user := range batchUsers {
			batch.Queue(
				"INSERT INTO public.employee (id, name, language, bio, version) VALUES ($1, $2, $3, $4, $5)",
				user.Id, user.Name, user.Language, user.Bio, user.Version,
			)
		}

		//send the batch
		br := db.SendBatch(ctx, batch)

		for i := 0; i < len(batchUsers); i++ {
			if _, err := br.Exec(); err != nil {
				br.Close()
				return fmt.Errorf("batch insertion failed: %w", err)
			}
		}

		// Important: close the batch result set
		if err := br.Close(); err != nil {
			return fmt.Errorf("failed to close batch result: %w", err)
		}
	}

	return nil
}
